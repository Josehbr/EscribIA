package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
)

const keepLastMessages = 12

// shouldCompact reports whether the conversation history should be compacted.
func shouldCompact(used provider.Usage, contextWindow int) bool {
	if contextWindow <= 0 || used.TotalTokens <= 0 {
		return false
	}
	return used.TotalTokens > int(float64(contextWindow)*0.8)
}

// compactMessages summarizes the older portion of messages, keeping the last keepLastMessages.
// Returns the original slice unchanged on error.
func compactMessages(ctx context.Context, prov provider.Provider, messages []provider.ChatMessage) ([]provider.ChatMessage, error) {
	if len(messages) <= keepLastMessages {
		return messages, nil
	}
	older := messages[:len(messages)-keepLastMessages]
	recent := messages[len(messages)-keepLastMessages:]

	summary, err := summarizeOlderMessages(ctx, prov, older)
	if err != nil {
		return messages, err
	}

	compacted := []provider.ChatMessage{
		{Role: "user", Content: fmt.Sprintf("[Resumo da conversa anterior]\n%s", summary)},
		{Role: "assistant", Content: "Entendido. Continuarei com base nesse contexto."},
	}
	return append(compacted, recent...), nil
}

func summarizeOlderMessages(ctx context.Context, prov provider.Provider, older []provider.ChatMessage) (string, error) {
	var sb strings.Builder
	for _, m := range older {
		sb.WriteString(m.Role + ": " + m.Content + "\n")
	}
	prompt := "Resuma a seguinte conversa de forma concisa, preservando decisões, contexto e informações importantes:\n\n" + sb.String()

	msg, err := prov.CreateMessage(ctx, provider.MessageParams{
		Model:     prov.Model(),
		Messages:  []provider.ChatMessage{{Role: "user", Content: prompt}},
		MaxTokens: 1000,
	})
	if err != nil {
		return "", fmt.Errorf("sumarizar: %w", err)
	}
	return msg.Content, nil
}
