package team

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- parseFrontmatter ---

func TestParseFrontmatterValid(t *testing.T) {
	t.Parallel()
	content := []byte("---\nid: test\nname: Test\n---\n\nCorpo do arquivo.")
	fm, body := parseFrontmatter(content)
	require.NotNil(t, fm)
	assert.Equal(t, "id: test\nname: Test", string(fm))
	assert.Equal(t, "Corpo do arquivo.", body)
}

func TestParseFrontmatterNoFrontmatter(t *testing.T) {
	t.Parallel()
	content := []byte("Sem frontmatter aqui.")
	fm, body := parseFrontmatter(content)
	assert.Nil(t, fm)
	assert.Equal(t, "Sem frontmatter aqui.", body)
}

func TestParseFrontmatterEmptyBody(t *testing.T) {
	t.Parallel()
	content := []byte("---\nid: test\n---\n")
	fm, body := parseFrontmatter(content)
	require.NotNil(t, fm)
	assert.Equal(t, "id: test", string(fm))
	assert.Equal(t, "", body)
}

func TestParseFrontmatterNoClosingDelimiter(t *testing.T) {
	t.Parallel()
	content := []byte("---\nid: test\n")
	fm, body := parseFrontmatter(content)
	assert.Nil(t, fm)
	assert.NotEmpty(t, body)
}

// --- LoadFromDir ---

func makeTeamDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "_team.md"),
		[]byte("---\nid: teste\nname: Time Teste\ndefault_provider: openrouter\nphases:\n  - id: escrita\n    agent: writer\n---\n"),
		0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "writer.md"),
		[]byte("---\nname: Escritor\nmax_turns: 10\n---\n\nVocê escreve o conteúdo.\n"),
		0600))
	return dir
}

func TestLoadFromDirValid(t *testing.T) {
	t.Parallel()
	dir := makeTeamDir(t)

	def, err := LoadFromDir(dir)
	require.NoError(t, err)
	assert.Equal(t, "teste", def.ID)
	assert.Equal(t, "Time Teste", def.Name)
	assert.Equal(t, "openrouter", def.DefaultProvider)
	assert.Len(t, def.Phases, 1)
	assert.Equal(t, "writer", def.Phases[0].Agent)
	require.Contains(t, def.Agents, "writer")
	assert.Equal(t, "Escritor", def.Agents["writer"].Name)
	assert.Equal(t, "Você escreve o conteúdo.", def.Agents["writer"].SystemPrompt)
	assert.Equal(t, 10, def.Agents["writer"].MaxTurns)
}

func TestLoadFromDirMissingTeamFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, err := LoadFromDir(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "_team.md")
}

func TestLoadFromDirNoFrontmatter(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "_team.md"), []byte("sem frontmatter"), 0600))
	_, err := LoadFromDir(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "frontmatter")
}

func TestLoadFromDirInvalidYAML(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "_team.md"), []byte("---\n{ invalid :::\n---\n"), 0600))
	_, err := LoadFromDir(dir)
	require.Error(t, err)
}

func TestLoadFromDirMissingID(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "_team.md"), []byte("---\nname: Sem ID\n---\n"), 0600))
	_, err := LoadFromDir(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "id")
}

func TestLoadFromDirAgentBodyBecomesSystemPrompt(t *testing.T) {
	t.Parallel()
	dir := makeTeamDir(t)
	def, err := LoadFromDir(dir)
	require.NoError(t, err)
	assert.Equal(t, "Você escreve o conteúdo.", def.Agents["writer"].SystemPrompt)
}

func TestLoadFromDirAgentTools(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "_team.md"),
		[]byte("---\nid: t\nname: T\ndefault_provider: openrouter\nphases:\n  - id: p\n    agent: writer\n---\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "writer.md"),
		[]byte("---\nname: W\ntools: [\"FileRead\", \"FileWrite\"]\n---\n\nPrompt.\n"), 0600))

	def, err := LoadFromDir(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"FileRead", "FileWrite"}, def.Agents["writer"].Tools)
}

func TestLoadFromDirSkipsNonMD(t *testing.T) {
	t.Parallel()
	dir := makeTeamDir(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("ignore me"), 0600))
	def, err := LoadFromDir(dir)
	require.NoError(t, err)
	assert.NotContains(t, def.Agents, "readme")
}

// --- ValidateTeamDir ---

func validDef() *TeamDefinition {
	return &TeamDefinition{
		ID:              "t",
		Name:            "Time",
		DefaultProvider: "openrouter",
		Phases:          []PhaseDefinition{{ID: "p", Agent: "writer"}},
		Agents:          map[string]AgentDefinition{"writer": {Name: "W", SystemPrompt: "Prompt."}},
	}
}

func TestValidateTeamDirValid(t *testing.T) {
	t.Parallel()
	assert.Empty(t, ValidateTeamDir(validDef()))
}

func TestValidateTeamDirMissingName(t *testing.T) {
	t.Parallel()
	def := validDef()
	def.Name = ""
	errs := ValidateTeamDir(def)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0], "name")
}

func TestValidateTeamDirMissingProvider(t *testing.T) {
	t.Parallel()
	def := validDef()
	def.DefaultProvider = ""
	errs := ValidateTeamDir(def)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0], "default_provider")
}

func TestValidateTeamDirNoPhases(t *testing.T) {
	t.Parallel()
	def := validDef()
	def.Phases = nil
	errs := ValidateTeamDir(def)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0], "fase")
}

func TestValidateTeamDirNoAgents(t *testing.T) {
	t.Parallel()
	def := validDef()
	def.Agents = map[string]AgentDefinition{}
	errs := ValidateTeamDir(def)
	// no agents AND phase references missing agent → 2 errors
	assert.GreaterOrEqual(t, len(errs), 1)
	found := false
	for _, e := range errs {
		if e == "nenhum arquivo de agente .md encontrado no diretório" {
			found = true
		}
	}
	assert.True(t, found)
}

func TestValidateTeamDirMissingAgentFile(t *testing.T) {
	t.Parallel()
	def := validDef()
	def.Phases = append(def.Phases, PhaseDefinition{ID: "rev", Agent: "reviewer"})
	errs := ValidateTeamDir(def)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0], "reviewer")
}

func TestValidateTeamDirEmptySystemPrompt(t *testing.T) {
	t.Parallel()
	def := validDef()
	def.Agents["writer"] = AgentDefinition{Name: "W", SystemPrompt: ""}
	errs := ValidateTeamDir(def)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0], "system prompt")
}

func TestValidateTeamDirMultipleErrors(t *testing.T) {
	t.Parallel()
	def := &TeamDefinition{
		ID:     "t",
		Agents: map[string]AgentDefinition{},
	}
	errs := ValidateTeamDir(def)
	assert.GreaterOrEqual(t, len(errs), 3) // name, provider, phases, agents
}
