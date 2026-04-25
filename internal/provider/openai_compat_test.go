package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Helpers de teste ---

func newTestProvider(serverURL string) *OpenAICompatProvider {
	return NewOpenAICompatProvider(OpenAICompatConfig{
		Name:          "test",
		BaseURL:       serverURL,
		APIKey:        "sk-test",
		DefaultModel:  "test-model",
		ContextWindow: 128000,
		MaxOutput:     4096,
	})
}

func collectStreamEvents(t *testing.T, stream <-chan StreamEvent) []StreamEvent {
	t.Helper()
	var events []StreamEvent
	for e := range stream {
		events = append(events, e)
	}
	return events
}

// --- NewOpenAICompatProvider ---

func TestNewOpenAICompatProviderConfig(t *testing.T) {
	t.Parallel()
	p := NewOpenAICompatProvider(OpenAICompatConfig{
		Name:          "MyProv",
		BaseURL:       "https://api.test.com//",
		DefaultModel:  "my-model",
		ContextWindow: 50000,
		MaxOutput:     2048,
	})
	assert.Equal(t, "MyProv", p.Name())
	assert.Equal(t, "my-model", p.Model())
	assert.Equal(t, 50000, p.ContextWindow())
	assert.Equal(t, 2048, p.MaxOutput())
	// trailing slashes removidos
	assert.Equal(t, "https://api.test.com", p.baseURL)
}

// --- CreateStream ---

func TestCreateStreamSuccess(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\" World\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	stream, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.NoError(t, err)

	events := collectStreamEvents(t, stream)
	var text string
	for _, e := range events {
		if e.Type == EventContentDelta {
			text += e.Delta.Text
		}
	}
	assert.Equal(t, "Hello World", text)

	// Deve ter evento Done
	var hasDone bool
	for _, e := range events {
		if e.Type == EventDone {
			hasDone = true
		}
	}
	assert.True(t, hasDone)
}

func TestCreateStreamWithToolCall(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		// Chunk 1: inicia tool call
		fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"FileRead","arguments":""}}]},"finish_reason":""}]}`+"\n\n")
		// Chunk 2: argumentos parciais
		fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"","type":"","function":{"name":"","arguments":"{\"file"}}]},"finish_reason":""}]}`+"\n\n")
		// Chunk 3: resto dos argumentos + finish
		fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"","type":"","function":{"name":"","arguments":"_path\":\"test.md\"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	stream, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.NoError(t, err)

	events := collectStreamEvents(t, stream)

	var toolEvent *StreamEvent
	for i := range events {
		if events[i].Type == EventToolCallDelta && events[i].ToolCall != nil && events[i].ToolCall.Complete {
			toolEvent = &events[i]
			break
		}
	}
	require.NotNil(t, toolEvent, "deve ter evento de tool call completo")
	assert.Equal(t, "call_1", toolEvent.ToolCall.ID)
	assert.Equal(t, "FileRead", toolEvent.ToolCall.Name)
	assert.Contains(t, toolEvent.ToolCall.ArgumentsJSON, "file_path")
}

func TestCreateStreamUsageEvent(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	stream, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.NoError(t, err)

	events := collectStreamEvents(t, stream)
	var usageEvent *StreamEvent
	for i := range events {
		if events[i].Type == EventUsage {
			usageEvent = &events[i]
			break
		}
	}
	require.NotNil(t, usageEvent)
	assert.Equal(t, 15, usageEvent.Usage.TotalTokens)
}

func TestCreateStreamHTTPError(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	_, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.Error(t, err)

	var httpErr *HTTPStatusError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, 401, httpErr.StatusCode)
}

func TestCreateStreamContextCancelled(t *testing.T) {
	block := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		<-block // mantém conexão aberta até o contexto ser cancelado
	}))
	defer server.Close()
	defer close(block)

	ctx, cancel := context.WithCancel(context.Background())
	p := newTestProvider(server.URL)
	stream, err := p.CreateStream(ctx, StreamParams{Model: "test-model"})
	require.NoError(t, err)

	// Cancela contexto logo depois de abrir o stream
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	events := collectStreamEvents(t, stream)
	var hasError bool
	for _, e := range events {
		if e.Type == EventError {
			hasError = true
		}
	}
	assert.True(t, hasError, "deve emitir EventError após cancelamento de contexto")
}

func TestCreateStreamIdleTimeout(t *testing.T) {
	// Servidor envia 200 OK mas não envia dados — idle timeout deve disparar
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		// Mantém conexão aberta sem enviar dados
		time.Sleep(2 * time.Second)
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	p.streamIdleTimeout = 50 * time.Millisecond // timeout curto para o teste

	stream, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.NoError(t, err)

	events := collectStreamEvents(t, stream)
	var hasError bool
	for _, e := range events {
		if e.Type == EventError && e.Error != nil {
			hasError = true
			assert.Contains(t, e.Error.Error(), "idle timeout")
		}
	}
	assert.True(t, hasError, "deve emitir EventError de idle timeout")
}

func TestCreateStreamSSEIgnoresNonDataLines(t *testing.T) {
	t.Parallel()
	// Linhas sem prefixo "data:" devem ser ignoradas silenciosamente
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": keepalive\n\n")
		fmt.Fprint(w, "event: message\n\n")
		fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"ok"}}]}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	stream, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.NoError(t, err)

	events := collectStreamEvents(t, stream)
	var text string
	for _, e := range events {
		if e.Type == EventContentDelta {
			text += e.Delta.Text
		}
	}
	assert.Equal(t, "ok", text)
}

func TestCreateStreamInvalidJSONChunkIgnored(t *testing.T) {
	t.Parallel()
	// Chunk com JSON inválido deve ser ignorado sem quebrar o stream
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {invalid json}\n\n")
		fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"after error"}}]}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	stream, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.NoError(t, err)

	events := collectStreamEvents(t, stream)
	var text string
	for _, e := range events {
		if e.Type == EventContentDelta {
			text += e.Delta.Text
		}
	}
	assert.Equal(t, "after error", text)
}

// --- CreateMessage ---

func TestCreateMessageSuccess(t *testing.T) {
	t.Parallel()
	response := openAIChatResponse{
		Choices: []openAIResponseChoice{
			{
				Message: openAIMessage{
					Role:    "assistant",
					Content: "Hello from assistant",
				},
				FinishReason: "stop",
			},
		},
		Usage: openAIUsage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	msg, err := p.CreateMessage(context.Background(), MessageParams{Model: "test-model"})
	require.NoError(t, err)
	assert.Equal(t, "Hello from assistant", msg.Content)
	assert.Equal(t, 15, msg.Usage.TotalTokens)
}

func TestCreateMessageWithToolCalls(t *testing.T) {
	t.Parallel()
	response := openAIChatResponse{
		Choices: []openAIResponseChoice{
			{
				Message: openAIMessage{
					Role:    "assistant",
					Content: "",
					ToolCalls: []openAIToolCall{
						{
							ID:   "call_1",
							Type: "function",
							Function: openAIFunctionArgs{
								Name:      "FileRead",
								Arguments: `{"file_path":"test.md"}`,
							},
						},
					},
				},
				FinishReason: "tool_calls",
			},
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	msg, err := p.CreateMessage(context.Background(), MessageParams{Model: "test-model"})
	require.NoError(t, err)
	require.Len(t, msg.ToolCalls, 1)
	assert.Equal(t, "call_1", msg.ToolCalls[0].ID)
	assert.Equal(t, "FileRead", msg.ToolCalls[0].Name)
}

func TestCreateMessageNoChoices(t *testing.T) {
	t.Parallel()
	response := openAIChatResponse{Choices: []openAIResponseChoice{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	_, err := p.CreateMessage(context.Background(), MessageParams{Model: "test-model"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no choices")
}

func TestCreateMessageDecodeError(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "{ invalid json ::::")
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	_, err := p.CreateMessage(context.Background(), MessageParams{Model: "test-model"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode response")
}

func TestCreateMessageHTTPError(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	_, err := p.CreateMessage(context.Background(), MessageParams{Model: "test-model"})
	require.Error(t, err)

	var httpErr *HTTPStatusError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, 429, httpErr.StatusCode)
}

// --- OpenRouter headers ---

func TestOpenRouterHeaders(t *testing.T) {
	var capturedReferer, capturedTitle string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedReferer = r.Header.Get("HTTP-Referer")
		capturedTitle = r.Header.Get("X-Title")
		http.Error(w, "test", http.StatusInternalServerError)
	}))
	defer server.Close()

	// Simula URL do OpenRouter substituindo "openrouter.ai" no provider
	p := NewOpenAICompatProvider(OpenAICompatConfig{
		Name:         "OpenRouter",
		BaseURL:      server.URL + "/openrouter.ai",
		APIKey:       "sk-test",
		DefaultModel: "m",
	})

	p.CreateStream(context.Background(), StreamParams{Model: "m"})

	assert.NotEmpty(t, capturedReferer)
	assert.Equal(t, "EscribIA", capturedTitle)
}

// --- buildRequestBody ---

func TestBuildChatRequestBasic(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	params := StreamParams{
		Model:       "gpt-4",
		MaxTokens:   512,
		Temperature: 0.5,
		Messages:    []ChatMessage{{Role: "user", Content: "oi"}},
	}
	req := p.buildChatRequest(params, false)
	assert.Equal(t, "gpt-4", req.Model)
	assert.Equal(t, 512, req.MaxTokens)
	assert.Equal(t, 0.5, req.Temperature)
	assert.Len(t, req.Messages, 1)
	assert.Equal(t, "user", req.Messages[0].Role)
}

func TestBuildChatRequestWithTools(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	params := StreamParams{
		Model: "m",
		Tools: []ToolDefinition{
			{Name: "FileRead", Description: "reads a file", InputSchema: JSONSchema{"type": "object"}},
		},
	}
	req := p.buildChatRequest(params, false)
	require.Len(t, req.Tools, 1)
	assert.Equal(t, "function", req.Tools[0].Type)
	assert.Equal(t, "FileRead", req.Tools[0].Function.Name)
}

func TestBuildChatRequestNoTools(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	req := p.buildChatRequest(StreamParams{Model: "m"}, false)
	assert.Empty(t, req.Tools)
}

func TestBuildChatRequestStreamFlag(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	streaming := p.buildChatRequest(StreamParams{Model: "m"}, true)
	assert.True(t, streaming.Stream)
	nonStreaming := p.buildChatRequest(StreamParams{Model: "m"}, false)
	assert.False(t, nonStreaming.Stream)
}

// --- repairJSON ---

func TestRepairJSONValid(t *testing.T) {
	t.Parallel()
	input := `{"key":"value"}`
	assert.Equal(t, input, repairJSON(input))
}

func TestRepairJSONTruncatedObject(t *testing.T) {
	t.Parallel()
	input := `{"key":"val`
	result := repairJSON(input)
	assert.True(t, json.Valid([]byte(result)), "resultado deve ser JSON válido: %s", result)
}

func TestRepairJSONEmpty(t *testing.T) {
	t.Parallel()
	result := repairJSON("")
	// string vazia não é JSON válido, mas não deve entrar em loop
	assert.NotNil(t, result)
}

// --- processChunk ---

func TestProcessChunkContent(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	chunk := openAIChatChunk{
		Choices: []openAIChunkChoice{
			{Delta: openAIDelta{Content: "hello"}},
		},
	}
	events := p.processChunk(chunk, make(map[int]*ToolCallAccumulator))
	require.Len(t, events, 1)
	assert.Equal(t, EventContentDelta, events[0].Type)
	assert.Equal(t, "hello", events[0].Delta.Text)
}

func TestProcessChunkToolAccumulation(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	acc := make(map[int]*ToolCallAccumulator)

	// Primeiro chunk: cria accumulator
	chunk1 := openAIChatChunk{
		Choices: []openAIChunkChoice{
			{Delta: openAIDelta{ToolCalls: []openAIToolCall{
				{Index: 0, ID: "call_1", Function: openAIFunctionArgs{Name: "FileRead", Arguments: `{"file`}},
			}}},
		},
	}
	p.processChunk(chunk1, acc)

	// Segundo chunk: continua acumulando
	chunk2 := openAIChatChunk{
		Choices: []openAIChunkChoice{
			{Delta: openAIDelta{ToolCalls: []openAIToolCall{
				{Index: 0, Function: openAIFunctionArgs{Arguments: `_path":"x"}`}},
			}}},
		},
	}
	events := p.processChunk(chunk2, acc)

	// Sem finish_reason ainda, não deve emitir evento completo
	for _, e := range events {
		assert.NotEqual(t, EventToolCallDelta, e.Type)
	}

	// ArgumentsJSON deve estar acumulado
	require.NotNil(t, acc[0])
	assert.Contains(t, acc[0].ArgumentsJSON.String(), `{"file_path":"x"}`)
}

func TestProcessChunkFinishReason(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	acc := map[int]*ToolCallAccumulator{
		0: {ID: "call_1", Name: "FileRead"},
	}
	acc[0].ArgumentsJSON.WriteString(`{"file_path":"test.md"}`)

	chunk := openAIChatChunk{
		Choices: []openAIChunkChoice{
			{FinishReason: "tool_calls"},
		},
	}
	events := p.processChunk(chunk, acc)

	var toolEvent *StreamEvent
	for i := range events {
		if events[i].Type == EventToolCallDelta {
			toolEvent = &events[i]
		}
	}
	require.NotNil(t, toolEvent)
	assert.True(t, toolEvent.ToolCall.Complete)
	assert.Equal(t, "FileRead", toolEvent.ToolCall.Name)
}

func TestProcessChunkNoChoices(t *testing.T) {
	t.Parallel()
	p := newTestProvider("http://localhost")
	events := p.processChunk(openAIChatChunk{}, make(map[int]*ToolCallAccumulator))
	assert.Empty(t, events)
}

// --- HTTPStatusError ---

func TestHTTPStatusError(t *testing.T) {
	t.Parallel()
	err := &HTTPStatusError{StatusCode: 429, Body: "rate limited"}
	assert.Equal(t, "api error 429: rate limited", err.Error())
}

func TestHTTPStatusErrorIs(t *testing.T) {
	t.Parallel()
	var he *HTTPStatusError
	err := &HTTPStatusError{StatusCode: 500, Body: "internal"}
	assert.ErrorAs(t, err, &he)
	assert.Equal(t, 500, he.StatusCode)
}

// --- Erros de conexão e encerramento sem DONE ---

func TestCreateStreamWithBadURL(t *testing.T) {
	t.Parallel()
	// URL inválida faz newRequest → http.NewRequestWithContext falhar
	p := NewOpenAICompatProvider(OpenAICompatConfig{
		Name:         "test",
		BaseURL:      "://bad url",
		APIKey:       "sk-test",
		DefaultModel: "test-model",
	})
	_, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.Error(t, err)
}

func TestCreateStreamConnectionRefused(t *testing.T) {
	t.Parallel()
	// Fecha o servidor antes da chamada → Do() retorna "connection refused"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	serverURL := server.URL
	server.Close()

	p := newTestProvider(serverURL)
	_, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.Error(t, err)
}

func TestCreateMessageConnectionRefused(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	serverURL := server.URL
	server.Close()

	p := newTestProvider(serverURL)
	_, err := p.CreateMessage(context.Background(), MessageParams{Model: "test-model"})
	require.Error(t, err)
}

func TestCreateStreamServerClosesWithoutDone(t *testing.T) {
	t.Parallel()
	// Servidor envia 1 chunk e fecha a conexão sem enviar [DONE].
	// O scanner termina, a goroutine fecha lineCh, o select principal
	// recebe open=false e retorna — sem EventDone nem EventError.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"partial"}}]}`+"\n\n")
	}))
	defer server.Close()

	p := newTestProvider(server.URL)
	stream, err := p.CreateStream(context.Background(), StreamParams{Model: "test-model"})
	require.NoError(t, err)

	events := collectStreamEvents(t, stream)

	var text string
	for _, e := range events {
		if e.Type == EventContentDelta {
			text += e.Delta.Text
		}
	}
	assert.Equal(t, "partial", text)
	for _, e := range events {
		assert.NotEqual(t, EventDone, e.Type)
		assert.NotEqual(t, EventError, e.Type)
	}
}

// --- T4b: startLineReader ctx.Done() durante envio ao channel ---

func TestStartLineReaderCtxCancelledDuringSend(t *testing.T) {
	t.Parallel()
	// 20 linhas → buffer do channel (8) enche na 9ª; cancelar o ctx força ctx.Done() branch
	content := strings.Repeat("data: chunk\n", 20)
	ctx, cancel := context.WithCancel(context.Background())

	ch := startLineReader(ctx, strings.NewReader(content))

	// Drena 5 linhas, depois cancela — as restantes devem ser descartadas sem bloquear
	for i := 0; i < 5; i++ {
		<-ch
	}
	cancel()

	select {
	case <-time.After(500 * time.Millisecond):
		t.Fatal("startLineReader não encerrou após ctx.Done()")
	case _, ok := <-ch:
		_ = ok // canal fechou ou entregou linha extra — ambos aceitáveis
	}
}
