package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/vault"
)

// ListFilesTool lista arquivos .md no vault
type ListFilesTool struct {
	vault *vault.Vault
}

// NewListFilesTool cria uma nova instancia
func NewListFilesTool(v *vault.Vault) *ListFilesTool {
	return &ListFilesTool{vault: v}
}

func (t *ListFilesTool) Name() string            { return "ListFiles" }
func (t *ListFilesTool) IsConcurrencySafe() bool { return true }
func (t *ListFilesTool) IsReadOnly() bool        { return true }

func (t *ListFilesTool) Description() string {
	return "Lista todos os arquivos .md no vault. Use para descobrir quais arquivos existem."
}

// InputSchema returns the JSON Schema for ListFiles (no parameters required).
func (t *ListFilesTool) InputSchema() provider.JSONSchema {
	return provider.JSONSchema{"type": "object", "properties": provider.JSONSchema{}}
}

func (t *ListFilesTool) Execute(ctx context.Context, input json.RawMessage) (ToolResult, error) {
	files, err := t.vault.ListFiles()
	if err != nil {
		return ToolResult{}, fmt.Errorf("list files: %w", err)
	}

	if len(files) == 0 {
		return ToolResult{
			Content: "Nenhum arquivo .md encontrado no vault.",
		}, nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d arquivo(s) .md encontrado(s):\n\n", len(files)))
	for _, f := range files {
		sb.WriteString("- ")
		sb.WriteString(f)
		sb.WriteString("\n")
	}

	return ToolResult{
		Content: sb.String(),
	}, nil
}
