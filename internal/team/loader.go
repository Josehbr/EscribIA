package team

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

//go:embed defaults/*.yaml
var defaultTeamsFS embed.FS

// Loader carrega e mergeia definicoes de times
type Loader struct {
	teamsFS    fs.FS
	embedded   map[string]TeamDefinition
	userDir    string
	projectDir string
}

// NewLoader creates a Loader pre-populated with embedded team definitions.
// Override files from ~/.config/escribia/teams/ and .escribia/teams/ are merged on Load.
// Example: loader := NewLoader(); teams := loader.List()
func NewLoader() *Loader {
	return newLoaderFromFS(defaultTeamsFS)
}

// newLoaderFromFS creates a Loader using teamsFS as the source of embedded teams.
// Accepts any fs.FS — use fstest.MapFS in tests to inject controlled content.
// Example: l := newLoaderFromFS(fstest.MapFS{"defaults/t.yaml": &fstest.MapFile{Data: yaml}})
func newLoaderFromFS(teamsFS fs.FS) *Loader {
	l := &Loader{
		teamsFS:    teamsFS,
		embedded:   make(map[string]TeamDefinition),
		userDir:    filepath.Join(configDir(), "teams"),
		projectDir: ".escribia/teams",
	}
	l.loadEmbedded()
	l.loadUserTeams()
	return l
}

// Load returns the team definition for teamID, applying overrides in order: embedded < user < project.
// Returns error when teamID is not found in the embedded defaults.
// Example: team, err := loader.Load("artigo")
func (l *Loader) Load(teamID string) (*TeamDefinition, error) {
	// 1. Comeca com embedded
	team, ok := l.embedded[teamID]
	if !ok {
		return nil, fmt.Errorf("time '%s' nao encontrado", teamID)
	}

	// 2. Merge com user override (se existir)
	userPath := filepath.Join(l.userDir, teamID+".yaml")
	if _, err := os.Stat(userPath); err == nil {
		if userTeam, err := loadYAML[TeamDefinition](userPath); err == nil {
			team = mergeTeams(team, userTeam)
		}
	}

	// 3. Merge com project override (se existir)
	projectPath := filepath.Join(l.projectDir, teamID+".yaml")
	if _, err := os.Stat(projectPath); err == nil {
		if projTeam, err := loadYAML[TeamDefinition](projectPath); err == nil {
			team = mergeTeams(team, projTeam)
		}
	}

	return &team, nil
}

// List returns all team definitions available from the embedded defaults.
// Example: for _, t := range loader.List() { fmt.Printf("%s: %s\n", t.ID, t.Name) }
func (l *Loader) List() []TeamDefinition {
	list := make([]TeamDefinition, 0, len(l.embedded))
	for _, t := range l.embedded {
		list = append(list, t)
	}
	return list
}

// --- Interno ---

// loadUserTeams scans userDir for YAML files whose IDs are not already in embedded.
// Files with a known ID are skipped here — they are applied as overrides in Load().
func (l *Loader) loadUserTeams() {
	entries, err := os.ReadDir(l.userDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !hasSuffix(entry.Name(), ".yaml") {
			continue
		}
		t, err := loadYAML[TeamDefinition](filepath.Join(l.userDir, entry.Name()))
		if err != nil || t.ID == "" {
			continue
		}
		if _, exists := l.embedded[t.ID]; !exists {
			l.embedded[t.ID] = t
		}
	}
}

func (l *Loader) loadEmbedded() {
	entries, err := fs.ReadDir(l.teamsFS, "defaults")
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() || !hasSuffix(entry.Name(), ".yaml") {
			continue
		}

		content, err := fs.ReadFile(l.teamsFS, "defaults/"+entry.Name())
		if err != nil {
			continue
		}

		var team TeamDefinition
		if err := yaml.Unmarshal(content, &team); err != nil {
			continue
		}

		l.embedded[team.ID] = team
	}
}

func loadYAML[T any](path string) (T, error) {
	var result T
	data, err := os.ReadFile(path)
	if err != nil {
		return result, err
	}
	if err := yaml.Unmarshal(data, &result); err != nil {
		return result, err
	}
	return result, nil
}

// mergeTeams applies non-zero fields from override onto base and returns the merged result.
// Phases are replaced wholesale; agents are merged field-by-field.
func mergeTeams(base, override TeamDefinition) TeamDefinition {
	mergeTopLevelFields(&base, override)
	if len(override.Phases) > 0 {
		base.Phases = override.Phases
	}
	for id, agent := range override.Agents {
		base.Agents[id] = mergeAgent(base.Agents[id], agent)
	}
	return base
}

// mergeTopLevelFields copies non-empty string fields from override into base.
func mergeTopLevelFields(base *TeamDefinition, override TeamDefinition) {
	if override.Name != "" {
		base.Name = override.Name
	}
	if override.Description != "" {
		base.Description = override.Description
	}
	if override.Icon != "" {
		base.Icon = override.Icon
	}
	if override.DefaultProvider != "" {
		base.DefaultProvider = override.DefaultProvider
	}
	if override.DefaultModel != "" {
		base.DefaultModel = override.DefaultModel
	}
}

// mergeAgent merges override fields into base, returning the updated AgentDefinition.
// "inherit" is a sentinel value that keeps the base model unchanged.
func mergeAgent(base, override AgentDefinition) AgentDefinition {
	if override.Name != "" {
		base.Name = override.Name
	}
	if override.Role != "" {
		base.Role = override.Role
	}
	if override.Model != "" && override.Model != "inherit" {
		base.Model = override.Model
	}
	if override.Provider != "" {
		base.Provider = override.Provider
	}
	if override.MaxTurns > 0 {
		base.MaxTurns = override.MaxTurns
	}
	if len(override.Tools) > 0 {
		base.Tools = override.Tools
	}
	if override.SystemPrompt != "" {
		base.SystemPrompt = override.SystemPrompt
	}
	return base
}

func configDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "escribia")
}

func hasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}
