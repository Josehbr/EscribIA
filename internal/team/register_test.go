package team

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeValidTeamDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, WriteTemplate(dir))
	return dir
}

func TestRegisterFromDirValid(t *testing.T) {
	t.Parallel()
	src := makeValidTeamDir(t)
	userDir := t.TempDir()

	destPath, err := RegisterFromDir(src, userDir)
	require.NoError(t, err)
	assert.FileExists(t, destPath)
	assert.Contains(t, destPath, ".yaml")
}

func TestRegisterFromDirCreatesYAMLWithCorrectID(t *testing.T) {
	t.Parallel()
	src := makeValidTeamDir(t)
	userDir := t.TempDir()

	destPath, err := RegisterFromDir(src, userDir)
	require.NoError(t, err)

	loaded, err := loadYAML[TeamDefinition](destPath)
	require.NoError(t, err)
	assert.Equal(t, "meu-time", loaded.ID) // template default id
	assert.NotEmpty(t, loaded.Name)
}

func TestRegisterFromDirCreatesUserDir(t *testing.T) {
	t.Parallel()
	src := makeValidTeamDir(t)
	userDir := filepath.Join(t.TempDir(), "subdir", "teams")

	_, err := RegisterFromDir(src, userDir)
	require.NoError(t, err)
	_, statErr := os.Stat(userDir)
	assert.NoError(t, statErr)
}

func TestRegisterFromDirNotFound(t *testing.T) {
	t.Parallel()
	_, err := RegisterFromDir("/caminho/que/nao/existe", t.TempDir())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "_team.md")
}

func TestRegisterFromDirValidationFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	// _team.md sem name e sem provider → validação falha
	require.NoError(t, os.WriteFile(filepath.Join(dir, "_team.md"),
		[]byte("---\nid: incompleto\n---\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "writer.md"),
		[]byte("---\nname: W\n---\n\nPrompt.\n"), 0600))

	_, err := RegisterFromDir(dir, t.TempDir())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validação falhou")
}

func TestRegisterFromDirOverwritesExisting(t *testing.T) {
	t.Parallel()
	src := makeValidTeamDir(t)
	userDir := t.TempDir()

	// Primeiro registro
	destPath, err := RegisterFromDir(src, userDir)
	require.NoError(t, err)

	// Segundo registro com mesmo ID — deve sobrescrever sem erro
	destPath2, err := RegisterFromDir(src, userDir)
	require.NoError(t, err)
	assert.Equal(t, destPath, destPath2)
}

func TestRegisterFromDirDefaultUserDir(t *testing.T) {
	// não paralelo: t.Setenv modifica HOME globalmente
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	src := makeValidTeamDir(t)
	destPath, err := RegisterFromDir(src, "")
	require.NoError(t, err)
	assert.Contains(t, destPath, tmpHome)
	assert.Contains(t, destPath, "escribia")
}

func TestRegisterFromDirAgentsPreserved(t *testing.T) {
	t.Parallel()
	src := makeValidTeamDir(t)
	userDir := t.TempDir()

	destPath, err := RegisterFromDir(src, userDir)
	require.NoError(t, err)

	loaded, err := loadYAML[TeamDefinition](destPath)
	require.NoError(t, err)
	assert.NotEmpty(t, loaded.Agents)
	for id, agent := range loaded.Agents {
		assert.NotEmpty(t, agent.SystemPrompt, "agente '%s' sem system_prompt no YAML registrado", id)
	}
}
