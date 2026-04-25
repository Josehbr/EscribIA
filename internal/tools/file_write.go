package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/vault"
)

// FileWriteTool creates or overwrites a file in the vault.
// Example: tool.Execute(ctx, json.RawMessage(`{"file_path":"artigo.md","content":"# Artigo\n\nConteúdo."}`))
type FileWriteTool struct {
	vault *vault.Vault
}

// NewFileWriteTool creates a FileWriteTool bound to the given vault.
func NewFileWriteTool(v *vault.Vault) *FileWriteTool { return &FileWriteTool{vault: v} }

func (t *FileWriteTool) Name() string            { return "FileWrite" }
func (t *FileWriteTool) IsConcurrencySafe() bool { return false }
func (t *FileWriteTool) IsReadOnly() bool        { return false }

func (t *FileWriteTool) Description() string {
	return "Cria ou sobrescreve um arquivo no vault. Use para criar novos documentos ou salvar resultados."
}

// InputSchema returns the JSON Schema for FileWrite's input parameters.
func (t *FileWriteTool) InputSchema() provider.JSONSchema {
	return provider.JSONSchema{
		"type": "object",
		"properties": provider.JSONSchema{
			"file_path": provider.JSONSchema{
				"type":        "string",
				"description": "Caminho relativo do arquivo no vault",
			},
			"content": provider.JSONSchema{
				"type":        "string",
				"description": "Conteudo a ser escrito no arquivo",
			},
		},
		"required": []string{"file_path", "content"},
	}
}

func (t *FileWriteTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var args struct {
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return ToolResult{}, fmt.Errorf("parse args: %w", err)
	}
	if err := t.vault.WriteFile(args.FilePath, []byte(args.Content)); err != nil {
		return ToolResult{}, fmt.Errorf("write file: %w", err)
	}
	return ToolResult{Content: fmt.Sprintf("Arquivo '%s' salvo com sucesso.", args.FilePath)}, nil
}
