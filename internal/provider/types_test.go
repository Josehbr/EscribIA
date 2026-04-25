package provider

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChatMessageToRequestMsg(t *testing.T) {
	tests := []struct {
		name     string
		msg      ChatMessage
		expected openAIRequestMsg
	}{
		{
			name:     "system message",
			msg:      ChatMessage{Role: "system", Content: "You are a helpful assistant."},
			expected: openAIRequestMsg{Role: "system", Content: "You are a helpful assistant."},
		},
		{
			name:     "user message simple",
			msg:      ChatMessage{Role: "user", Content: "Hello!"},
			expected: openAIRequestMsg{Role: "user", Content: "Hello!"},
		},
		{
			name: "user message with tool result",
			msg: ChatMessage{
				Role:       "user",
				ToolResult: &ToolResultMsg{ToolCallID: "call_123", Content: "File content here"},
			},
			expected: openAIRequestMsg{Role: "tool", ToolCallID: "call_123", Content: "File content here"},
		},
		{
			name:     "assistant message simple",
			msg:      ChatMessage{Role: "assistant", Content: "Hi there!"},
			expected: openAIRequestMsg{Role: "assistant", Content: "Hi there!"},
		},
		{
			name: "assistant message with tool calls",
			msg: ChatMessage{
				Role: "assistant",
				ToolCalls: []ToolCall{{
					ID: "call_123", Type: "function", Name: "FileRead",
					ArgumentsJSON: `{"file_path":"test.md"}`,
				}},
			},
			expected: openAIRequestMsg{
				Role: "assistant",
				ToolCalls: []openAIToolCall{{
					ID:   "call_123",
					Type: "function",
					Function: openAIFunctionArgs{
						Name:      "FileRead",
						Arguments: `{"file_path":"test.md"}`,
					},
				}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.msg.toRequestMsg())
		})
	}
}

func TestStreamEventTypeConstants(t *testing.T) {
	assert.Equal(t, 0, int(EventContentDelta))
	assert.Equal(t, 1, int(EventToolCallDelta))
	assert.Equal(t, 2, int(EventUsage))
	assert.Equal(t, 3, int(EventDone))
	assert.Equal(t, 4, int(EventError))
}

func TestToolDefinitionStruct(t *testing.T) {
	schema := JSONSchema{
		"type": "object",
		"properties": JSONSchema{
			"file_path": JSONSchema{"type": "string"},
		},
	}

	td := ToolDefinition{
		Name:        "FileRead",
		Description: "Read a file",
		InputSchema: schema,
	}

	assert.Equal(t, "FileRead", td.Name)
	assert.Equal(t, "Read a file", td.Description)
	assert.Equal(t, schema, td.InputSchema)
}

func TestToRequestMsgUnknownRole(t *testing.T) {
	// Roles desconhecidas são passadas adiante sem modificação
	msg := ChatMessage{Role: "custom_role", Content: "oi"}
	result := msg.toRequestMsg()
	assert.Equal(t, "custom_role", result.Role)
	assert.Equal(t, "oi", result.Content)
}

func TestHTTPStatusErrorIsMethod(t *testing.T) {
	err := &HTTPStatusError{StatusCode: 429, Body: "rate limited"}

	// errors.Is com StatusCode específico
	assert.True(t, errors.Is(err, &HTTPStatusError{StatusCode: 429}))
	assert.False(t, errors.Is(err, &HTTPStatusError{StatusCode: 500}))

	// StatusCode == 0 match qualquer HTTPStatusError
	assert.True(t, errors.Is(err, &HTTPStatusError{StatusCode: 0}))

	// Não confunde com outro tipo de erro
	assert.False(t, errors.Is(err, errors.New("rate limited")))
}

func TestHTTPStatusErrorWrapped(t *testing.T) {
	inner := &HTTPStatusError{StatusCode: 401, Body: "unauthorized"}
	wrapped := fmt.Errorf("provider call failed: %w", inner)

	var he *HTTPStatusError
	assert.True(t, errors.As(wrapped, &he))
	assert.Equal(t, 401, he.StatusCode)
}
