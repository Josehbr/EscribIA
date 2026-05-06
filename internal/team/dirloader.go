package team

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type teamFileMeta struct {
	ID              string            `yaml:"id"`
	Name            string            `yaml:"name"`
	Description     string            `yaml:"description"`
	Icon            string            `yaml:"icon"`
	DefaultProvider string            `yaml:"default_provider"`
	DefaultModel    string            `yaml:"default_model"`
	Phases          []PhaseDefinition `yaml:"phases"`
}

type agentFileMeta struct {
	Name     string   `yaml:"name"`
	Role     string   `yaml:"role"`
	Model    string   `yaml:"model"`
	Provider string   `yaml:"provider"`
	MaxTurns int      `yaml:"max_turns"`
	Tools    []string `yaml:"tools"`
}

// parseFrontmatter splits a markdown file into YAML frontmatter bytes and a plain-text body.
// Returns nil frontmatter and the full content as body when no --- delimiters are found.
func parseFrontmatter(content []byte) (fm []byte, body string) {
	s := string(content)
	if !strings.HasPrefix(s, "---\n") {
		return nil, strings.TrimSpace(s)
	}
	rest := s[4:] // skip opening ---\n
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return nil, strings.TrimSpace(s)
	}
	fm = []byte(rest[:idx])
	body = strings.TrimSpace(rest[idx+4:]) // skip \n---
	return fm, body
}

// LoadFromDir reads a team definition from a directory containing _team.md and agent .md files.
// Each agent .md uses YAML frontmatter for config; the file body becomes the system prompt.
func LoadFromDir(dirPath string) (*TeamDefinition, error) {
	teamContent, err := os.ReadFile(filepath.Join(dirPath, "_team.md"))
	if err != nil {
		return nil, fmt.Errorf("_team.md não encontrado em %q: %w", dirPath, err)
	}

	fm, _ := parseFrontmatter(teamContent)
	if fm == nil {
		return nil, fmt.Errorf("_team.md: frontmatter YAML ausente (o arquivo deve começar com ---)")
	}

	var meta teamFileMeta
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return nil, fmt.Errorf("_team.md: erro ao ler frontmatter: %w", err)
	}
	if meta.ID == "" {
		return nil, fmt.Errorf("_team.md: campo 'id' é obrigatório")
	}

	def := &TeamDefinition{
		ID:              meta.ID,
		Name:            meta.Name,
		Description:     meta.Description,
		Icon:            meta.Icon,
		DefaultProvider: meta.DefaultProvider,
		DefaultModel:    meta.DefaultModel,
		Phases:          meta.Phases,
		Agents:          make(map[string]AgentDefinition),
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("ler diretório %q: %w", dirPath, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !hasSuffix(entry.Name(), ".md") || entry.Name() == "_team.md" {
			continue
		}
		agentID := strings.TrimSuffix(entry.Name(), ".md")
		content, err := os.ReadFile(filepath.Join(dirPath, entry.Name()))
		if err != nil {
			continue
		}
		agentFM, body := parseFrontmatter(content)
		var agentMeta agentFileMeta
		if agentFM != nil {
			yaml.Unmarshal(agentFM, &agentMeta) //nolint:errcheck — partial data is acceptable
		}
		def.Agents[agentID] = AgentDefinition{
			Name:         agentMeta.Name,
			Role:         agentMeta.Role,
			Model:        agentMeta.Model,
			Provider:     agentMeta.Provider,
			MaxTurns:     agentMeta.MaxTurns,
			Tools:        agentMeta.Tools,
			SystemPrompt: body,
		}
	}

	return def, nil
}

// ValidateTeamDir checks that a TeamDefinition is complete and consistent.
// Returns a slice of human-readable error strings; empty means valid.
func ValidateTeamDir(def *TeamDefinition) []string {
	var errs []string
	if def.Name == "" {
		errs = append(errs, "campo 'name' é obrigatório em _team.md")
	}
	if def.DefaultProvider == "" {
		errs = append(errs, "campo 'default_provider' é obrigatório em _team.md")
	}
	if len(def.Phases) == 0 {
		errs = append(errs, "pelo menos uma fase deve ser definida em _team.md")
	}
	if len(def.Agents) == 0 {
		errs = append(errs, "nenhum arquivo de agente .md encontrado no diretório")
	}
	for _, phase := range def.Phases {
		if _, ok := def.Agents[phase.Agent]; !ok {
			errs = append(errs, fmt.Sprintf(
				"fase '%s': agente '%s' não tem arquivo .md correspondente", phase.ID, phase.Agent,
			))
		}
	}
	for id, agent := range def.Agents {
		if agent.SystemPrompt == "" {
			errs = append(errs, fmt.Sprintf("agente '%s': corpo do .md (system prompt) está vazio", id))
		}
	}
	return errs
}
