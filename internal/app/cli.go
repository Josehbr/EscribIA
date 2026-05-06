package app

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
)

// registerNewTeamID is a sentinel returned by SelectTeam when the user chooses to register a new team.
const registerNewTeamID = "__register__"

// SelectTeam prompts the user to pick one team from the list.
// Returns nil on EOF, "q", or empty input.
// Returns a sentinel with ID == registerNewTeamID when the user types "n".
// Example: t := SelectTeam(loader.List(), scanner)
func SelectTeam(teams []team.TeamDefinition, scanner *bufio.Scanner) *team.TeamDefinition {
	fmt.Println("Times disponíveis:")
	for i, t := range teams {
		fmt.Printf("  %d. %s %s - %s\n", i+1, t.Icon, t.Name, t.Description)
	}
	fmt.Println("  n. Cadastrar novo time")
	for {
		fmt.Print("\nSelecione (número, n ou q): ")
		if !scanner.Scan() {
			return nil
		}
		input := strings.TrimSpace(scanner.Text())
		switch input {
		case "", "q":
			return nil
		case "n":
			return &team.TeamDefinition{ID: registerNewTeamID}
		}
		num, err := strconv.Atoi(input)
		if err != nil || num < 1 || num > len(teams) {
			fmt.Printf("  Opção inválida. Digite um número entre 1 e %d, n ou q.\n", len(teams))
			continue
		}
		return &teams[num-1]
	}
}

// HandleCommand dispatches a slash command.
// Returns (quit=true, nil) on exit; (false, newProvider) when provider is switched; (false, nil) otherwise.
// Side-effects on state: /new sets ResetRequested; /next advances the phase.
// Example: quit, newProv := HandleCommand("/quit", prov, sess, state)
func HandleCommand(input string, prov provider.Provider, sess *AppSession, state *AppState) (bool, provider.Provider) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return false, nil
	}
	switch parts[0] {
	case "/quit", "/exit", "/q":
		return true, nil
	case "/provider":
		return false, switchProvider(parts, sess.FactoryCfg)
	case "/clear":
		fmt.Print("\033[H\033[2J")
	case "/new":
		state.ResetRequested = true
		fmt.Print("\033[H\033[2J")
	case "/next":
		if state.AdvancePhase(sess.Team.Phases) {
			phase := state.CurrentPhase(sess.Team.Phases)
			fmt.Printf("Avançando para fase: %s\n", phaseLabel(phase))
		} else {
			fmt.Println("[Última fase — não há próxima]")
		}
	case "/tokens":
		u := state.TotalUsage
		fmt.Printf("Tokens acumulados: prompt=%d, completion=%d, total=%d\n",
			u.PromptTokens, u.CompletionTokens, u.TotalTokens)
	case "/export":
		fmt.Println("\nExportando vault...")
		if err := exportVault(sess.VaultPath, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao exportar: %v\n", err)
		}
	case "/help":
		printHelp()
	default:
		fmt.Printf("Comando desconhecido: %s\n", parts[0])
	}
	return false, nil
}

func switchProvider(parts []string, factoryCfg provider.FactoryConfig) provider.Provider {
	if len(parts) < 2 {
		fmt.Println("Uso: /provider <openrouter|studiolm>")
		return nil
	}
	newProv, err := provider.ResolveProvider(parts[1], "", factoryCfg)
	if err != nil {
		fmt.Printf("Erro: %v\n", err)
		return nil
	}
	fmt.Printf("Provider: %s (%s)\n\n", newProv.Name(), newProv.Model())
	return newProv
}

func printHelp() {
	fmt.Println("Comandos:")
	fmt.Println("  /quit, /q     - Sair")
	fmt.Println("  /new          - Nova sessão (limpa histórico)")
	fmt.Println("  /next         - Avançar para próxima fase")
	fmt.Println("  /provider     - Trocar provider")
	fmt.Println("  /tokens       - Mostrar uso de tokens acumulado")
	fmt.Println("  /export       - Exportar vault sem comentários de agentes")
	fmt.Println("  /clear        - Limpar tela")
	fmt.Println("  /help         - Esta ajuda")
}
