package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Josehbr/EscribIA/internal/provider"
)

// Tool e a interface unificada para todas as ferramentas do EscribIA
type Tool interface {
	Name() string
	Description() string
	InputSchema() provider.JSONSchema
	Execute(ctx context.Context, input json.RawMessage) (ToolResult, error)
	IsConcurrencySafe() bool
	IsReadOnly() bool
}

// ToolResult e o resultado da execucao de uma tool
type ToolResult struct {
	Content string
	Error   string
	IsError bool
	// AskUser, quando não vazio, indica que a tool quer pausar e pedir
	// input do usuário antes de continuar. Não é erro — é fluxo de controle.
	AskUser string
}

// Registry mantem as tools registradas
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates an empty tool registry ready for registration.
// Example: reg := NewRegistry(); reg.Register(NewFileReadTool(v)); reg.Register(NewAskUserTool())
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds t to the registry, keyed by t.Name(). Overwrites any existing tool with the same name.
// Example: reg.Register(NewAskUserTool())
func (r *Registry) Register(t Tool) {
	r.tools[t.Name()] = t
}

// Get returns the tool registered under name, or false when absent.
// Example: tool, ok := reg.Get("FileRead")
func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// List returns all registered tools sorted alphabetically by name.
// Example: for _, t := range reg.List() { fmt.Println(t.Name()) }
func (r *Registry) List() []Tool {
	list := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name() < list[j].Name() })
	return list
}

// ToToolDefinitions converts registered tools to the API schema format, sorted alphabetically.
// Example: params.Tools = reg.ToToolDefinitions()
func (r *Registry) ToToolDefinitions() []provider.ToolDefinition {
	tools := r.List()
	defs := make([]provider.ToolDefinition, 0, len(tools))
	for _, t := range tools {
		defs = append(defs, provider.ToolDefinition{
			Name:        t.Name(),
			Description: t.Description(),
			InputSchema: t.InputSchema(),
		})
	}
	return defs
}

// ExecuteTool looks up name in registry and executes it with argsJSON.
// Returns ToolResult with IsError=true if the tool is not found or execution fails.
// Example: result := ExecuteTool(ctx, reg, "FileRead", `{"file_path":"artigo.md"}`)
func ExecuteTool(ctx context.Context, registry *Registry, name string, argsJSON string) ToolResult {
	tool, ok := registry.Get(name)
	if !ok {
		return ToolResult{
			Error:   fmt.Sprintf("tool '%s' not found", name),
			IsError: true,
		}
	}

	result, err := tool.Execute(ctx, json.RawMessage(argsJSON))
	if err != nil {
		return ToolResult{
			Content: result.Content,
			Error:   err.Error(),
			IsError: true,
		}
	}

	return result
}
