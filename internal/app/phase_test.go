package app

import (
	"strings"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
	"github.com/Josehbr/EscribIA/internal/tools"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- agentRegistry ---

func TestAgentRegistryEmptyAllowedReturnsAll(t *testing.T) {
	t.Parallel()
	reg := tools.NewRegistry()
	reg.Register(tools.NewAskUserTool())
	reg.Register(tools.NewWebSearchTool())

	result := agentRegistry(reg, nil)
	assert.Same(t, reg, result)
}

func TestAgentRegistryFiltersToAllowed(t *testing.T) {
	t.Parallel()
	reg := tools.NewRegistry()
	reg.Register(tools.NewAskUserTool())
	reg.Register(tools.NewWebSearchTool())

	result := agentRegistry(reg, []string{"AskUser"})
	list := result.List()
	require.Len(t, list, 1)
	assert.Equal(t, "AskUser", list[0].Name())
}

func TestAgentRegistryUnknownToolsSkipped(t *testing.T) {
	t.Parallel()
	reg := tools.NewRegistry()
	reg.Register(tools.NewAskUserTool())

	result := agentRegistry(reg, []string{"NaoExiste", "AskUser"})
	list := result.List()
	require.Len(t, list, 1)
	assert.Equal(t, "AskUser", list[0].Name())
}

func TestAgentRegistryAllUnknownReturnsEmpty(t *testing.T) {
	t.Parallel()
	reg := tools.NewRegistry()
	reg.Register(tools.NewAskUserTool())

	result := agentRegistry(reg, []string{"NaoExiste"})
	assert.Empty(t, result.List())
}

// --- resolveAgentProvider ---

func TestResolveAgentProviderEmptyUseFallback(t *testing.T) {
	t.Parallel()
	fallback := &mockCLIProvider{}
	agent := team.AgentDefinition{Provider: ""}

	result := resolveAgentProvider(agent, fakeFactoryConfig(), fallback)
	assert.Same(t, fallback, result)
}

func TestResolveAgentProviderNotInCfgUsesFallback(t *testing.T) {
	t.Parallel()
	fallback := &mockCLIProvider{}
	agent := team.AgentDefinition{Provider: "naoexiste"}
	// Config vazio: nenhum provider disponível → ResolveProvider retorna erro → usa fallback
	emptyCfg := provider.FactoryConfig{Providers: map[string]provider.ProviderDefinition{}}

	result := resolveAgentProvider(agent, emptyCfg, fallback)
	assert.Same(t, fallback, result)
}

func TestResolveAgentProviderValid(t *testing.T) {
	t.Parallel()
	fallback := &mockCLIProvider{}
	agent := team.AgentDefinition{Provider: "studiolm"}

	result := resolveAgentProvider(agent, fakeFactoryConfig(), fallback)
	assert.NotSame(t, fallback, result)
	assert.Equal(t, "Studio LM", result.Name())
}

func TestResolveAgentProviderInheritModel(t *testing.T) {
	t.Parallel()
	fallback := &mockCLIProvider{}
	agent := team.AgentDefinition{Provider: "studiolm", Model: "inherit"}

	result := resolveAgentProvider(agent, fakeFactoryConfig(), fallback)
	assert.NotNil(t, result)
	assert.Equal(t, "Studio LM", result.Name())
}

// --- agentSystemPrompt ---

func TestAgentSystemPromptPrefersAgent(t *testing.T) {
	t.Parallel()
	td := &team.TeamDefinition{Name: "Time"}
	agent := team.AgentDefinition{SystemPrompt: "Prompt do agente específico."}

	result := agentSystemPrompt(agent, td)
	assert.Equal(t, "Prompt do agente específico.", result)
}

func TestAgentSystemPromptFallsBackToTeam(t *testing.T) {
	t.Parallel()
	td := &team.TeamDefinition{Name: "Artigo"}
	agent := team.AgentDefinition{SystemPrompt: ""}

	result := agentSystemPrompt(agent, td)
	assert.Contains(t, result, "Artigo")
}

// --- displayPhase ---

func TestDisplayPhaseWithAgent(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	phase := team.PhaseDefinition{ID: "escrita", Name: "Escrita"}
	agent := team.AgentDefinition{Name: "Escritor"}

	displayPhase(phase, agent, &out)
	assert.Contains(t, out.String(), "Escrita")
	assert.Contains(t, out.String(), "Escritor")
}

func TestDisplayPhaseWithoutAgentName(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	phase := team.PhaseDefinition{ID: "rev", Name: "Revisão"}
	agent := team.AgentDefinition{}

	displayPhase(phase, agent, &out)
	assert.Contains(t, out.String(), "Revisão")
}

// --- phaseLabel ---

func TestPhaseLabelNil(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "", phaseLabel(nil))
}

func TestPhaseLabelReturnsName(t *testing.T) {
	t.Parallel()
	p := &team.PhaseDefinition{Name: "  Escrita  "}
	assert.Equal(t, "Escrita", phaseLabel(p))
}
