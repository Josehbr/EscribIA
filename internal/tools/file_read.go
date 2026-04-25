package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/vault"
)

// FileReadTool reads a markdown file from the vault.
// Example: tool.Execute(ctx, json.RawMessage(`{"file_path":"artigo.md"}`))
type FileReadTool struct {
	vault *vault.Vault
}

// NewFileReadTool creates a FileReadTool bound to the given vault.
func NewFileReadTool(v *vault.Vault) *FileReadTool { return &FileReadTool{vault: v} }

func (t *FileReadTool) Name() string            { return "FileRead" }
func (t *FileReadTool) IsConcurrencySafe() bool { return true }
func (t *FileReadTool) IsReadOnly() bool        { return true }

func (t *FileReadTool) Description() string {
	return "Le o conteudo de um arquivo no vault. Use para ler arquivos .md existentes."
}

// InputSchema returns the JSON Schema for FileRead's input parameters.
func (t *FileReadTool) InputSchema() provider.JSONSchema {
	return provider.JSONSchema{
		"type": "object",
		"properties": provider.JSONSchema{
			"file_path": provider.JSONSchema{
				"type":        "string",
				"description": "Caminho relativo do arquivo no vault (ex: artigo.md, notas/pesquisa.md)",
			},
		},
		"required": []string{"file_path"},
	}
}

func (t *FileReadTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var args struct {
		FilePath string `json:"file_path"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return ToolResult{}, fmt.Errorf("parse args: %w", err)
	}
	data, err := t.vault.ReadFile(args.FilePath)
	if err != nil {
		return ToolResult{}, fmt.Errorf("read file: %w", err)
	}
	return ToolResult{Content: string(data)}, nil
}
