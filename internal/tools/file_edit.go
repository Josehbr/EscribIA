package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/vault"
)

// FileEditTool edits a specific section of a .md file in the vault.
// The section is identified by its header line (e.g., "## Introduction").
// Example: tool.Execute(ctx, json.RawMessage(`{"file_path":"doc.md","section_header":"## Intro","new_content":"\nNew text.\n"}`))
type FileEditTool struct {
	vault *vault.Vault
}

// NewFileEditTool creates a FileEditTool bound to the given vault.
func NewFileEditTool(v *vault.Vault) *FileEditTool {
	return &FileEditTool{vault: v}
}

func (t *FileEditTool) Name() string            { return "FileEdit" }
func (t *FileEditTool) IsConcurrencySafe() bool { return false }
func (t *FileEditTool) IsReadOnly() bool        { return false }

func (t *FileEditTool) Description() string {
	return "Edita uma secao especifica de um arquivo .md no vault. Identifica a secao pelo header (ex: '## Introducao'). Substitui TODO o conteudo entre esse header e o proximo header do mesmo nivel ou maior."
}

func (t *FileEditTool) InputSchema() provider.JSONSchema {
	return provider.JSONSchema{
		"type": "object",
		"properties": provider.JSONSchema{
			"file_path":      provider.JSONSchema{"type": "string", "description": "Caminho relativo do arquivo no vault"},
			"section_header": provider.JSONSchema{"type": "string", "description": "Header da secao (ex: '## Introducao'). Deve ser exatamente igual ao header no arquivo."},
			"new_content":    provider.JSONSchema{"type": "string", "description": "Novo conteudo da secao. NAO inclua o header — ele sera preservado."},
		},
		"required": []string{"file_path", "section_header", "new_content"},
	}
}

func (t *FileEditTool) Execute(ctx context.Context, input json.RawMessage) (ToolResult, error) {
	var args struct {
		FilePath      string `json:"file_path"`
		SectionHeader string `json:"section_header"`
		NewContent    string `json:"new_content"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return ToolResult{}, fmt.Errorf("parse args: %w", err)
	}

	data, err := t.vault.ReadFile(args.FilePath)
	if err != nil {
		return ToolResult{}, fmt.Errorf("read file: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	start, end, err := findSectionBounds(lines, args.SectionHeader)
	if err != nil {
		return ToolResult{}, err
	}

	if err := t.vault.WriteFile(args.FilePath, []byte(replaceSection(lines, start, end, args.NewContent))); err != nil {
		return ToolResult{}, fmt.Errorf("write file: %w", err)
	}
	return ToolResult{Content: fmt.Sprintf("Secao '%s' do arquivo '%s' editada com sucesso.", args.SectionHeader, args.FilePath)}, nil
}

// findSectionBounds locates the header line and the first line of the next same-or-higher
// level header, returning (headerLine, endLine, nil). Returns error when header is not found.
func findSectionBounds(lines []string, header string) (int, int, error) {
	headerLine, headerLevel := -1, 0
	for i, line := range lines {
		if strings.TrimSpace(line) == header {
			headerLine, headerLevel = i, countHashes(line)
			break
		}
	}
	if headerLine == -1 {
		return 0, 0, fmt.Errorf("header '%s' nao encontrado", header)
	}

	endLine := len(lines)
	for i := headerLine + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "#") && countHashes(trimmed) <= headerLevel {
			endLine = i
			break
		}
	}
	return headerLine, endLine, nil
}

// replaceSection returns a new file content string with the section body replaced by newContent.
func replaceSection(lines []string, headerLine, endLine int, newContent string) string {
	out := make([]string, 0, len(lines))
	out = append(out, lines[:headerLine+1]...)
	out = append(out, strings.Split(newContent, "\n")...)
	out = append(out, lines[endLine:]...)
	return strings.Join(out, "\n")
}

// countHashes returns the number of leading '#' characters in a markdown line.
func countHashes(line string) int {
	for i, ch := range line {
		if ch != '#' {
			return i
		}
	}
	return len(line)
}
