package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Josehbr/EscribIA/internal/provider"
)

// TurnResult encapsulates the result of one full user→assistant turn.
type TurnResult struct {
	AssistantMsg provider.AssistantMessage
	ToolResults  []provider.ChatMessage
	Done         bool // true when the assistant produced no tool calls (terminal turn)
	Error        error
}

// QueryLoop starts an LLM turn and returns a channel of real-time stream events.
// The final TurnResult is sent to doneCh (if non-nil) when the turn completes.
// Example: stream := QueryLoop(ctx, prov, sysPrompt, msgs, tools, doneCh)
func QueryLoop(
	ctx context.Context,
	prov provider.Provider,
	systemPrompt string,
	messages []provider.ChatMessage,
	tools []provider.ToolDefinition,
	doneCh chan<- TurnResult,
) <-chan provider.StreamEvent {
	out := make(chan provider.StreamEvent, 100)
	go func() {
		defer close(out)
		runQueryOnce(ctx, prov, systemPrompt, messages, tools, out, doneCh, retryConfigForStream())
	}()
	return out
}

// retryConfigForStream returns a RetryConfig for CreateStream calls.
// Retries on 5xx and rate-limit (429) errors; auth errors (401/403) always fail immediately.
func retryConfigForStream() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  1 * time.Second,
		MaxDelay:   30 * time.Second,
		Retry4xx:   true, // 401/403 are always excluded by isAuthError regardless
	}
}

// runQueryOnce executes a single LLM call: builds the message list, streams the response,
// accumulates tool calls, and reports the final TurnResult.
// retryCfg controls retry behavior for CreateStream failures; tests pass fast configs.
func runQueryOnce(
	ctx context.Context,
	prov provider.Provider,
	systemPrompt string,
	messages []provider.ChatMessage,
	tools []provider.ToolDefinition,
	out chan<- provider.StreamEvent,
	doneCh chan<- TurnResult,
	retryCfg RetryConfig,
) {
	all := buildMessages(systemPrompt, messages)

	var stream <-chan provider.StreamEvent
	err := WithRetry(ctx, retryCfg, func() error {
		var e error
		stream, e = prov.CreateStream(ctx, provider.StreamParams{
			Model:       prov.Model(),
			Messages:    all,
			Tools:       tools,
			MaxTokens:   2048,
			Temperature: 0.7,
			Stream:      true,
		})
		return e
	})
	if err != nil {
		sendError(out, doneCh, fmt.Errorf("create stream: %w", err))
		return
	}

	msg, streamErr := forwardStream(ctx, stream, out)
	if streamErr != nil {
		reportResult(doneCh, TurnResult{Error: streamErr})
		return
	}
	reportResult(doneCh, TurnResult{
		AssistantMsg: msg,
		Done:         len(msg.ToolCalls) == 0,
	})
}

// buildMessages prepends the system prompt (if any) to the message list.
func buildMessages(systemPrompt string, messages []provider.ChatMessage) []provider.ChatMessage {
	if systemPrompt == "" {
		return messages
	}
	all := make([]provider.ChatMessage, 0, len(messages)+1)
	all = append(all, provider.ChatMessage{Role: "system", Content: systemPrompt})
	return append(all, messages...)
}

// forwardStream reads events from stream, forwards each to out, and accumulates the
// final AssistantMessage. Returns an error if an EventError is received or ctx is cancelled.
func forwardStream(
	ctx context.Context,
	stream <-chan provider.StreamEvent,
	out chan<- provider.StreamEvent,
) (provider.AssistantMessage, error) {
	var (
		response  strings.Builder
		toolCalls []provider.ToolCall
		usage     provider.Usage
	)

	for event := range stream {
		select {
		case out <- event:
		case <-ctx.Done():
			return provider.AssistantMessage{}, ctx.Err()
		}
		if event.Type == provider.EventError {
			return provider.AssistantMessage{}, event.Error
		}
		accumulateEvent(event, &response, &toolCalls, &usage)
	}

	return provider.AssistantMessage{
		Content:   response.String(),
		ToolCalls: toolCalls,
		Usage:     usage,
	}, nil
}

// accumulateEvent updates accumulators based on the event type.
func accumulateEvent(
	event provider.StreamEvent,
	response *strings.Builder,
	toolCalls *[]provider.ToolCall,
	usage *provider.Usage,
) {
	switch event.Type {
	case provider.EventContentDelta:
		response.WriteString(event.Delta.Text)
	case provider.EventToolCallDelta:
		if event.ToolCall.Complete {
			*toolCalls = append(*toolCalls, toolCallFromDelta(event.ToolCall))
		}
	case provider.EventUsage:
		if event.Usage != nil {
			*usage = *event.Usage
		}
	}
}

// toolCallFromDelta converts a complete ToolCallDelta into a ToolCall.
func toolCallFromDelta(d *provider.ToolCallDelta) provider.ToolCall {
	return provider.ToolCall{
		ID:            d.ID,
		Type:          "function",
		Name:          d.Name,
		ArgumentsJSON: d.ArgumentsJSON,
	}
}

// sendError emits an EventError on out and reports the error to doneCh.
func sendError(out chan<- provider.StreamEvent, doneCh chan<- TurnResult, err error) {
	out <- provider.StreamEvent{Type: provider.EventError, Error: err}
	reportResult(doneCh, TurnResult{Error: err})
}

// reportResult sends result to doneCh if non-nil.
func reportResult(doneCh chan<- TurnResult, result TurnResult) {
	if doneCh != nil {
		doneCh <- result
	}
}
