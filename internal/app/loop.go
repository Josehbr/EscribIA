package app

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/session"
	"github.com/Josehbr/EscribIA/internal/team"
	"github.com/Josehbr/EscribIA/internal/tools"
)

// ChatLoop runs the main REPL: reads user input, dispatches commands or LLM turns.
func ChatLoop(ctx context.Context, sess *AppSession, scanner *bufio.Scanner) {
	messages := []provider.ChatMessage{}
	state := &AppState{}
	prov := sess.Provider

	sessionID := sess.Team.ID + "-" + fmt.Sprintf("%d", time.Now().Unix())
	store, err := session.NewStorage(sessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Aviso: persistência de sessão desabilitada: %v\n", err)
		store = nil
	}

	fmt.Println("Comandos: /quit, /new, /next, /provider <nome>, /tokens, /export, /clear, /help")
	fmt.Println("Digite sua mensagem para começar.")

	for {
		if ctx.Err() != nil {
			fmt.Println("\n[Interrompido]")
			break
		}

		currentProv, systemPrompt, reg := resolveCurrentAgent(sess, state, prov)

		fmt.Print("\n> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if strings.HasPrefix(input, "/") {
			quit, newProv := HandleCommand(input, currentProv, sess, state)
			if quit {
				break
			}
			if newProv != nil {
				prov = newProv
			}
			if state.ResetRequested {
				messages = []provider.ChatMessage{}
				state.ResetRequested = false
				state.PhaseIndex = 0
				state.TurnCount = 0
				fmt.Println("[Nova sessão iniciada]")
			}
			continue
		}

		userMsg := provider.ChatMessage{Role: "user", Content: input}
		messages = append(messages, userMsg)
		persistMsg(store, userMsg, state, sess.Team.Phases)

		// Use per-agent registry with its own orchestrator to enforce tool restrictions.
		agentRunner := &TurnRunner{orch: tools.NewOrchestrator(reg), reg: reg, scanner: scanner, output: os.Stdout}
		var usage provider.Usage
		messages, usage = agentRunner.ExecuteTurn(ctx, currentProv, systemPrompt, messages)
		state.AddUsage(usage)
		state.TurnCount++

		for i := len(messages) - 1; i >= 0; i-- {
			if messages[i].Role == "assistant" {
				persistMsg(store, messages[i], state, sess.Team.Phases)
				break
			}
		}

		checkAutoAdvance(sess, state)

		if shouldCompact(usage, currentProv.ContextWindow()) {
			fmt.Fprintln(os.Stdout, "[Compactando contexto...]")
			if compacted, compErr := compactMessages(ctx, currentProv, messages); compErr == nil {
				messages = compacted
			}
		}
	}
}

func resolveCurrentAgent(sess *AppSession, state *AppState, fallback provider.Provider) (provider.Provider, string, *tools.Registry) {
	phase := state.CurrentPhase(sess.Team.Phases)
	if phase == nil {
		return fallback, sess.SystemPrompt, sess.Registry
	}
	agent, ok := sess.Team.Agents[phase.Agent]
	if !ok {
		return fallback, sess.SystemPrompt, sess.Registry
	}
	displayPhase(*phase, agent, os.Stdout)
	return resolveAgentProvider(agent, sess.FactoryCfg, fallback),
		agentSystemPrompt(agent, sess.Team),
		agentRegistry(sess.Registry, agent.Tools)
}

func checkAutoAdvance(sess *AppSession, state *AppState) {
	phase := state.CurrentPhase(sess.Team.Phases)
	if phase == nil || !phase.AutoAdvance {
		return
	}
	agent, ok := sess.Team.Agents[phase.Agent]
	if !ok || agent.MaxTurns <= 0 {
		return
	}
	if state.TurnCount >= agent.MaxTurns {
		if state.AdvancePhase(sess.Team.Phases) {
			next := state.CurrentPhase(sess.Team.Phases)
			fmt.Printf("\n[Auto-avançando para: %s]\n", phaseLabel(next))
		}
	}
}

func persistMsg(store *session.Storage, msg provider.ChatMessage, state *AppState, phases []team.PhaseDefinition) {
	if store == nil {
		return
	}
	phaseID := ""
	if p := state.CurrentPhase(phases); p != nil {
		phaseID = p.ID
	}
	if err := store.Append(msg, phaseID); err != nil {
		fmt.Fprintf(os.Stderr, "Aviso: falha ao persistir: %v\n", err)
	}
}
