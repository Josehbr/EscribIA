package provider

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// consumeSSEStream reads an SSE response body and emits events on out.
// Uses a dedicated reader goroutine so ctx.Done() and the idle timer can preempt
// blocking scanner.Scan() calls without relying on OS-level TCP close.
func (p *OpenAICompatProvider) consumeSSEStream(ctx context.Context, body io.ReadCloser, out chan<- StreamEvent) {
	defer close(out)
	defer body.Close()

	timer := time.NewTimer(p.streamIdleTimeout)
	defer timer.Stop()

	lineCh := startLineReader(ctx, body)
	accumulators := make(map[int]*ToolCallAccumulator)

	for {
		select {
		case <-ctx.Done():
			out <- StreamEvent{Type: EventError, Error: ctx.Err()}
			return
		case <-timer.C:
			out <- StreamEvent{Type: EventError, Error: fmt.Errorf("idle timeout after %s without a chunk", p.streamIdleTimeout)}
			return
		case line, open := <-lineCh:
			if !open {
				return
			}
			timer.Reset(p.streamIdleTimeout)
			events, done := p.processSSELine(line, accumulators)
			for _, e := range events {
				out <- e
			}
			if done {
				return
			}
		}
	}
}

// sseMaxLineBytes is the max SSE line size — 1 MB prevents silent truncation for
// large tool results that would produce invalid JSON discarded without error.
const sseMaxLineBytes = 1 << 20

// startLineReader spawns a goroutine that scans body line-by-line and sends to the returned channel.
// Respects ctx to avoid leaking the goroutine when the caller exits early.
func startLineReader(ctx context.Context, body io.Reader) <-chan string {
	ch := make(chan string, 8)
	go func() {
		defer close(ch)
		scanner := bufio.NewScanner(body)
		scanner.Buffer(make([]byte, sseMaxLineBytes), sseMaxLineBytes)
		for scanner.Scan() {
			select {
			case ch <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

// processSSELine parses one SSE line into StreamEvents.
// Returns (events, done=true) when the stream signals completion via [DONE].
// Returns (nil, false) for non-data lines or JSON parse errors.
func (p *OpenAICompatProvider) processSSELine(line string, accumulators map[int]*ToolCallAccumulator) ([]StreamEvent, bool) {
	if !strings.HasPrefix(line, "data: ") {
		return nil, false
	}
	data := strings.TrimPrefix(line, "data: ")
	if data == "[DONE]" {
		return []StreamEvent{{Type: EventDone, Done: true}}, true
	}
	var chunk openAIChatChunk
	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		return nil, false
	}
	return p.processChunk(chunk, accumulators), false
}

// processChunk converts one SSE chunk into zero or more StreamEvents.
func (p *OpenAICompatProvider) processChunk(chunk openAIChatChunk, acc map[int]*ToolCallAccumulator) []StreamEvent {
	if len(chunk.Choices) == 0 {
		return nil
	}
	var events []StreamEvent

	delta := chunk.Choices[0].Delta
	if delta.Content != "" {
		events = append(events, StreamEvent{Type: EventContentDelta, Delta: &ContentDelta{Text: delta.Content}})
	}
	for _, tc := range delta.ToolCalls {
		accumulateToolCall(acc, tc)
	}
	if isFinished(chunk.Choices[0].FinishReason) {
		events = append(events, flushToolCalls(acc)...)
	}
	if chunk.Usage != nil {
		events = append(events, usageEvent(chunk.Usage))
	}
	return events
}

// accumulateToolCall merges a partial tool call delta into the accumulator map.
func accumulateToolCall(acc map[int]*ToolCallAccumulator, tc openAIToolCall) {
	a, exists := acc[tc.Index]
	if !exists {
		a = &ToolCallAccumulator{ID: tc.ID, Name: tc.Function.Name}
		acc[tc.Index] = a
	}
	if tc.ID != "" {
		a.ID = tc.ID
	}
	if tc.Function.Name != "" {
		a.Name = tc.Function.Name
	}
	a.ArgumentsJSON.WriteString(tc.Function.Arguments)
}

// flushToolCalls emits one complete EventToolCallDelta per accumulated tool call, in index order.
func flushToolCalls(acc map[int]*ToolCallAccumulator) []StreamEvent {
	indices := make([]int, 0, len(acc))
	for i := range acc {
		indices = append(indices, i)
	}
	sort.Ints(indices)

	events := make([]StreamEvent, 0, len(indices))
	for _, i := range indices {
		a := acc[i]
		if a.Name == "" {
			continue
		}
		events = append(events, StreamEvent{
			Type: EventToolCallDelta,
			ToolCall: &ToolCallDelta{
				ID:            a.ID,
				Name:          a.Name,
				ArgumentsJSON: repairJSON(a.ArgumentsJSON.String()),
				Complete:      true,
			},
		})
	}
	return events
}

// usageEvent wraps an openAIUsage struct into a StreamEvent.
func usageEvent(u *openAIUsage) StreamEvent {
	return StreamEvent{
		Type: EventUsage,
		Usage: &Usage{
			PromptTokens:     u.PromptTokens,
			CompletionTokens: u.CompletionTokens,
			TotalTokens:      u.TotalTokens,
		},
	}
}

// isFinished reports whether finish_reason signals the end of content + tool calls.
func isFinished(reason string) bool {
	return reason == "tool_calls" || reason == "stop"
}
