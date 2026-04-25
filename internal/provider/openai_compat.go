package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OpenAICompatProvider implements Provider for any OpenAI-compatible API (OpenRouter, Studio LM, etc.).
// Example: p := NewOpenAICompatProvider(OpenAICompatConfig{Name:"OpenRouter", BaseURL:"https://openrouter.ai/api/v1", APIKey:"sk-...", DefaultModel:"claude-sonnet-4"})
type OpenAICompatProvider struct {
	name      string
	baseURL   string
	apiKey    string
	model     string
	ctxWindow int
	maxOutput int
	// streamClient has no global Timeout — idle timeout is managed per-chunk by consumeSSEStream.
	// A client-level timeout would cut legitimate long responses mid-stream.
	streamClient *http.Client
	// messageClient uses a conservative timeout for synchronous calls.
	messageClient     *http.Client
	streamIdleTimeout time.Duration
}

// OpenAICompatConfig holds all fields required to create an OpenAICompatProvider.
type OpenAICompatConfig struct {
	Name          string
	BaseURL       string
	APIKey        string
	DefaultModel  string
	ContextWindow int
	MaxOutput     int
}

// NewOpenAICompatProvider creates an OpenAI-compatible provider from cfg.
// Example: p := NewOpenAICompatProvider(OpenAICompatConfig{Name:"Studio LM", BaseURL:"http://localhost:1234/v1", DefaultModel:"qwen2.5"})
func NewOpenAICompatProvider(cfg OpenAICompatConfig) *OpenAICompatProvider {
	return &OpenAICompatProvider{
		name:              cfg.Name,
		baseURL:           strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:            cfg.APIKey,
		model:             cfg.DefaultModel,
		ctxWindow:         cfg.ContextWindow,
		maxOutput:         cfg.MaxOutput,
		streamClient:      &http.Client{Timeout: 0},
		messageClient:     &http.Client{Timeout: 2 * time.Minute},
		streamIdleTimeout: 90 * time.Second,
	}
}

func (p *OpenAICompatProvider) Name() string       { return p.name }
func (p *OpenAICompatProvider) Model() string      { return p.model }
func (p *OpenAICompatProvider) ContextWindow() int { return p.ctxWindow }
func (p *OpenAICompatProvider) MaxOutput() int     { return p.maxOutput }

// CreateStream calls the chat completions API with streaming (SSE) enabled.
// Returns a channel of StreamEvent; the channel is closed when the stream ends or ctx is cancelled.
func (p *OpenAICompatProvider) CreateStream(ctx context.Context, params StreamParams) (<-chan StreamEvent, error) {
	req, err := p.newRequest(ctx, p.buildChatRequest(params, true))
	if err != nil {
		return nil, err
	}

	resp, err := p.streamClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	out := make(chan StreamEvent, 100)
	go p.consumeSSEStream(ctx, resp.Body, out)
	return out, nil
}

// CreateMessage calls the chat completions API synchronously (non-streaming fallback).
// Returns the complete AssistantMessage or an error.
func (p *OpenAICompatProvider) CreateMessage(ctx context.Context, params MessageParams) (*AssistantMessage, error) {
	req, err := p.newRequest(ctx, p.buildChatRequest(StreamParams(params), false))
	if err != nil {
		return nil, err
	}

	resp, err := p.messageClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	return p.decodeMessageResponse(resp.Body)
}

// newRequest marshals req to JSON and builds a POST to /chat/completions.
func (p *OpenAICompatProvider) newRequest(ctx context.Context, req openAIChatRequest) (*http.Request, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	r, err := http.NewRequestWithContext(ctx, "POST",
		p.baseURL+"/chat/completions",
		bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	r.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		r.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	if strings.Contains(p.baseURL, "openrouter.ai") {
		r.Header.Set("HTTP-Referer", "https://github.com/Josehbr/EscribIA")
		r.Header.Set("X-Title", "EscribIA")
	}
	return r, nil
}

// decodeMessageResponse parses the JSON response body into an AssistantMessage.
func (p *OpenAICompatProvider) decodeMessageResponse(body io.Reader) (*AssistantMessage, error) {
	var result openAIChatResponse
	if err := json.NewDecoder(body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response from model %q", result.Model)
	}

	choice := result.Choices[0]
	msg := &AssistantMessage{
		Content: choice.Message.Content,
		Usage: Usage{
			PromptTokens:     result.Usage.PromptTokens,
			CompletionTokens: result.Usage.CompletionTokens,
			TotalTokens:      result.Usage.TotalTokens,
		},
	}
	for _, tc := range choice.Message.ToolCalls {
		msg.ToolCalls = append(msg.ToolCalls, ToolCall{
			ID:            tc.ID,
			Type:          tc.Type,
			Name:          tc.Function.Name,
			ArgumentsJSON: tc.Function.Arguments,
		})
	}
	return msg, nil
}

// buildChatRequest converts StreamParams into a typed openAIChatRequest.
func (p *OpenAICompatProvider) buildChatRequest(params StreamParams, stream bool) openAIChatRequest {
	messages := make([]openAIRequestMsg, 0, len(params.Messages))
	for _, m := range params.Messages {
		messages = append(messages, m.toRequestMsg())
	}

	req := openAIChatRequest{
		Model:       params.Model,
		Messages:    messages,
		MaxTokens:   params.MaxTokens,
		Temperature: params.Temperature,
		Stream:      stream,
	}
	if len(params.Tools) > 0 {
		req.Tools = buildToolDefs(params.Tools)
	}
	return req
}

// buildToolDefs converts internal ToolDefinitions to the OpenAI API format.
func buildToolDefs(tools []ToolDefinition) []openAIToolDef {
	defs := make([]openAIToolDef, 0, len(tools))
	for _, t := range tools {
		defs = append(defs, openAIToolDef{
			Type: "function",
			Function: openAIFunctionDef{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.InputSchema,
			},
		})
	}
	return defs
}

// toRequestMsg converts an internal ChatMessage to the OpenAI API request format.
func (m ChatMessage) toRequestMsg() openAIRequestMsg {
	switch m.Role {
	case "system":
		return openAIRequestMsg{Role: "system", Content: m.Content}
	case "user":
		if m.ToolResult != nil {
			return openAIRequestMsg{Role: "tool", ToolCallID: m.ToolResult.ToolCallID, Content: m.ToolResult.Content}
		}
		return openAIRequestMsg{Role: "user", Content: m.Content}
	case "assistant":
		return assistantRequestMsg(m)
	default:
		return openAIRequestMsg{Role: m.Role, Content: m.Content}
	}
}

// assistantRequestMsg builds the request message for an assistant turn, including tool calls.
func assistantRequestMsg(m ChatMessage) openAIRequestMsg {
	msg := openAIRequestMsg{Role: "assistant", Content: m.Content}
	if len(m.ToolCalls) == 0 {
		return msg
	}
	calls := make([]openAIToolCall, 0, len(m.ToolCalls))
	for _, tc := range m.ToolCalls {
		calls = append(calls, openAIToolCall{
			ID:   tc.ID,
			Type: tc.Type,
			Function: openAIFunctionArgs{
				Name:      tc.Name,
				Arguments: tc.ArgumentsJSON,
			},
		})
	}
	msg.ToolCalls = calls
	return msg
}

// ToolCallAccumulator accumulates partial tool call data from SSE chunks.
type ToolCallAccumulator struct {
	ID            string
	Name          string
	ArgumentsJSON strings.Builder
}

// repairJSON tries to repair a truncated JSON string from a stream.
// Appends common closing suffixes until the result is valid JSON.
func repairJSON(s string) string {
	s = strings.TrimSpace(s)
	if json.Valid([]byte(s)) {
		return s
	}
	for _, suffix := range []string{"}", "\"}", "\"]}", "\"]}}"} {
		if candidate := s + suffix; json.Valid([]byte(candidate)) {
			return candidate
		}
	}
	return s
}
