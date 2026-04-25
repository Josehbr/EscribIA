package provider

import (
	"context"
	"fmt"
)

// Provider e a interface unificada para qualquer LLM (OpenRouter, Studio LM, etc.)
type Provider interface {
	// CreateStream retorna um channel de eventos SSE da API
	CreateStream(ctx context.Context, params StreamParams) (<-chan StreamEvent, error)

	// CreateMessage retorna mensagem completa (fallback quando streaming falha)
	CreateMessage(ctx context.Context, params MessageParams) (*AssistantMessage, error)

	// Metadata
	Name() string
	Model() string
	ContextWindow() int
	MaxOutput() int
}

// StreamParams define os parametros para chamada em streaming
type StreamParams struct {
	Model       string
	Messages    []ChatMessage
	Tools       []ToolDefinition
	MaxTokens   int
	Temperature float64
	Stream      bool
}

// MessageParams e alias para StreamParams (usado em chamadas sincronas)
type MessageParams StreamParams

// ChatMessage representa uma mensagem no formato interno do EscribIA
type ChatMessage struct {
	Role       string
	Content    string
	ToolCalls  []ToolCall
	ToolResult *ToolResultMsg
}

// ToolCall representa uma tool call na mensagem do assistant
type ToolCall struct {
	ID            string
	Type          string
	Name          string
	ArgumentsJSON string
}

// ToolResultMsg representa o resultado de uma tool call
type ToolResultMsg struct {
	ToolCallID string
	Content    string
	// AskUser é preenchido quando a tool quer interromper e pedir input do usuário.
	// Não é enviado ao LLM — é um sinal interno de fluxo de controle.
	AskUser string
}

// JSONSchema represents a JSON Schema object for tool parameter definitions.
// Example: JSONSchema{"type":"object","properties":JSONSchema{"path":JSONSchema{"type":"string"}},"required":[]string{"path"}}
type JSONSchema map[string]interface{}

// ToolDefinition define uma tool para enviar a API
type ToolDefinition struct {
	Name        string
	Description string
	InputSchema JSONSchema
}

// StreamEvent representa um evento vindo do SSE stream
type StreamEvent struct {
	Type     StreamEventType
	Delta    *ContentDelta
	ToolCall *ToolCallDelta
	Usage    *Usage
	Done     bool
	Error    error
}

// StreamEventType define o tipo de evento do stream
type StreamEventType int

const (
	EventContentDelta StreamEventType = iota
	EventToolCallDelta
	EventUsage
	EventDone
	EventError
)

// ContentDelta contem um trecho de texto
type ContentDelta struct {
	Text string
}

// ToolCallDelta contem um trecho de tool call
type ToolCallDelta struct {
	Index         int
	ID            string
	Name          string
	ArgumentsJSON string
	Complete      bool
}

// Usage contem informacao de tokens
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// AssistantMessage e a mensagem completa do assistant
type AssistantMessage struct {
	Content   string
	ToolCalls []ToolCall
	Usage     Usage
}

// HTTPStatusError representa um erro de resposta HTTP com status code estruturado.
// Permite detecção precisa de categoria de erro sem parsing de string.
type HTTPStatusError struct {
	StatusCode int
	Body       string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("api error %d: %s", e.StatusCode, e.Body)
}

// Is suporta errors.Is com correspondência por StatusCode.
// Se target.StatusCode == 0, considera qualquer HTTPStatusError como match.
func (e *HTTPStatusError) Is(target error) bool {
	t, ok := target.(*HTTPStatusError)
	if !ok {
		return false
	}
	return t.StatusCode == 0 || t.StatusCode == e.StatusCode
}
