package app

import (
	"bufio"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
	"github.com/Josehbr/EscribIA/internal/tools"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Helpers de teste ---

// MockAppProvider implementa provider.Provider com eventos configuráveis.
type MockAppProvider struct {
	streamEvents []provider.StreamEvent
	streamError  error
}

func (m *MockAppProvider) CreateStream(_ context.Context, _ provider.StreamParams) (<-chan provider.StreamEvent, error) {
	if m.streamError != nil {
		return nil, m.streamError
	}
	ch := make(chan provider.StreamEvent, len(m.streamEvents))
	for _, e := range m.streamEvents {
		ch <- e
	}
	close(ch)
	return ch, nil
}

func (m *MockAppProvider) CreateMessage(_ context.Context, _ provider.MessageParams) (*provider.AssistantMessage, error) {
	return nil, nil
}
func (m *MockAppProvider) Name() string       { return "mock" }
func (m *MockAppProvider) Model() string      { return "mock-model" }
func (m *MockAppProvider) ContextWindow() int { return 128000 }
func (m *MockAppProvider) MaxOutput() int     { return 4096 }

func newTestRunner(prov provider.Provider, input string) (*TurnRunner, *strings.Builder) {
	reg := tools.NewRegistry()
	reg.Register(tools.NewAskUserTool())
	scanner := bufio.NewScanner(strings.NewReader(input))
	var output strings.Builder
	return NewTurnRunner(reg, scanner, &output), &output
}

func fakeFactoryConfig() provider.FactoryConfig {
	return provider.FactoryConfig{
		Providers: map[string]provider.ProviderDefinition{
			"studiolm": {
				Name:         "Studio LM",
				BaseURL:      "http://localhost:1234/v1",
				APIKey:       "",
				DefaultModel: "qwen",
			},
		},
		DefaultProvider: "studiolm",
	}
}

func makeTeams() []team.TeamDefinition {
	return []team.TeamDefinition{
		{ID: "artigo", Name: "Artigo", Icon: "📝", Description: "Artigos e blog posts"},
		{ID: "relatorio", Name: "Relatório", Icon: "📊", Description: "Relatórios estruturados"},
	}
}

// --- SelectTeam ---

func TestSelectTeamValid(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("1\n"))
	teams := makeTeams()
	result := SelectTeam(teams, scanner)
	require.NotNil(t, result)
	assert.Equal(t, "artigo", result.ID)
}

func TestSelectTeamSecondOption(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("2\n"))
	result := SelectTeam(makeTeams(), scanner)
	require.NotNil(t, result)
	assert.Equal(t, "relatorio", result.ID)
}

func TestSelectTeamQuit(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("q\n"))
	assert.Nil(t, SelectTeam(makeTeams(), scanner))
}

func TestSelectTeamEmptyInput(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("\n"))
	assert.Nil(t, SelectTeam(makeTeams(), scanner))
}

func TestSelectTeamInvalidThenValid(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("99\nabc\n1\n"))
	result := SelectTeam(makeTeams(), scanner)
	require.NotNil(t, result)
	assert.Equal(t, "artigo", result.ID)
}

func TestSelectTeamEOF(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader(""))
	assert.Nil(t, SelectTeam(makeTeams(), scanner))
}

// --- HandleCommand ---

type mockCLIProvider struct{}

func (m *mockCLIProvider) CreateStream(_ context.Context, _ provider.StreamParams) (<-chan provider.StreamEvent, error) {
	return nil, nil
}
func (m *mockCLIProvider) CreateMessage(_ context.Context, _ provider.MessageParams) (*provider.AssistantMessage, error) {
	return nil, nil
}
func (m *mockCLIProvider) Name() string       { return "mock" }
func (m *mockCLIProvider) Model() string      { return "mock-model" }
func (m *mockCLIProvider) ContextWindow() int { return 128000 }
func (m *mockCLIProvider) MaxOutput() int     { return 4096 }

func TestHandleCommandQuit(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/quit", &mockCLIProvider{}, fakeFactoryConfig())
	assert.True(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandExit(t *testing.T) {
	t.Parallel()
	quit, _ := HandleCommand("/exit", &mockCLIProvider{}, fakeFactoryConfig())
	assert.True(t, quit)
}

func TestHandleCommandQ(t *testing.T) {
	t.Parallel()
	quit, _ := HandleCommand("/q", &mockCLIProvider{}, fakeFactoryConfig())
	assert.True(t, quit)
}

func TestHandleCommandHelp(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/help", &mockCLIProvider{}, fakeFactoryConfig())
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandClear(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/clear", &mockCLIProvider{}, fakeFactoryConfig())
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandUnknown(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/naoexiste", &mockCLIProvider{}, fakeFactoryConfig())
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandProviderMissingArg(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/provider", &mockCLIProvider{}, fakeFactoryConfig())
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandProviderChange(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/provider studiolm", &mockCLIProvider{}, fakeFactoryConfig())
	assert.False(t, quit)
	require.NotNil(t, newProv)
	assert.Equal(t, "Studio LM", newProv.Name())
}

func TestHandleCommandProviderNotFound(t *testing.T) {
	t.Parallel()
	emptyCfg := provider.FactoryConfig{Providers: map[string]provider.ProviderDefinition{}}
	quit, newProv := HandleCommand("/provider naoexiste", &mockCLIProvider{}, emptyCfg)
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

// --- BuildSystemPrompt / listAgentNames ---

func TestBuildSystemPromptContainsTeamName(t *testing.T) {
	t.Parallel()
	td := &team.TeamDefinition{
		Name: "Artigo",
		Agents: map[string]team.AgentDefinition{
			"a": {Name: "Editor"},
			"b": {Name: "Revisor"},
		},
	}
	prompt := BuildSystemPrompt(td)
	assert.Contains(t, prompt, "Artigo")
	assert.Contains(t, prompt, "Editor")
	assert.Contains(t, prompt, "Revisor")
}

func TestListAgentNamesEmpty(t *testing.T) {
	t.Parallel()
	td := &team.TeamDefinition{Agents: map[string]team.AgentDefinition{}}
	assert.Equal(t, "", listAgentNames(td))
}

func TestListAgentNamesMultiple(t *testing.T) {
	t.Parallel()
	td := &team.TeamDefinition{
		Agents: map[string]team.AgentDefinition{
			"a": {Name: "Alpha"},
			"b": {Name: "Beta"},
		},
	}
	result := listAgentNames(td)
	assert.Contains(t, result, "Alpha")
	assert.Contains(t, result, "Beta")
}

// --- TurnRunner ---

func TestTurnRunnerExecuteTurnSimpleResponse(t *testing.T) {
	t.Parallel()
	mock := &MockAppProvider{
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "Olá!"}},
			{Type: provider.EventDone, Done: true},
		},
	}
	runner, output := newTestRunner(mock, "")

	msgs := []provider.ChatMessage{{Role: "user", Content: "oi"}}
	result := runner.ExecuteTurn(context.Background(), mock, "system", msgs)

	assert.Len(t, result, 2) // user + assistant
	assert.Equal(t, "assistant", result[1].Role)
	assert.Equal(t, "Olá!", result[1].Content)
	assert.Contains(t, output.String(), "Olá!")
}

func TestTurnRunnerExecuteTurnStreamError(t *testing.T) {
	t.Parallel()
	// 401 falha imediatamente (sem retry) — mensagens não são alteradas
	mock := &MockAppProvider{
		streamError: &provider.HTTPStatusError{StatusCode: 401, Body: "unauthorized"},
	}
	runner, _ := newTestRunner(mock, "")

	msgs := []provider.ChatMessage{{Role: "user", Content: "oi"}}
	result := runner.ExecuteTurn(context.Background(), mock, "system", msgs)

	assert.Len(t, result, 1) // apenas a mensagem do usuário (sem assistente)
}

func TestTurnRunnerExecuteTurnContextCancelled(t *testing.T) {
	t.Parallel()
	mock := &MockAppProvider{
		streamEvents: []provider.StreamEvent{
			{Type: provider.EventContentDelta, Delta: &provider.ContentDelta{Text: "x"}},
			{Type: provider.EventDone, Done: true},
		},
	}
	runner, _ := newTestRunner(mock, "")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	msgs := []provider.ChatMessage{{Role: "user", Content: "oi"}}
	result := runner.ExecuteTurn(ctx, mock, "system", msgs)

	// Com ctx cancelado, o loop não executa nenhum turno
	assert.Len(t, result, 1)
}

func TestNewTurnRunnerCreatesOrchestratorOnce(t *testing.T) {
	t.Parallel()
	reg := tools.NewRegistry()
	scanner := bufio.NewScanner(strings.NewReader(""))
	runner := NewTurnRunner(reg, scanner, io.Discard)
	// O orchestrator deve estar inicializado (não nil)
	assert.NotNil(t, runner.orch)
	// A mesma instância é reutilizada — não recriada por ExecuteTurn
	orch1 := runner.orch
	runner.ExecuteTurn(context.Background(), &MockAppProvider{
		streamEvents: []provider.StreamEvent{{Type: provider.EventDone, Done: true}},
	}, "", nil)
	assert.Same(t, orch1, runner.orch)
}
