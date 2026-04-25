package app

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
)

// SelectTeam prompts the user to pick one team from the list.
// Returns nil on EOF or when the user types "q" or an empty line.
// Example: t := SelectTeam(loader.List(), scanner)
func SelectTeam(teams []team.TeamDefinition, scanner *bufio.Scanner) *team.TeamDefinition {
	fmt.Println("Times disponiveis:")
	for i, t := range teams {
		fmt.Printf("  %d. %s %s - %s\n", i+1, t.Icon, t.Name, t.Description)
	}
	for {
		fmt.Print("\nSelecione um time (numero): ")
		if !scanner.Scan() {
			return nil
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" || input == "q" {
			return nil
		}
		num, err := strconv.Atoi(input)
		if err != nil || num < 1 || num > len(teams) {
			fmt.Println("Opcao invalida. Tente novamente.")
			continue
		}
		return &teams[num-1]
	}
}

// HandleCommand dispatches a slash command. Returns (quit=true, nil) on exit commands,
// (false, newProvider) when the provider is switched, or (false, nil) otherwise.
// Example: quit, newProv := HandleCommand("/quit", prov, cfg)
func HandleCommand(input string, prov provider.Provider, factoryCfg provider.FactoryConfig) (bool, provider.Provider) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return false, nil
	}
	switch parts[0] {
	case "/quit", "/exit", "/q":
		return true, nil
	case "/provider":
		return false, switchProvider(parts, factoryCfg)
	case "/clear":
		fmt.Print("\033[H\033[2J")
	case "/help":
		printHelp()
	default:
		fmt.Printf("Comando desconhecido: %s\n", parts[0])
	}
	return false, nil
}

// switchProvider resolves and returns a new provider from the given /provider command parts.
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
	fmt.Println("  /quit, /q    - Sair")
	fmt.Println("  /provider    - Trocar provider")
	fmt.Println("  /clear       - Limpar tela")
	fmt.Println("  /help        - Esta ajuda")
}
