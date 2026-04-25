package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockProvider para testes
type MockProvider struct {
	name         string
	model        string
	streamEvents []provider.StreamEvent
	streamError  error
	msgResponse  *provider.AssistantMessage
	msgError     error
}

func (m *MockProvider) CreateStream(ctx context.Context, params provider.StreamParams) (<-chan provider.StreamEvent, error) {
	if m.streamError != nil {
		return nil, m.streamError
	}
	ch := make(chan provider.StreamEvent, len(m.streamEvents))
	for _, e := range m.streamEvents {
		ch <- e
	}
	close(ch)
	return ch, nil
}

func (m *MockProvider) CreateMessage(ctx context.Context, params provider.MessageParams) (*provider.AssistantMessage, error) {
	if m.msgError != nil {
		return nil, m.msgError
	}
	return m.msgResponse, nil
}

func (m *MockProvider) Name() string       { return m.name }
func (m *MockProvider) Model() string      { return m.model }
func (m *MockProvider) ContextWindow() int { return 128000 }
func (m *MockProvider) MaxOutput() int     { return 4096 }

// failingMockProvider retorna erro nas primeiras failTimes chamadas e sucesso depois.
type failingMockProvider struct {
	failErr   error
	failTimes int
	calls     int
	success   []provider.StreamEvent
}

func (m *failingMockProvider) CreateStream(_ context.Context, _ provider.StreamParams) (<-chan provider.StreamEvent, error) {
	m.calls++
	if m.calls <= m.failTimes {
		return nil, m.failErr
	}
	ch := make(chan provider.StreamEvent, len(m.success))
	for _, e := range m.success {
		ch <- e
	}
	close(ch)
	return ch, nil
}

func (m *failingMockProvider) CreateMessage(_ context.Context, _ provider.MessageParams) (*provider.AssistantMessage, error) {
	return nil, nil
}
func (m *failingMockProvider) Name() string       { return "failing" }
func (m *failingMockProvider) Model() string      { return "test" }
func (m *failingMockProvider) ContextWindow() int { return 128000 }
func (m *failingMockProvider) MaxOutput() int     { return 4096 }

// fastRetryConfig retorna config com delays mínimos para testes.
func fastRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  1 * time.Millisecond,
		MaxDelay:   5 * time.Millisecond,
		Retry4xx:   true,
	}
}

func TestQueryLoopSimpleResponse(t *testing.T) {
	t.Parallel()
	mock := &MockProvider{
		name:  "mock",
		model: "test-model",
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "Hello"}},
			{Type: provider.EventDone, Done: true},
		},
	}

	doneCh := make(chan TurnResult, 1)
	stream := QueryLoop(context.Background(), mock, "system", nil, nil, doneCh)

	var collected string
	for event := range stream {
		if event.Type == provider.EventContentDelta {
			collected += event.Delta.Text
		}
	}

	assert.Equal(t, "Hello", collected)

	result := <-doneCh
	assert.NoError(t, result.Error)
	assert.True(t, result.Done)
	assert.Equal(t, "Hello", result.AssistantMsg.Content)
}

func TestQueryLoopWithToolCalls(t *testing.T) {
	t.Parallel()
	mock := &MockProvider{
		name:  "mock",
		model: "test-model",
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "Vou ler o arquivo"}},
			{Type: provider.EventToolCallDelta, ToolCall: &provider.ToolCallDelta{
				ID: "call_1", Name: "FileRead", ArgumentsJSON: `{"file_path":"test.md"}`, Complete: true,
			}},
			{Type: provider.EventDone, Done: true},
		},
	}

	doneCh := make(chan TurnResult, 1)
	stream := QueryLoop(context.Background(), mock, "system", nil, nil, doneCh)

	for range stream {
	}

	result := <-doneCh
	assert.NoError(t, result.Error)
	assert.False(t, result.Done) // tem tool call
	assert.Len(t, result.AssistantMsg.ToolCalls, 1)
	assert.Equal(t, "FileRead", result.AssistantMsg.ToolCalls[0].Name)
}

func TestQueryLoopStreamError(t *testing.T) {
	t.Parallel()
	// Usa HTTPStatusError 401 — falha imediata sem retry (isAuthError)
	mock := &MockProvider{
		streamError: &provider.HTTPStatusError{StatusCode: 401, Body: "unauthorized"},
	}

	doneCh := make(chan TurnResult, 1)
	stream := QueryLoop(context.Background(), mock, "system", nil, nil, doneCh)

	var gotError bool
	for event := range stream {
		if event.Type == provider.EventError {
			gotError = true
		}
	}

	assert.True(t, gotError)
	result := <-doneCh
	assert.Error(t, result.Error)
}

func TestQueryLoopWithSystemPrompt(t *testing.T) {
	t.Parallel()
	mock := &MockProvider{
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "ok"}},
			{Type: provider.EventDone, Done: true},
		},
	}

	doneCh := make(chan TurnResult, 1)
	QueryLoop(context.Background(), mock, "voce e um assistente", []provider.ChatMessage{
		{Role: "user", Content: "oi"},
	}, nil, doneCh)

	result := <-doneCh
	assert.NoError(t, result.Error)
}

func TestQueryLoopEventUsage(t *testing.T) {
	t.Parallel()
	mock := &MockProvider{
		name:  "mock",
		model: "test",
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "hi"}},
			{Type: provider.EventUsage, Usage: &provider.Usage{
				PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15,
			}},
			{Type: provider.EventDone, Done: true},
		},
	}

	doneCh := make(chan TurnResult, 1)
	stream := QueryLoop(context.Background(), mock, "", nil, nil, doneCh)
	for range stream {
	}

	result := <-doneCh
	assert.NoError(t, result.Error)
	assert.Equal(t, 15, result.AssistantMsg.Usage.TotalTokens)
}

func TestQueryLoopEventErrorInStream(t *testing.T) {
	t.Parallel()
	mock := &MockProvider{
		name:  "mock",
		model: "test",
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "partial"}},
			{Type: provider.EventError, Error: errors.New("stream error mid-way")},
		},
	}

	doneCh := make(chan TurnResult, 1)
	stream := QueryLoop(context.Background(), mock, "", nil, nil, doneCh)

	var gotError bool
	for event := range stream {
		if event.Type == provider.EventError {
			gotError = true
		}
	}

	assert.True(t, gotError)
	result := <-doneCh
	assert.Error(t, result.Error)
	assert.Contains(t, result.Error.Error(), "stream error mid-way")
}

func TestQueryLoopNilDoneCh(t *testing.T) {
	t.Parallel()
	mock := &MockProvider{
		name:  "mock",
		model: "test",
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "ok"}},
			{Type: provider.EventDone, Done: true},
		},
	}

	stream := QueryLoop(context.Background(), mock, "", nil, nil, nil)
	for range stream {
	}
}

func TestQueryLoopNilDoneChOnStreamError(t *testing.T) {
	t.Parallel()
	// Usa HTTPStatusError 401 — falha imediata sem retry
	mock := &MockProvider{
		name:        "mock",
		model:       "test",
		streamError: &provider.HTTPStatusError{StatusCode: 401, Body: "unauthorized"},
	}

	stream := QueryLoop(context.Background(), mock, "", nil, nil, nil)
	var gotError bool
	for event := range stream {
		if event.Type == provider.EventError {
			gotError = true
		}
	}
	assert.True(t, gotError)
}

func TestQueryLoopToolCallIncomplete(t *testing.T) {
	t.Parallel()
	mock := &MockProvider{
		name:  "mock",
		model: "test",
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventToolCallDelta, ToolCall: &provider.ToolCallDelta{
				ID: "call_1", Name: "FileRead", Complete: false,
			}},
			{Type: provider.EventToolCallDelta, ToolCall: &provider.ToolCallDelta{
				ID: "call_1", Name: "FileRead", ArgumentsJSON: `{"file_path":"f.md"}`, Complete: true,
			}},
			{Type: provider.EventDone, Done: true},
		},
	}

	doneCh := make(chan TurnResult, 1)
	stream := QueryLoop(context.Background(), mock, "", nil, nil, doneCh)
	for range stream {
	}

	result := <-doneCh
	assert.NoError(t, result.Error)
	assert.False(t, result.Done)
	assert.Len(t, result.AssistantMsg.ToolCalls, 1)
}

func TestTurnResultStruct(t *testing.T) {
	t.Parallel()
	tr := TurnResult{
		AssistantMsg: provider.AssistantMessage{
			Content: "Hello",
			Usage:   provider.Usage{TotalTokens: 10},
		},
		Done:  true,
		Error: nil,
	}

	assert.Equal(t, "Hello", tr.AssistantMsg.Content)
	assert.True(t, tr.Done)
	assert.NoError(t, tr.Error)
	assert.Equal(t, 10, tr.AssistantMsg.Usage.TotalTokens)
}

func TestQueryLoopContextCancelledMidStream(t *testing.T) {
	events := make([]provider.StreamEvent, 101)
	for i := range events {
		events[i] = provider.StreamEvent{
			Type:  provider.EventContentDelta,
			Delta: &provider.ContentDelta{Text: "x"},
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	mock := &MockProvider{
		name:         "mock",
		model:        "test",
		streamError:  &provider.HTTPStatusError{StatusCode: 401, Body: "auth"},
		streamEvents: events,
	}

	doneCh := make(chan TurnResult, 1)
	_ = QueryLoop(ctx, mock, "", nil, nil, doneCh)

	select {
	case result := <-doneCh:
		assert.Error(t, result.Error, "deve reportar erro de cancelamento ou auth")
	case <-time.After(2 * time.Second):
		t.Fatal("QueryLoop não encerrou no tempo esperado")
	}
}

// --- Testes de retry (P1/S1) ---

func TestRunQueryOnceRetryOn429(t *testing.T) {
	t.Parallel()
	successEvents := []provider.StreamEvent{
		{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "ok"}},
		{Type: provider.EventDone, Done: true},
	}
	mock := &failingMockProvider{
		failErr:   &provider.HTTPStatusError{StatusCode: 429, Body: "rate limited"},
		failTimes: 2,
		success:   successEvents,
	}

	doneCh := make(chan TurnResult, 1)
	out := make(chan provider.StreamEvent, 200)
	go func() {
		defer close(out)
		runQueryOnce(context.Background(), mock, "", nil, nil, out, doneCh, fastRetryConfig())
	}()
	for range out {
	}

	result := <-doneCh
	require.NoError(t, result.Error)
	assert.Equal(t, "ok", result.AssistantMsg.Content)
	assert.Equal(t, 3, mock.calls) // 2 falhas + 1 sucesso
}

func TestRunQueryOnceNoRetryOn401(t *testing.T) {
	t.Parallel()
	mock := &failingMockProvider{
		failErr:   &provider.HTTPStatusError{StatusCode: 401, Body: "unauthorized"},
		failTimes: 5,
	}

	doneCh := make(chan TurnResult, 1)
	out := make(chan provider.StreamEvent, 10)
	go func() {
		defer close(out)
		runQueryOnce(context.Background(), mock, "", nil, nil, out, doneCh, fastRetryConfig())
	}()
	for range out {
	}

	result := <-doneCh
	assert.Error(t, result.Error)
	assert.Equal(t, 1, mock.calls, "401 deve falhar imediatamente sem retry")
}

func TestRunQueryOnceRetryExhausted(t *testing.T) {
	t.Parallel()
	mock := &failingMockProvider{
		failErr:   &provider.HTTPStatusError{StatusCode: 503, Body: "unavailable"},
		failTimes: 99,
	}
	cfg := RetryConfig{MaxRetries: 2, BaseDelay: 1 * time.Millisecond, MaxDelay: 5 * time.Millisecond, Retry4xx: true}

	doneCh := make(chan TurnResult, 1)
	out := make(chan provider.StreamEvent, 10)
	go func() {
		defer close(out)
		runQueryOnce(context.Background(), mock, "", nil, nil, out, doneCh, cfg)
	}()
	for range out {
	}

	result := <-doneCh
	assert.Error(t, result.Error)
	assert.Equal(t, 3, mock.calls) // initial + 2 retries
}
