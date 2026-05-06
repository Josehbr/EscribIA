package team

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteTemplateCreatesAllFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, WriteTemplate(dir))

	for _, name := range TemplateFileNames() {
		_, err := os.Stat(filepath.Join(dir, name))
		assert.NoError(t, err, "arquivo esperado não encontrado: %s", name)
	}
}

func TestWriteTemplateCreatesDir(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "novo", "subdir")
	require.NoError(t, WriteTemplate(dir))
	_, err := os.Stat(dir)
	assert.NoError(t, err)
}

func TestWriteTemplateContentHasFrontmatter(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, WriteTemplate(dir))

	for _, name := range TemplateFileNames() {
		content, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		fm, _ := parseFrontmatter(content)
		assert.NotNil(t, fm, "%s deve ter frontmatter YAML", name)
	}
}

func TestWriteTemplateTeamFileHasID(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, WriteTemplate(dir))

	def, err := LoadFromDir(dir)
	require.NoError(t, err)
	assert.NotEmpty(t, def.ID)
	assert.NotEmpty(t, def.Name)
}

func TestWriteTemplateAgentsHaveSystemPrompt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, WriteTemplate(dir))

	def, err := LoadFromDir(dir)
	require.NoError(t, err)
	for id, agent := range def.Agents {
		assert.NotEmpty(t, agent.SystemPrompt, "agente '%s' sem system prompt", id)
	}
}

func TestWriteTemplateIsValidTeam(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, WriteTemplate(dir))

	def, err := LoadFromDir(dir)
	require.NoError(t, err)
	errs := ValidateTeamDir(def)
	assert.Empty(t, errs, "template deve passar na validação: %v", errs)
}

func TestWriteTemplateOverwrites(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, WriteTemplate(dir))
	require.NoError(t, WriteTemplate(dir)) // segunda chamada não deve falhar
}

func TestTemplateFileNamesReturnsSorted(t *testing.T) {
	t.Parallel()
	names := TemplateFileNames()
	require.NotEmpty(t, names)
	for i := 1; i < len(names); i++ {
		assert.LessOrEqual(t, names[i-1], names[i], "nomes devem estar em ordem alfabética")
	}
}
