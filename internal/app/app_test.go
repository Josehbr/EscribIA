package app

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
	"github.com/Josehbr/EscribIA/internal/tools"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Helpers de teste ---

func fakeAppSession() *AppSession {
	return &AppSession{
		Team: &team.TeamDefinition{
			ID:     "test",
			Phases: []team.PhaseDefinition{},
			Agents: map[string]team.AgentDefinition{},
		},
		FactoryCfg: fakeFactoryConfig(),
		Registry:   tools.NewRegistry(),
		VaultPath:  os.TempDir(),
	}
}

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

func TestSelectTeamRegisterOption(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("n\n"))
	result := SelectTeam(makeTeams(), scanner)
	require.NotNil(t, result)
	assert.Equal(t, registerNewTeamID, result.ID)
}

func TestSelectTeamInvalidThenRegister(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("99\nn\n"))
	result := SelectTeam(makeTeams(), scanner)
	require.NotNil(t, result)
	assert.Equal(t, registerNewTeamID, result.ID)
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
	quit, newProv := HandleCommand("/quit", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.True(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandExit(t *testing.T) {
	t.Parallel()
	quit, _ := HandleCommand("/exit", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.True(t, quit)
}

func TestHandleCommandQ(t *testing.T) {
	t.Parallel()
	quit, _ := HandleCommand("/q", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.True(t, quit)
}

func TestHandleCommandHelp(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/help", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandClear(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/clear", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandUnknown(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/naoexiste", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandProviderMissingArg(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/provider", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandProviderChange(t *testing.T) {
	t.Parallel()
	quit, newProv := HandleCommand("/provider studiolm", &mockCLIProvider{}, fakeAppSession(), &AppState{})
	assert.False(t, quit)
	require.NotNil(t, newProv)
	assert.Equal(t, "Studio LM", newProv.Name())
}

func TestHandleCommandProviderNotFound(t *testing.T) {
	t.Parallel()
	sess := &AppSession{
		Team:       fakeAppSession().Team,
		FactoryCfg: provider.FactoryConfig{Providers: map[string]provider.ProviderDefinition{}},
		Registry:   tools.NewRegistry(),
		VaultPath:  os.TempDir(),
	}
	quit, newProv := HandleCommand("/provider naoexiste", &mockCLIProvider{}, sess, &AppState{})
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandNew(t *testing.T) {
	t.Parallel()
	state := &AppState{}
	quit, newProv := HandleCommand("/new", &mockCLIProvider{}, fakeAppSession(), state)
	assert.False(t, quit)
	assert.Nil(t, newProv)
	assert.True(t, state.ResetRequested)
}

func TestHandleCommandNext(t *testing.T) {
	t.Parallel()
	sess := fakeAppSession()
	sess.Team.Phases = []team.PhaseDefinition{
		{ID: "a", Name: "Escrita", Agent: "writer"},
		{ID: "b", Name: "Revisão", Agent: "reviewer"},
	}
	state := &AppState{PhaseIndex: 0}
	quit, newProv := HandleCommand("/next", &mockCLIProvider{}, sess, state)
	assert.False(t, quit)
	assert.Nil(t, newProv)
	assert.Equal(t, 1, state.PhaseIndex)
}

func TestHandleCommandNextLastPhase(t *testing.T) {
	t.Parallel()
	sess := fakeAppSession()
	sess.Team.Phases = []team.PhaseDefinition{
		{ID: "a", Name: "Única"},
	}
	state := &AppState{PhaseIndex: 0}
	HandleCommand("/next", &mockCLIProvider{}, sess, state)
	assert.Equal(t, 0, state.PhaseIndex)
}

func TestHandleCommandTokens(t *testing.T) {
	t.Parallel()
	state := &AppState{TotalUsage: provider.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15}}
	quit, newProv := HandleCommand("/tokens", &mockCLIProvider{}, fakeAppSession(), state)
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

func TestHandleCommandExport(t *testing.T) {
	t.Parallel()
	vaultDir := t.TempDir()
	sess := fakeAppSession()
	sess.VaultPath = vaultDir
	quit, newProv := HandleCommand("/export", &mockCLIProvider{}, sess, &AppState{})
	assert.False(t, quit)
	assert.Nil(t, newProv)
}

// --- promptVaultPath ---

func TestPromptVaultPathEmpty(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("\n"))
	path, err := promptVaultPath(scanner, "artigo")
	require.NoError(t, err)
	assert.Contains(t, path, "EscribIA-Vault")
	assert.Contains(t, path, "artigo")
}

func TestPromptVaultPathCustom(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("/tmp/meu-vault\n"))
	path, err := promptVaultPath(scanner, "artigo")
	require.NoError(t, err)
	assert.Equal(t, "/tmp/meu-vault", path)
}

func TestPromptVaultPathTilde(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("~/projetos/artigo\n"))
	path, err := promptVaultPath(scanner, "artigo")
	require.NoError(t, err)
	assert.NotContains(t, path, "~")
	assert.Contains(t, path, "projetos/artigo")
}

func TestPromptVaultPathEOF(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader(""))
	path, err := promptVaultPath(scanner, "relatorio")
	require.NoError(t, err)
	assert.Contains(t, path, "relatorio")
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
	result, _ := runner.ExecuteTurn(context.Background(), mock, "system", msgs)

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
	result, _ := runner.ExecuteTurn(context.Background(), mock, "system", msgs)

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
	result, _ := runner.ExecuteTurn(ctx, mock, "system", msgs)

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

// --- RegisterTeamFlow ---

// makeRegistrableTeamDir cria um diretório de time válido usando o template.
func makeRegistrableTeamDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, team.WriteTemplate(dir))
	return dir
}

func TestRegisterTeamFlowEOF(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader(""))
	ok := RegisterTeamFlow(scanner, io.Discard)
	assert.False(t, ok)
}

func TestRegisterTeamFlowCancel(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("q\n"))
	ok := RegisterTeamFlow(scanner, io.Discard)
	assert.False(t, ok)
}

func TestRegisterTeamFlowUnknownOption(t *testing.T) {
	t.Parallel()
	scanner := bufio.NewScanner(strings.NewReader("9\n"))
	ok := RegisterTeamFlow(scanner, io.Discard)
	assert.False(t, ok)
}

func TestRegisterTeamFlowImportEmptyPath(t *testing.T) {
	t.Parallel()
	// opção 1 + caminho vazio → cancela sem erro
	scanner := bufio.NewScanner(strings.NewReader("1\n\n"))
	ok := RegisterTeamFlow(scanner, io.Discard)
	assert.False(t, ok)
}

func TestRegisterTeamFlowImportInvalidPath(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	scanner := bufio.NewScanner(strings.NewReader("1\n/caminho/que/nao/existe\n"))
	ok := RegisterTeamFlow(scanner, &out)
	assert.False(t, ok)
	assert.Contains(t, out.String(), "_team.md")
}

func TestRegisterTeamFlowImportValid(t *testing.T) {
	// não paralelo: t.Setenv modifica HOME globalmente
	src := makeRegistrableTeamDir(t)
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	var out strings.Builder
	scanner := bufio.NewScanner(strings.NewReader("1\n" + src + "\n"))
	ok := RegisterTeamFlow(scanner, &out)
	assert.True(t, ok)
	assert.Contains(t, out.String(), "✅")
}

func TestRegisterTeamFlowImportShowsDestPath(t *testing.T) {
	// não paralelo: t.Setenv modifica HOME globalmente
	src := makeRegistrableTeamDir(t)
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	var out strings.Builder
	scanner := bufio.NewScanner(strings.NewReader("1\n" + src + "\n"))
	RegisterTeamFlow(scanner, &out)
	assert.Contains(t, out.String(), ".yaml")
}

func TestRegisterTeamFlowCreateTemplateDefault(t *testing.T) {
	// não paralelo: t.Setenv modifica HOME globalmente
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	// opção 2 + enter (usa default ~/meus-times/meu-time)
	var out strings.Builder
	scanner := bufio.NewScanner(strings.NewReader("2\n\n"))
	ok := RegisterTeamFlow(scanner, &out)
	assert.False(t, ok) // template criado mas não registrado ainda
	assert.Contains(t, out.String(), "_team.md")

	expectedDir := filepath.Join(tmpHome, "meus-times", "meu-time")
	_, err := os.Stat(expectedDir)
	assert.NoError(t, err, "diretório de template deve ter sido criado")
}

func TestRegisterTeamFlowCreateTemplateCustomPath(t *testing.T) {
	t.Parallel()
	destDir := filepath.Join(t.TempDir(), "meu-time-custom")

	var out strings.Builder
	scanner := bufio.NewScanner(strings.NewReader("2\n" + destDir + "\n"))
	ok := RegisterTeamFlow(scanner, &out)
	assert.False(t, ok)
	assert.Contains(t, out.String(), "coordinator.md")

	_, err := os.Stat(filepath.Join(destDir, "_team.md"))
	assert.NoError(t, err)
}

func TestRegisterTeamFlowHelpTextShown(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	scanner := bufio.NewScanner(strings.NewReader("q\n"))
	RegisterTeamFlow(scanner, &out)
	assert.Contains(t, out.String(), "CADASTRAR NOVO TIME")
	assert.Contains(t, out.String(), "_team.md")
}

// --- expandHome ---

func TestExpandHomeExpands(t *testing.T) {
	t.Parallel()
	result := expandHome("~/projetos/artigo")
	assert.NotContains(t, result, "~")
	assert.Contains(t, result, "projetos/artigo")
}

func TestExpandHomeAbsolutePassthrough(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "/tmp/algo", expandHome("/tmp/algo"))
}

func TestExpandHomeRelativePassthrough(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "relativo/path", expandHome("relativo/path"))
}
