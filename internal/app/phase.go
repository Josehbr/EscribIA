package app

import (
	"fmt"
	"io"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
	"github.com/Josehbr/EscribIA/internal/tools"
)

// resolveAgentProvider returns the provider for a specific agent.
// Falls back to the session-level provider when the agent has no provider configured or on error.
func resolveAgentProvider(agent team.AgentDefinition, cfg provider.FactoryConfig, fallback provider.Provider) provider.Provider {
	if agent.Provider == "" {
		return fallback
	}
	model := agent.Model
	if model == "inherit" {
		model = ""
	}
	p, err := provider.ResolveProvider(agent.Provider, model, cfg)
	if err != nil {
		return fallback
	}
	return p
}

// agentSystemPrompt returns the system prompt for an agent within a team.
// Uses the agent's own SystemPrompt if set; otherwise falls back to the team-level prompt.
func agentSystemPrompt(agent team.AgentDefinition, t *team.TeamDefinition) string {
	if agent.SystemPrompt != "" {
		return agent.SystemPrompt
	}
	return BuildSystemPrompt(t)
}

// agentRegistry returns a Registry filtered to the tools listed in allowed.
// When allowed is empty the full registry is returned unchanged.
func agentRegistry(reg *tools.Registry, allowed []string) *tools.Registry {
	if len(allowed) == 0 {
		return reg
	}
	filtered := tools.NewRegistry()
	for _, name := range allowed {
		if t, ok := reg.Get(name); ok {
			filtered.Register(t)
		}
	}
	return filtered
}

// displayPhase prints a compact phase/agent banner to out.
func displayPhase(phase team.PhaseDefinition, agent team.AgentDefinition, out io.Writer) {
	icon := "🔹"
	if agent.Name != "" {
		fmt.Fprintf(out, "\n%s [%s — %s]\n", icon, phase.Name, agent.Name)
	} else {
		fmt.Fprintf(out, "\n%s [%s]\n", icon, phase.Name)
	}
}

// phaseLabel returns a compact string like "Escrita (writer)" for display.
func phaseLabel(phase *team.PhaseDefinition) string {
	if phase == nil {
		return ""
	}
	return strings.TrimSpace(phase.Name)
}
