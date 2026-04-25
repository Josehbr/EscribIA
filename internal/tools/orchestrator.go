package tools

import (
	"context"
	"fmt"
	"sync"

	"github.com/Josehbr/EscribIA/internal/provider"
)

// Orchestrator gerencia a execucao de tool calls com suporte a concorrencia
type Orchestrator struct {
	registry *Registry
}

// NewOrchestrator creates a tool orchestrator that runs read-only calls in parallel and stateful calls serially.
// Example: orch := NewOrchestrator(reg)
func NewOrchestrator(registry *Registry) *Orchestrator {
	return &Orchestrator{registry: registry}
}

// ExecuteTools executes all toolCalls and returns one ChatMessage (tool result) per call.
// Read-only+concurrency-safe tools run in parallel; stateful tools run serially.
// Example: results, err := orch.ExecuteTools(ctx, assistantMsg.ToolCalls)
func (o *Orchestrator) ExecuteTools(ctx context.Context, toolCalls []provider.ToolCall) ([]provider.ChatMessage, error) {
	if len(toolCalls) == 0 {
		return nil, nil
	}

	// Particiona em batches: read-only em paralelo, stateful serial
	batches := o.partition(toolCalls)

	var results []provider.ChatMessage

	for _, batch := range batches {
		if len(batch) == 1 {
			results = append(results, o.executeSingle(ctx, batch[0]))
		} else {
			results = append(results, o.executeParallel(ctx, batch)...)
		}
	}

	return results, nil
}

// partition divide tool calls em batches: read-only -> paralelo, stateful -> serial
// partition groups calls into batches: consecutive read-only calls share a batch; all others are solo.
// Unknown tools are treated as stateful (serial) for safety.
func (o *Orchestrator) partition(calls []provider.ToolCall) [][]provider.ToolCall {
	var batches [][]provider.ToolCall
	var readBatch []provider.ToolCall

	for _, call := range calls {
		if o.isParallelSafe(call) {
			readBatch = append(readBatch, call)
			continue
		}
		batches = flushReadBatch(batches, readBatch)
		readBatch = nil
		batches = append(batches, []provider.ToolCall{call})
	}
	return flushReadBatch(batches, readBatch)
}

// isParallelSafe reports whether a call can run concurrently with other read-only calls.
func (o *Orchestrator) isParallelSafe(call provider.ToolCall) bool {
	tool, ok := o.registry.Get(call.Name)
	return ok && tool.IsConcurrencySafe() && tool.IsReadOnly()
}

// flushReadBatch appends readBatch to batches if non-empty, returning the updated slice.
func flushReadBatch(batches [][]provider.ToolCall, readBatch []provider.ToolCall) [][]provider.ToolCall {
	if len(readBatch) > 0 {
		return append(batches, readBatch)
	}
	return batches
}

// executeSingle executa uma unica tool call. Erros de execucao sao encapsulados
// no conteudo da mensagem (IsError=true) e nunca propagados como Go error —
// o LLM recebe o erro como tool result e decide como proceder.
func (o *Orchestrator) executeSingle(ctx context.Context, call provider.ToolCall) provider.ChatMessage {
	result := ExecuteTool(ctx, o.registry, call.Name, call.ArgumentsJSON)

	return provider.ChatMessage{
		Role: "user",
		ToolResult: &provider.ToolResultMsg{
			ToolCallID: call.ID,
			Content:    formatToolResult(result),
			AskUser:    result.AskUser,
		},
	}
}

// executeParallel executa tool calls em paralelo usando goroutines
func (o *Orchestrator) executeParallel(ctx context.Context, calls []provider.ToolCall) []provider.ChatMessage {
	var wg sync.WaitGroup
	type indexedResult struct {
		index int
		msg   provider.ChatMessage
	}

	results := make(chan indexedResult, len(calls))

	for i, call := range calls {
		wg.Add(1)
		go func(idx int, c provider.ToolCall) {
			defer wg.Done()
			results <- indexedResult{index: idx, msg: o.executeSingle(ctx, c)}
		}(i, call)
	}

	wg.Wait()
	close(results)

	// Ordena resultados pelo indice original
	ordered := make([]provider.ChatMessage, len(calls))
	for r := range results {
		ordered[r.index] = r.msg
	}

	return ordered
}

// formatToolResult formata o resultado da tool para enviar ao LLM
func formatToolResult(result ToolResult) string {
	if result.AskUser != "" {
		// Conteudo temporariamente vazio — será preenchido com a resposta do usuário
		return ""
	}
	if result.IsError {
		return fmt.Sprintf("Erro ao executar tool: %s\n%s", result.Error, result.Content)
	}
	return result.Content
}
