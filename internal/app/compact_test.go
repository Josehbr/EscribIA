package app

import (
	"context"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- shouldCompact ---

func TestShouldCompact(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		tokens int
		window int
		want   bool
	}{
		{"zero tokens", 0, 128000, false},
		{"zero window", 1000, 0, false},
		{"below threshold", 100000, 128000, false},
		{"exactly at threshold", 102400, 128000, false}, // 128000*0.8 = 102400, not strictly greater
		{"above threshold", 102401, 128000, true},
		{"well above threshold", 120000, 128000, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u := provider.Usage{TotalTokens: tt.tokens}
			assert.Equal(t, tt.want, shouldCompact(u, tt.window))
		})
	}
}

// compactMockProvider implementa provider.Provider retornando uma mensagem de resumo.
type compactMockProvider struct {
	summaryContent string
}

func (m *compactMockProvider) CreateStream(_ context.Context, _ provider.StreamParams) (<-chan provider.StreamEvent, error) {
	return nil, nil
}
func (m *compactMockProvider) CreateMessage(_ context.Context, _ provider.MessageParams) (*provider.AssistantMessage, error) {
	return &provider.AssistantMessage{Content: m.summaryContent}, nil
}
func (m *compactMockProvider) Name() string       { return "compact-mock" }
func (m *compactMockProvider) Model() string      { return "compact-model" }
func (m *compactMockProvider) ContextWindow() int { return 128000 }
func (m *compactMockProvider) MaxOutput() int     { return 4096 }

// --- compactMessages ---

func TestCompactMessagesTooFew(t *testing.T) {
	t.Parallel()
	prov := &compactMockProvider{summaryContent: "resumo"}
	msgs := []provider.ChatMessage{
		{Role: "user", Content: "a"},
		{Role: "assistant", Content: "b"},
	}
	result, err := compactMessages(context.Background(), prov, msgs)
	require.NoError(t, err)
	assert.Equal(t, msgs, result)
}

func TestCompactMessagesReducesCount(t *testing.T) {
	t.Parallel()
	prov := &compactMockProvider{summaryContent: "Este é o resumo."}

	msgs := make([]provider.ChatMessage, 20)
	for i := range msgs {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		msgs[i] = provider.ChatMessage{Role: role, Content: "msg"}
	}

	result, err := compactMessages(context.Background(), prov, msgs)
	require.NoError(t, err)
	// 2 (resumo) + keepLastMessages (12) = 14
	assert.Equal(t, 2+keepLastMessages, len(result))
}

func TestCompactMessagesContainsSummary(t *testing.T) {
	t.Parallel()
	prov := &compactMockProvider{summaryContent: "Decisão importante tomada."}

	msgs := make([]provider.ChatMessage, 20)
	for i := range msgs {
		msgs[i] = provider.ChatMessage{Role: "user", Content: "x"}
	}

	result, err := compactMessages(context.Background(), prov, msgs)
	require.NoError(t, err)
	assert.Contains(t, result[0].Content, "Decisão importante tomada.")
}

func TestCompactMessagesPreservesRecent(t *testing.T) {
	t.Parallel()
	prov := &compactMockProvider{summaryContent: "resumo"}

	msgs := make([]provider.ChatMessage, 20)
	for i := range msgs {
		msgs[i] = provider.ChatMessage{Role: "user", Content: "msg-" + string(rune('a'+i))}
	}
	lastContent := msgs[19].Content

	result, err := compactMessages(context.Background(), prov, msgs)
	require.NoError(t, err)
	assert.Equal(t, lastContent, result[len(result)-1].Content)
}
