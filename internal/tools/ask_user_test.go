package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAskUserToolMetadata(t *testing.T) {
	tool := NewAskUserTool()
	assert.Equal(t, "AskUser", tool.Name())
	assert.False(t, tool.IsReadOnly())
	assert.False(t, tool.IsConcurrencySafe())
}

func TestAskUserToolInputSchema(t *testing.T) {
	schema := NewAskUserTool().InputSchema()
	assert.Equal(t, "object", schema["type"])
	props := schema["properties"].(provider.JSONSchema)
	assert.Contains(t, props, "question")
	required := schema["required"].([]string)
	assert.Contains(t, required, "question")
}

func TestAskUserToolExecuteReturnsSignal(t *testing.T) {
	tool := NewAskUserTool()
	question := "Qual é o tema do artigo?"

	input, _ := json.Marshal(map[string]string{"question": question})
	result, err := tool.Execute(context.Background(), json.RawMessage(input))

	// AskUser NÃO retorna erro — sinaliza via campo estruturado
	require.NoError(t, err)
	assert.Equal(t, question, result.AskUser)
	assert.Empty(t, result.Content)
	assert.False(t, result.IsError)
}

func TestAskUserToolExecuteInvalidJSON(t *testing.T) {
	tool := NewAskUserTool()
	_, err := tool.Execute(context.Background(), json.RawMessage(`{invalid}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse args")
}

func TestAskUserToolDescription(t *testing.T) {
	tool := NewAskUserTool()
	desc := tool.Description()
	assert.NotEmpty(t, desc)
}

func TestAskUserToolExecuteEmptyQuestion(t *testing.T) {
	tool := NewAskUserTool()
	input, _ := json.Marshal(map[string]string{"question": ""})
	_, err := tool.Execute(context.Background(), json.RawMessage(input))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "question is required")
}

func TestAskUserSignalPropagatesViaOrchestrator(t *testing.T) {
	// Verifica que o sinal AskUser flui pelo ExecuteTool até o ToolResult
	reg := NewRegistry()
	reg.Register(NewAskUserTool())

	result := ExecuteTool(context.Background(), reg, "AskUser", `{"question":"Confirmar?"}`)
	assert.Equal(t, "Confirmar?", result.AskUser)
	assert.False(t, result.IsError)
}
