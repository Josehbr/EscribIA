package app

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/team"
	"github.com/Josehbr/EscribIA/internal/tools"
	"github.com/Josehbr/EscribIA/internal/vault"
)

// AppSession holds all state for a single EscribIA session.
type AppSession struct {
	Team         *team.TeamDefinition
	FactoryCfg   provider.FactoryConfig
	Provider     provider.Provider
	Registry     *tools.Registry
	SystemPrompt string
	VaultPath    string
}

// Setup initializes a session via user interactions (team selection, vault path, provider creation).
// Returns nil, nil when the user cancels team selection.
// Example: sess, err := Setup(scanner)
func Setup(scanner *bufio.Scanner) (*AppSession, error) {
	loader := team.NewLoader()
	availableTeams := loader.List()
	if len(availableTeams) == 0 {
		return nil, fmt.Errorf("nenhum time encontrado em %q", "defaults/*.yaml")
	}

	var selectedTeam *team.TeamDefinition
	for {
		choice := SelectTeam(availableTeams, scanner)
		if choice == nil {
			return nil, nil
		}
		if choice.ID != registerNewTeamID {
			selectedTeam = choice
			break
		}
		if RegisterTeamFlow(scanner, os.Stdout) {
			// Reload so the new team appears in the list
			loader = team.NewLoader()
			availableTeams = loader.List()
		}
	}
	fmt.Printf("\nTime selecionado: %s %s\nDescricao: %s\n\n", selectedTeam.Icon, selectedTeam.Name, selectedTeam.Description)

	vaultPath, err := promptVaultPath(scanner, selectedTeam.ID)
	if err != nil {
		return nil, err
	}

	factoryCfg, err := provider.LoadFactoryConfig("")
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar config: %w", err)
	}

	prov, err := provider.ResolveProvider(selectedTeam.DefaultProvider, selectedTeam.DefaultModel, factoryCfg)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar provider: %w\nDica: defina OPENROUTER_API_KEY ou ESCRIBIA_PROVIDER=studiolm", err)
	}
	fmt.Printf("Provider: %s (%s)\n", prov.Name(), prov.Model())

	reg, err := buildRegistry(vaultPath)
	if err != nil {
		return nil, err
	}

	return &AppSession{
		Team:         selectedTeam,
		FactoryCfg:   factoryCfg,
		Provider:     prov,
		Registry:     reg,
		SystemPrompt: BuildSystemPrompt(selectedTeam),
		VaultPath:    vaultPath,
	}, nil
}

// promptVaultPath asks the user for a vault directory path.
// Pressing Enter accepts the default (~/EscribIA-Vault/<teamID>).
// A leading ~/ is expanded to the user's home directory.
func promptVaultPath(scanner *bufio.Scanner, teamID string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("obter home directory: %w", err)
	}
	defaultPath := filepath.Join(home, "EscribIA-Vault", teamID)

	fmt.Printf("Vault path [~/EscribIA-Vault/%s]: ", teamID)
	if !scanner.Scan() {
		return defaultPath, nil
	}
	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		return defaultPath, nil
	}
	return expandHome(input), nil
}

// buildRegistry creates the vault at vaultPath and registers all standard tools.
func buildRegistry(vaultPath string) (*tools.Registry, error) {
	v, err := vault.NewVault(vaultPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar vault: %w", err)
	}
	fmt.Printf("Vault: %s\n\n", v.BasePath())

	reg := tools.NewRegistry()
	reg.Register(tools.NewFileReadTool(v))
	reg.Register(tools.NewFileWriteTool(v))
	reg.Register(tools.NewFileEditTool(v))
	reg.Register(tools.NewListFilesTool(v))
	reg.Register(tools.NewAskUserTool())
	reg.Register(tools.NewWebSearchTool())
	return reg, nil
}

// BuildSystemPrompt generates the assistant system prompt for the given team.
// Example: prompt := BuildSystemPrompt(team)
func BuildSystemPrompt(t *team.TeamDefinition) string {
	return fmt.Sprintf(
		"Você é o assistente EscribIA trabalhando no time \"%s\".\nO time é composto por: %s.\n\n"+
			"Você tem acesso a ferramentas para ler e escrever arquivos no vault.\n"+
			"Use FileRead para ler arquivos, FileWrite para criar, FileEdit para editar seções,\n"+
			"ListFiles para ver arquivos disponíveis, e AskUser para perguntar ao usuário.\n\n"+
			"Trabalhe colaborativamente com o usuário para produzir o melhor conteúdo possível.",
		t.Name, listAgentNames(t),
	)
}

func listAgentNames(t *team.TeamDefinition) string {
	names := make([]string, 0, len(t.Agents))
	for _, a := range t.Agents {
		names = append(names, a.Name)
	}
	return strings.Join(names, ", ")
}
