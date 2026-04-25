package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockTool e uma tool fake para testes
type MockTool struct {
	name            string
	description     string
	concurrencySafe bool
	readOnly        bool
	inputSchema     provider.JSONSchema
	executeResult   ToolResult
	executeError    error
	executeCalled   bool
	lastInput       json.RawMessage
}

func (m *MockTool) Name() string                     { return m.name }
func (m *MockTool) Description() string              { return m.description }
func (m *MockTool) InputSchema() provider.JSONSchema { return m.inputSchema }
func (m *MockTool) IsConcurrencySafe() bool          { return m.concurrencySafe }
func (m *MockTool) IsReadOnly() bool                 { return m.readOnly }

func (m *MockTool) Execute(ctx context.Context, input json.RawMessage) (ToolResult, error) {
	m.executeCalled = true
	m.lastInput = input
	return m.executeResult, m.executeError
}

func TestRegistryRegisterAndGet(t *testing.T) {
	reg := NewRegistry()
	mock := &MockTool{name: "MockTool"}

	reg.Register(mock)

	found, ok := reg.Get("MockTool")
	assert.True(t, ok)
	assert.Equal(t, mock, found)

	_, ok = reg.Get("NonExistent")
	assert.False(t, ok)
}

func TestRegistryList(t *testing.T) {
	reg := NewRegistry()
	reg.Register(&MockTool{name: "ToolA"})
	reg.Register(&MockTool{name: "ToolB"})

	list := reg.List()
	assert.Len(t, list, 2)
}

func TestRegistryListIsSorted(t *testing.T) {
	reg := NewRegistry()
	reg.Register(&MockTool{name: "Zebra"})
	reg.Register(&MockTool{name: "Alpha"})
	reg.Register(&MockTool{name: "Mango"})

	list := reg.List()
	assert.Equal(t, "Alpha", list[0].Name())
	assert.Equal(t, "Mango", list[1].Name())
	assert.Equal(t, "Zebra", list[2].Name())
}

func TestRegistryToToolDefinitions(t *testing.T) {
	reg := NewRegistry()
	mock := &MockTool{
		name:        "TestTool",
		description: "A test tool",
		inputSchema: provider.JSONSchema{"type": "object"},
	}
	reg.Register(mock)

	defs := reg.ToToolDefinitions()
	assert.Len(t, defs, 1)
	assert.Equal(t, "TestTool", defs[0].Name)
	assert.Equal(t, "A test tool", defs[0].Description)
}

func TestExecuteToolNotFound(t *testing.T) {
	reg := NewRegistry()
	result := ExecuteTool(context.Background(), reg, "NonExistent", `{}`)

	assert.True(t, result.IsError)
	assert.Contains(t, result.Error, "not found")
}

func TestExecuteToolSuccess(t *testing.T) {
	reg := NewRegistry()
	mock := &MockTool{
		name: "WorkingTool",
		executeResult: ToolResult{
			Content: "success",
		},
	}
	reg.Register(mock)

	result := ExecuteTool(context.Background(), reg, "WorkingTool", `{"key":"val"}`)

	assert.False(t, result.IsError)
	assert.Equal(t, "success", result.Content)
	assert.True(t, mock.executeCalled)
	assert.Equal(t, json.RawMessage(`{"key":"val"}`), mock.lastInput)
}

func TestExecuteToolError(t *testing.T) {
	reg := NewRegistry()
	mock := &MockTool{
		name:         "ErrorTool",
		executeError: assert.AnError,
		executeResult: ToolResult{
			Content: "partial",
		},
	}
	reg.Register(mock)

	result := ExecuteTool(context.Background(), reg, "ErrorTool", `{}`)

	assert.True(t, result.IsError)
	assert.Equal(t, "partial", result.Content)
}

func TestOrchestratorPartition(t *testing.T) {
	reg := NewRegistry()
	reg.Register(&MockTool{name: "ReadTool", concurrencySafe: true, readOnly: true})
	reg.Register(&MockTool{name: "WriteTool", concurrencySafe: false, readOnly: false})
	reg.Register(&MockTool{name: "ReadTool2", concurrencySafe: true, readOnly: true})

	orch := NewOrchestrator(reg)

	calls := []provider.ToolCall{
		{Name: "ReadTool"},
		{Name: "WriteTool"},
		{Name: "ReadTool2"},
	}

	// Testa particionamento interno via ExecuteTools
	results, err := orch.ExecuteTools(context.Background(), calls)

	// Resultados vao ser erro "tool not found" pois as tools mock nao tem Execute real
	// Mas o teste valida que nao crasha e retorna algo
	assert.NoError(t, err)
	assert.Len(t, results, len(calls))
}

func TestOrchestratorExecuteSingle(t *testing.T) {
	reg := NewRegistry()
	mock := &MockTool{
		name: "TestTool",
		executeResult: ToolResult{
			Content: "result",
		},
	}
	reg.Register(mock)

	orch := NewOrchestrator(reg)
	call := provider.ToolCall{
		ID:            "call_123",
		Name:          "TestTool",
		ArgumentsJSON: `{"x":1}`,
	}

	msg := orch.executeSingle(context.Background(), call)
	assert.Equal(t, "user", msg.Role)
	assert.Equal(t, "call_123", msg.ToolResult.ToolCallID)
	assert.Equal(t, "result", msg.ToolResult.Content)
}

func TestFormatToolResult(t *testing.T) {
	// Sucesso
	result := ToolResult{Content: "ok"}
	formatted := formatToolResult(result)
	assert.Equal(t, "ok", formatted)

	// Erro
	result = ToolResult{Content: "partial", Error: "failed", IsError: true}
	formatted = formatToolResult(result)
	assert.Contains(t, formatted, "Erro")
	assert.Contains(t, formatted, "failed")
	assert.Contains(t, formatted, "partial")
}

func TestOrchestratorExecuteParallel(t *testing.T) {
	reg := NewRegistry()
	// Duas tools read-only consecutivas criam batch de tamanho > 1 → executeParallel
	reg.Register(&MockTool{
		name:            "ReadA",
		concurrencySafe: true,
		readOnly:        true,
		executeResult:   ToolResult{Content: "result-a"},
	})
	reg.Register(&MockTool{
		name:            "ReadB",
		concurrencySafe: true,
		readOnly:        true,
		executeResult:   ToolResult{Content: "result-b"},
	})

	orch := NewOrchestrator(reg)
	calls := []provider.ToolCall{
		{ID: "call_a", Name: "ReadA", ArgumentsJSON: `{}`},
		{ID: "call_b", Name: "ReadB", ArgumentsJSON: `{}`},
	}

	results, err := orch.ExecuteTools(context.Background(), calls)
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Verifica que ambos os resultados estão presentes (ordem preservada)
	contents := []string{results[0].ToolResult.Content, results[1].ToolResult.Content}
	assert.Contains(t, contents, "result-a")
	assert.Contains(t, contents, "result-b")
}

func TestOrchestratorExecuteToolsEmpty(t *testing.T) {
	reg := NewRegistry()
	orch := NewOrchestrator(reg)

	results, err := orch.ExecuteTools(context.Background(), nil)
	assert.NoError(t, err)
	assert.Nil(t, results)
}

func TestFormatToolResultAskUser(t *testing.T) {
	// AskUser retorna string vazia — conteúdo será preenchido pelo usuário
	result := ToolResult{AskUser: "Qual é o tema?"}
	formatted := formatToolResult(result)
	assert.Equal(t, "", formatted)
}

func TestOrchestratorPartitionUnknownAfterReadBatch(t *testing.T) {
	// [ReadTool, UnknownTool] → deve quebrar o batch de leitura antes da desconhecida
	reg := NewRegistry()
	reg.Register(&MockTool{name: "ReadTool", concurrencySafe: true, readOnly: true,
		executeResult: ToolResult{Content: "read result"}})

	orch := NewOrchestrator(reg)
	calls := []provider.ToolCall{
		{ID: "r1", Name: "ReadTool", ArgumentsJSON: `{}`},
		{ID: "u1", Name: "UnknownTool", ArgumentsJSON: `{}`},
	}

	results, err := orch.ExecuteTools(context.Background(), calls)
	require.NoError(t, err)
	assert.Len(t, results, 2)
	// ReadTool executado com sucesso
	assert.Equal(t, "read result", results[0].ToolResult.Content)
	// UnknownTool retorna erro "not found"
	assert.Contains(t, results[1].ToolResult.Content, "not found")
}

func TestOrchestratorPartitionConsecutiveReadToolsBatched(t *testing.T) {
	// [Read1, Read2, Write, Read3] → batches: [Read1+Read2], [Write], [Read3]
	reg := NewRegistry()
	reg.Register(&MockTool{name: "R1", concurrencySafe: true, readOnly: true,
		executeResult: ToolResult{Content: "r1"}})
	reg.Register(&MockTool{name: "R2", concurrencySafe: true, readOnly: true,
		executeResult: ToolResult{Content: "r2"}})
	reg.Register(&MockTool{name: "W1", concurrencySafe: false, readOnly: false,
		executeResult: ToolResult{Content: "w1"}})
	reg.Register(&MockTool{name: "R3", concurrencySafe: true, readOnly: true,
		executeResult: ToolResult{Content: "r3"}})

	orch := NewOrchestrator(reg)
	calls := []provider.ToolCall{
		{ID: "a", Name: "R1", ArgumentsJSON: `{}`},
		{ID: "b", Name: "R2", ArgumentsJSON: `{}`},
		{ID: "c", Name: "W1", ArgumentsJSON: `{}`},
		{ID: "d", Name: "R3", ArgumentsJSON: `{}`},
	}

	results, err := orch.ExecuteTools(context.Background(), calls)
	require.NoError(t, err)
	assert.Len(t, results, 4)
}

func TestExecuteSinglePropagatessAskUser(t *testing.T) {
	// Garante que AskUser flui por executeSingle até o ChatMessage
	reg := NewRegistry()
	reg.Register(&MockTool{
		name:          "AskTool",
		executeResult: ToolResult{AskUser: "Confirmar?"},
	})

	orch := NewOrchestrator(reg)
	call := provider.ToolCall{ID: "ask_1", Name: "AskTool", ArgumentsJSON: `{}`}

	msg := orch.executeSingle(context.Background(), call)
	assert.Equal(t, "Confirmar?", msg.ToolResult.AskUser)
	assert.Equal(t, "", msg.ToolResult.Content) // vazio porque AskUser
}
