package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Josehbr/EscribIA/internal/provider"
)

// AskUserTool interrupts the agent loop to ask the user a question.
// The signal is carried via ToolResult.AskUser — not an error — so the loop can
// pause, display the question, inject the answer, and resume cleanly.
// Example: tool.Execute(ctx, json.RawMessage(`{"question":"What is the article topic?"}`))
type AskUserTool struct{}

// NewAskUserTool creates a new AskUserTool.
func NewAskUserTool() *AskUserTool { return &AskUserTool{} }

func (t *AskUserTool) Name() string            { return "AskUser" }
func (t *AskUserTool) IsConcurrencySafe() bool { return false }
func (t *AskUserTool) IsReadOnly() bool        { return false }

func (t *AskUserTool) Description() string {
	return "Pergunta algo ao usuario quando precisa de mais informacao. Use quando: (1) os dados fornecidos sao insuficientes, (2) precisa de uma decisao do usuario, (3) quer confirmar algo antes de prosseguir."
}

// InputSchema returns the JSON Schema for AskUser's input parameters.
func (t *AskUserTool) InputSchema() provider.JSONSchema {
	return provider.JSONSchema{
		"type": "object",
		"properties": provider.JSONSchema{
			"question": provider.JSONSchema{
				"type":        "string",
				"description": "Pergunta clara e especifica para o usuario",
			},
		},
		"required": []string{"question"},
	}
}

func (t *AskUserTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var args struct {
		Question string `json:"question"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return ToolResult{}, fmt.Errorf("parse args: %w", err)
	}
	if args.Question == "" {
		return ToolResult{}, fmt.Errorf("question is required, got empty string")
	}
	// Signals via structured field — not an error — so the caller can distinguish
	// a user-input request from a tool failure.
	return ToolResult{AskUser: args.Question}, nil
}
