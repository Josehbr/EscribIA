package app

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
)

// ChatLoop runs the main REPL: reads user input, dispatches commands or LLM turns.
// Example: ChatLoop(ctx, sess, bufio.NewScanner(os.Stdin))
func ChatLoop(ctx context.Context, sess *AppSession, scanner *bufio.Scanner) {
	messages := []provider.ChatMessage{}
	prov := sess.Provider
	runner := NewTurnRunner(sess.Registry, scanner, os.Stdout)

	fmt.Println("Comandos: /quit, /provider <nome>, /clear, /help")
	fmt.Println("Digite sua mensagem ou pergunta para comecar.")
	fmt.Println()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if strings.HasPrefix(input, "/") {
			quit, newProv := HandleCommand(input, prov, sess.FactoryCfg)
			if quit {
				break
			}
			if newProv != nil {
				prov = newProv
			}
			continue
		}
		messages = append(messages, provider.ChatMessage{Role: "user", Content: input})
		messages = runner.ExecuteTurn(ctx, prov, sess.SystemPrompt, messages)
		if ctx.Err() != nil {
			fmt.Println("\n[Interrompido]")
			break
		}
	}
}
