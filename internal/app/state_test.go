package app

import (
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
	"github.com/stretchr/testify/assert"
)

func makePhases(n int) []team.PhaseDefinition {
	phases := make([]team.PhaseDefinition, n)
	for i := range phases {
		phases[i] = team.PhaseDefinition{ID: string(rune('a' + i)), Name: string(rune('A' + i))}
	}
	return phases
}

func TestAddUsage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		add      provider.Usage
		wantTot  int
	}{
		{"zero", provider.Usage{}, 0},
		{"positive", provider.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15}, 15},
		{"accumulates", provider.Usage{TotalTokens: 100}, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &AppState{}
			s.AddUsage(tt.add)
			assert.Equal(t, tt.wantTot, s.TotalUsage.TotalTokens)
		})
	}
}

func TestAddUsageAccumulates(t *testing.T) {
	t.Parallel()
	s := &AppState{}
	s.AddUsage(provider.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15})
	s.AddUsage(provider.Usage{PromptTokens: 20, CompletionTokens: 10, TotalTokens: 30})
	assert.Equal(t, 30, s.TotalUsage.PromptTokens)
	assert.Equal(t, 15, s.TotalUsage.CompletionTokens)
	assert.Equal(t, 45, s.TotalUsage.TotalTokens)
}

func TestCurrentPhaseNoPhases(t *testing.T) {
	t.Parallel()
	s := &AppState{}
	assert.Nil(t, s.CurrentPhase(nil))
	assert.Nil(t, s.CurrentPhase([]team.PhaseDefinition{}))
}

func TestCurrentPhaseReturnsCorrect(t *testing.T) {
	t.Parallel()
	phases := makePhases(3)
	s := &AppState{PhaseIndex: 1}
	p := s.CurrentPhase(phases)
	assert.NotNil(t, p)
	assert.Equal(t, phases[1].ID, p.ID)
}

func TestCurrentPhaseOutOfBounds(t *testing.T) {
	t.Parallel()
	phases := makePhases(2)
	s := &AppState{PhaseIndex: 99}
	assert.Nil(t, s.CurrentPhase(phases))
}

func TestAdvancePhase(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		startIndex int
		phases     int
		wantOk     bool
		wantIndex  int
	}{
		{"advance from 0", 0, 3, true, 1},
		{"advance from middle", 1, 3, true, 2},
		{"already at last", 2, 3, false, 2},
		{"no phases", 0, 0, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			phases := makePhases(tt.phases)
			s := &AppState{PhaseIndex: tt.startIndex, TurnCount: 5}
			ok := s.AdvancePhase(phases)
			assert.Equal(t, tt.wantOk, ok)
			assert.Equal(t, tt.wantIndex, s.PhaseIndex)
			if ok {
				assert.Equal(t, 0, s.TurnCount, "TurnCount deve ser resetado")
			}
		})
	}
}
