package app

import (
	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
)

// AppState holds mutable runtime state for a ChatLoop session.
type AppState struct {
	TotalUsage     provider.Usage
	PhaseIndex     int
	TurnCount      int
	ResetRequested bool // set by /new; loop resets messages and clears this flag
}

func (s *AppState) AddUsage(u provider.Usage) {
	s.TotalUsage.PromptTokens += u.PromptTokens
	s.TotalUsage.CompletionTokens += u.CompletionTokens
	s.TotalUsage.TotalTokens += u.TotalTokens
}

// CurrentPhase returns the active phase, or nil when no phases are defined.
func (s *AppState) CurrentPhase(phases []team.PhaseDefinition) *team.PhaseDefinition {
	if len(phases) == 0 || s.PhaseIndex >= len(phases) {
		return nil
	}
	return &phases[s.PhaseIndex]
}

// AdvancePhase moves to the next phase and resets TurnCount.
// Returns false when already at the last phase.
func (s *AppState) AdvancePhase(phases []team.PhaseDefinition) bool {
	if s.PhaseIndex >= len(phases)-1 {
		return false
	}
	s.PhaseIndex++
	s.TurnCount = 0
	return true
}
