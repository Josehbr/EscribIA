package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/Josehbr/EscribIA/internal/engine"
	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/tools"
)

// TurnRunner executes LLM turns with tool support.
// Injects scanner and output for testability; the orchestrator is created once (Q2).
type TurnRunner struct {
	orch    *tools.Orchestrator
	reg     *tools.Registry
	scanner *bufio.Scanner
	output  io.Writer
}

// NewTurnRunner creates a TurnRunner. NewOrchestrator is called once here and reused across turns.
// Example: runner := NewTurnRunner(reg, bufio.NewScanner(os.Stdin), os.Stdout)
func NewTurnRunner(reg *tools.Registry, scanner *bufio.Scanner, output io.Writer) *TurnRunner {
	return &TurnRunner{
		orch:    tools.NewOrchestrator(reg),
		reg:     reg,
		scanner: scanner,
		output:  output,
	}
}

// ExecuteTurn runs up to maxTurns of the LLM+tools loop for the current message history.
// Returns the updated messages and the token usage from the final assistant turn.
// Example: msgs, usage = runner.ExecuteTurn(ctx, prov, systemPrompt, msgs)
func (r *TurnRunner) ExecuteTurn(ctx context.Context, prov provider.Provider, systemPrompt string, messages []provider.ChatMessage) ([]provider.ChatMessage, provider.Usage) {
	const maxTurns = 10
	var lastUsage provider.Usage
	for turn := 0; turn < maxTurns; turn++ {
		if ctx.Err() != nil {
			break
		}
		result, response := r.runOneTurn(ctx, prov, systemPrompt, messages)
		if result.Error != nil {
			if ctx.Err() == nil {
				fmt.Fprintf(r.output, "Erro: %v\n", result.Error)
			}
			break
		}
		if response != "" || len(result.AssistantMsg.ToolCalls) > 0 {
			messages = append(messages, provider.ChatMessage{
				Role: "assistant", Content: response, ToolCalls: result.AssistantMsg.ToolCalls,
			})
		}
		if result.Done {
			lastUsage = result.AssistantMsg.Usage
			r.printUsage(lastUsage)
			break
		}
		toolResults := r.runToolCalls(ctx, result.AssistantMsg.ToolCalls)
		messages = append(messages, toolResults...)
		fmt.Fprintf(r.output, "[Resultados incorporados. Proximo turno...]\n\n")
	}
	return messages, lastUsage
}

func (r *TurnRunner) printUsage(u provider.Usage) {
	if u.TotalTokens == 0 {
		return
	}
	fmt.Fprintf(r.output, "[Tokens: prompt=%d, completion=%d, total=%d]\n",
		u.PromptTokens, u.CompletionTokens, u.TotalTokens)
}

func (r *TurnRunner) runOneTurn(ctx context.Context, prov provider.Provider, systemPrompt string, messages []provider.ChatMessage) (engine.TurnResult, string) {
	doneCh := make(chan engine.TurnResult, 1)
	stream := engine.QueryLoop(ctx, prov, systemPrompt, messages, r.reg.ToToolDefinitions(), doneCh)

	var response strings.Builder
	for event := range stream {
		r.printEvent(event, &response)
	}
	fmt.Fprintln(r.output)
	return <-doneCh, response.String()
}

func (r *TurnRunner) printEvent(event provider.StreamEvent, response *strings.Builder) {
	switch event.Type {
	case provider.EventContentDelta:
		fmt.Fprint(r.output, event.Delta.Text)
		response.WriteString(event.Delta.Text)
	case provider.EventToolCallDelta:
		if event.ToolCall.Complete {
			fmt.Fprintf(r.output, "\n[Tool: %s]\n", event.ToolCall.Name)
		}
	case provider.EventError:
		fmt.Fprintf(r.output, "\n[Erro: %v]\n", event.Error)
	}
}

func (r *TurnRunner) runToolCalls(ctx context.Context, calls []provider.ToolCall) []provider.ChatMessage {
	fmt.Fprintf(r.output, "[Executando %d tool(s)...]\n", len(calls))
	results, err := r.orch.ExecuteTools(ctx, calls)
	if err != nil {
		fmt.Fprintf(r.output, "Erro ao executar tools: %v\n", err)
		return nil
	}
	r.resolveAskUser(results)
	return results
}

func (r *TurnRunner) resolveAskUser(results []provider.ChatMessage) {
	for i := range results {
		msg := &results[i]
		if msg.ToolResult == nil || msg.ToolResult.AskUser == "" {
			continue
		}
		fmt.Fprintf(r.output, "\n[Pergunta do assistente]: %s\n> ", msg.ToolResult.AskUser)
		if r.scanner.Scan() {
			msg.ToolResult.Content = strings.TrimSpace(r.scanner.Text())
		}
		msg.ToolResult.AskUser = ""
	}
}
