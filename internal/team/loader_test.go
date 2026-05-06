package team

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLoaderLoadsEmbeddedTeams(t *testing.T) {
	loader := NewLoader()
	require.NotNil(t, loader)

	list := loader.List()
	assert.GreaterOrEqual(t, len(list), 1, "deve carregar pelo menos 1 time embedded")
}

func TestLoaderListReturnsTeams(t *testing.T) {
	loader := NewLoader()
	list := loader.List()

	// Verifica que todos os 4 times padrao estao carregados
	ids := make(map[string]bool)
	for _, team := range list {
		ids[team.ID] = true
		assert.NotEmpty(t, team.Name)
		assert.NotEmpty(t, team.ID)
	}

	assert.Contains(t, ids, "artigo")
	assert.Contains(t, ids, "relatorio")
	assert.Contains(t, ids, "roteiro")
	assert.Contains(t, ids, "academico")
}

func TestLoaderLoadArtigo(t *testing.T) {
	loader := NewLoader()
	team, err := loader.Load("artigo")
	require.NoError(t, err)
	require.NotNil(t, team)

	assert.Equal(t, "artigo", team.ID)
	assert.Equal(t, "Artigo / Blog Post", team.Name)
	assert.Equal(t, "📝", team.Icon)
	assert.NotEmpty(t, team.DefaultProvider)
	assert.NotEmpty(t, team.DefaultModel)

	// Verifica fases
	assert.GreaterOrEqual(t, len(team.Phases), 1)
	assert.Equal(t, "contextualizing", team.Phases[0].ID)
	assert.Equal(t, "coordinator", team.Phases[0].Agent)

	// Verifica agentes
	assert.GreaterOrEqual(t, len(team.Agents), 1)
	assert.Contains(t, team.Agents, "coordinator")
	assert.NotEmpty(t, team.Agents["coordinator"].Name)
	assert.NotEmpty(t, team.Agents["coordinator"].SystemPrompt)
}

func TestLoaderLoadNotFound(t *testing.T) {
	loader := NewLoader()
	team, err := loader.Load("nao-existe")
	assert.Error(t, err)
	assert.Nil(t, team)
	assert.Contains(t, err.Error(), "nao encontrado")
}

func TestLoadYAML(t *testing.T) {
	tmpDir := t.TempDir()
	yamlContent := `
id: test-team
name: "Test Team"
description: "A test team"
icon: "🧪"
`
	path := filepath.Join(tmpDir, "test.yaml")
	err := os.WriteFile(path, []byte(yamlContent), 0644)
	require.NoError(t, err)

	team, err := loadYAML[TeamDefinition](path)
	require.NoError(t, err)
	assert.Equal(t, "test-team", team.ID)
	assert.Equal(t, "Test Team", team.Name)
	assert.Equal(t, "🧪", team.Icon)
}

func TestLoadYAMLNotFound(t *testing.T) {
	_, err := loadYAML[TeamDefinition]("/caminho/que/nao/existe.yaml")
	assert.Error(t, err)
}

func TestMergeTeams(t *testing.T) {
	base := TeamDefinition{
		ID:              "test",
		Name:            "Base Name",
		Description:     "Base Desc",
		DefaultProvider: "openrouter",
		DefaultModel:    "model-a",
		Phases: []PhaseDefinition{
			{ID: "phase1", Name: "Phase 1"},
		},
		Agents: map[string]AgentDefinition{
			"agent1": {Name: "Agent 1", Model: "inherit", MaxTurns: 10},
			"agent2": {Name: "Agent 2", Model: "model-b"},
		},
	}

	override := TeamDefinition{
		Name:         "Overridden Name",
		DefaultModel: "model-c",
		Phases: []PhaseDefinition{
			{ID: "phase2", Name: "Phase 2"},
		},
		Agents: map[string]AgentDefinition{
			"agent1": {Name: "Agent 1 Updated", Model: "model-d", MaxTurns: 20},
			"agent3": {Name: "Agent 3"},
		},
	}

	result := mergeTeams(base, override)

	// Campos simples sobrescritos
	assert.Equal(t, "Overridden Name", result.Name)
	assert.Equal(t, "model-c", result.DefaultModel)
	assert.Equal(t, "openrouter", result.DefaultProvider) // nao sobrescrito

	// Fases sobrescritas completamente
	assert.Len(t, result.Phases, 1)
	assert.Equal(t, "phase2", result.Phases[0].ID)

	// Agentes mergeados
	assert.Len(t, result.Agents, 3)
	assert.Equal(t, "Agent 1 Updated", result.Agents["agent1"].Name)
	assert.Equal(t, "model-d", result.Agents["agent1"].Model) // sobrescrito
	assert.Equal(t, 20, result.Agents["agent1"].MaxTurns)     // sobrescrito
	assert.Equal(t, "Agent 2", result.Agents["agent2"].Name)  // inalterado
	assert.Equal(t, "Agent 3", result.Agents["agent3"].Name)  // novo
}

func TestMergeTeamsEmptyOverride(t *testing.T) {
	base := TeamDefinition{
		ID:   "test",
		Name: "Base",
		Agents: map[string]AgentDefinition{
			"a1": {Name: "A1"},
		},
	}
	override := TeamDefinition{}

	result := mergeTeams(base, override)
	assert.Equal(t, "Base", result.Name)
	assert.Len(t, result.Agents, 1)
}

func TestMergeTeamsAgentInheritModel(t *testing.T) {
	base := TeamDefinition{
		Agents: map[string]AgentDefinition{
			"writer": {Name: "Writer", Model: "model-a"},
		},
	}
	override := TeamDefinition{
		Agents: map[string]AgentDefinition{
			"writer": {Name: "Writer", Model: "inherit"}, // nao deve sobrescrever
		},
	}

	result := mergeTeams(base, override)
	assert.Equal(t, "model-a", result.Agents["writer"].Model)
}

func TestHasSuffix(t *testing.T) {
	assert.True(t, hasSuffix("test.yaml", ".yaml"))
	assert.True(t, hasSuffix("a", "a"))
	assert.False(t, hasSuffix("test.yml", ".yaml"))
	assert.False(t, hasSuffix("a", "ab"))
	assert.False(t, hasSuffix("", ".yaml"))
}

func TestConfigDir(t *testing.T) {
	dir := configDir()
	assert.NotEmpty(t, dir)
	assert.Contains(t, dir, ".config")
	assert.Contains(t, dir, "escribia")
}

func TestPhaseDefinitionFields(t *testing.T) {
	p := PhaseDefinition{
		ID:          "writing",
		Name:        "Escrita",
		Description: "Fase de escrita",
		Agent:       "writer",
		AutoAdvance: true,
	}
	assert.Equal(t, "writing", p.ID)
	assert.True(t, p.AutoAdvance)
}

func TestAgentDefinitionFields(t *testing.T) {
	a := AgentDefinition{
		Name:         "Writer",
		Role:         "Escreve o artigo",
		Model:        "claude-sonnet",
		Provider:     "openrouter",
		MaxTurns:     20,
		Tools:        []string{"FileRead", "FileWrite"},
		SystemPrompt: "Voce e um escritor.",
	}
	assert.Equal(t, "Writer", a.Name)
	assert.Len(t, a.Tools, 2)
	assert.Equal(t, 20, a.MaxTurns)
}

// --- Times definidos pelo usuário ---

func TestLoaderListIncludesUserDefinedTeam(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	userTeamsDir := filepath.Join(tmpHome, ".config", "escribia", "teams")
	require.NoError(t, os.MkdirAll(userTeamsDir, 0700))

	yaml := "id: meu-time\nname: \"Meu Time\"\nicon: \"🚀\"\ndefault_provider: studiolm\ndefault_model: qwen\n"
	require.NoError(t, os.WriteFile(filepath.Join(userTeamsDir, "meu-time.yaml"), []byte(yaml), 0644))

	loader := NewLoader()
	ids := make(map[string]bool)
	for _, team := range loader.List() {
		ids[team.ID] = true
	}
	assert.True(t, ids["meu-time"], "time do usuário deve aparecer em List()")
}

func TestLoaderLoadUserDefinedTeam(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	userTeamsDir := filepath.Join(tmpHome, ".config", "escribia", "teams")
	require.NoError(t, os.MkdirAll(userTeamsDir, 0700))

	yaml := "id: meu-time\nname: \"Meu Time\"\nicon: \"🚀\"\ndefault_provider: studiolm\ndefault_model: qwen\n"
	require.NoError(t, os.WriteFile(filepath.Join(userTeamsDir, "meu-time.yaml"), []byte(yaml), 0644))

	loader := NewLoader()
	team, err := loader.Load("meu-time")
	require.NoError(t, err)
	assert.Equal(t, "Meu Time", team.Name)
	assert.Equal(t, "🚀", team.Icon)
	assert.Equal(t, "studiolm", team.DefaultProvider)
}

func TestLoaderUserDefinedDoesNotOverwriteEmbedded(t *testing.T) {
	// Arquivo de usuário com ID já existente no embedded não substitui: é tratado como override
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	userTeamsDir := filepath.Join(tmpHome, ".config", "escribia", "teams")
	require.NoError(t, os.MkdirAll(userTeamsDir, 0700))

	yaml := "id: artigo\nname: \"Nome Sobrescrito\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(userTeamsDir, "artigo.yaml"), []byte(yaml), 0644))

	loader := NewLoader()
	// List deve mostrar artigo apenas uma vez
	count := 0
	for _, team := range loader.List() {
		if team.ID == "artigo" {
			count++
		}
	}
	assert.Equal(t, 1, count, "artigo deve aparecer exatamente uma vez")
}

// --- Overrides de usuário e projeto ---

func TestLoaderLoadWithUserOverride(t *testing.T) {
	// Aponta HOME para tmpDir: configDir() usa nosso path controlado
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	override := "id: artigo\ndescription: \"User override description\"\n"
	userTeamsDir := filepath.Join(tmpHome, ".config", "escribia", "teams")
	require.NoError(t, os.MkdirAll(userTeamsDir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(userTeamsDir, "artigo.yaml"), []byte(override), 0644))

	loader := NewLoader()
	team, err := loader.Load("artigo")
	require.NoError(t, err)
	assert.Equal(t, "User override description", team.Description)
}

func TestLoaderLoadWithProjectOverride(t *testing.T) {
	// Muda CWD para tmpDir: projectDir ".escribia/teams" passa a estar ali
	originalDir, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	defer os.Chdir(originalDir)

	override := "id: artigo\nname: \"Projeto Customizado\"\ndescription: \"Project override\"\nicon: \"🔥\"\ndefault_provider: \"studiolm\"\n"
	overridePath := filepath.Join(tmpDir, ".escribia", "teams", "artigo.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(overridePath), 0700))
	require.NoError(t, os.WriteFile(overridePath, []byte(override), 0644))

	loader := NewLoader()
	team, err := loader.Load("artigo")
	require.NoError(t, err)
	assert.Equal(t, "Projeto Customizado", team.Name)
	assert.Equal(t, "Project override", team.Description)
	assert.Equal(t, "🔥", team.Icon)
	assert.Equal(t, "studiolm", team.DefaultProvider)
}

// --- loadYAML: erro de unmarshal ---

func TestLoadYAMLInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "invalid.yaml")
	require.NoError(t, os.WriteFile(path, []byte("{ invalid yaml :::"), 0644))

	_, err := loadYAML[TeamDefinition](path)
	require.Error(t, err)
}

// --- mergeTeams: campos de topo e de agente não cobertos ---

func TestMergeTeamsTopLevelFields(t *testing.T) {
	base := TeamDefinition{
		ID:              "test",
		Name:            "Base Name",
		Description:     "Base Desc",
		Icon:            "⚙️",
		DefaultProvider: "openrouter",
	}
	override := TeamDefinition{
		Description:     "Override Desc",
		Icon:            "🔥",
		DefaultProvider: "studiolm",
	}

	result := mergeTeams(base, override)
	assert.Equal(t, "Override Desc", result.Description)
	assert.Equal(t, "🔥", result.Icon)
	assert.Equal(t, "studiolm", result.DefaultProvider)
	assert.Equal(t, "Base Name", result.Name) // não sobrescrito
}

// --- T4d: mergeAgent.Tools branch ---

func TestMergeAgentTools(t *testing.T) {
	base := AgentDefinition{Name: "Writer", Tools: []string{"FileRead"}}
	override := AgentDefinition{Tools: []string{"FileRead", "FileWrite", "FileEdit"}}

	result := mergeAgent(base, override)
	assert.Equal(t, []string{"FileRead", "FileWrite", "FileEdit"}, result.Tools)
}

func TestMergeAgentToolsEmptyOverride(t *testing.T) {
	base := AgentDefinition{Name: "Writer", Tools: []string{"FileRead"}}
	override := AgentDefinition{} // Tools vazio → não substitui

	result := mergeAgent(base, override)
	assert.Equal(t, []string{"FileRead"}, result.Tools)
}

// --- T4e: loadEmbedded com fs.FS injetável ---

func TestLoadEmbeddedReadDirError(t *testing.T) {
	// FS sem diretório "defaults" → ReadDir falha → embedded vazio
	emptyFS := fstest.MapFS{}
	l := newLoaderFromFS(emptyFS)
	assert.Empty(t, l.embedded)
}

func TestLoadEmbeddedInvalidYAML(t *testing.T) {
	// Arquivo com YAML inválido → Unmarshal falha → entrada ignorada
	badFS := fstest.MapFS{
		"defaults/bad.yaml": &fstest.MapFile{
			Data: []byte("{ invalid yaml :::"),
		},
	}
	l := newLoaderFromFS(badFS)
	assert.Empty(t, l.embedded)
}

func TestLoadEmbeddedValidYAML(t *testing.T) {
	validYAML := []byte("id: custom\nname: Custom Team\nicon: \"🧪\"\ndefault_provider: studiolm\ndefault_model: qwen\n")
	customFS := fstest.MapFS{
		"defaults/custom.yaml": &fstest.MapFile{Data: validYAML},
	}
	l := newLoaderFromFS(customFS)
	assert.Len(t, l.embedded, 1)
	assert.Equal(t, "custom", l.embedded["custom"].ID)
}

func TestMergeTeamsAgentRoleProviderMaxTurnsSystemPrompt(t *testing.T) {
	base := TeamDefinition{
		Agents: map[string]AgentDefinition{
			"writer": {
				Name:         "Writer",
				Role:         "base role",
				Provider:     "openrouter",
				MaxTurns:     5,
				SystemPrompt: "Base prompt.",
			},
		},
	}
	override := TeamDefinition{
		Agents: map[string]AgentDefinition{
			"writer": {
				Role:         "override role",
				Provider:     "studiolm",
				MaxTurns:     20,
				SystemPrompt: "Override prompt.",
			},
		},
	}

	result := mergeTeams(base, override)
	agent := result.Agents["writer"]
	assert.Equal(t, "override role", agent.Role)
	assert.Equal(t, "studiolm", agent.Provider)
	assert.Equal(t, 20, agent.MaxTurns)
	assert.Equal(t, "Override prompt.", agent.SystemPrompt)
}
