package provider

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeDotEnv(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	return path
}

// --- parseDotEnvLine ---

func TestParseDotEnvLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		line      string
		wantKey   string
		wantValue string
		wantOk    bool
	}{
		{"KEY=value", "KEY", "value", true},
		{"KEY=", "KEY", "", true},
		{"KEY=\"valor com espaços\"", "KEY", "valor com espaços", true},
		{"KEY='valor simples'", "KEY", "valor simples", true},
		{"export KEY=valor", "KEY", "valor", true},
		{"export KEY=\"com export\"", "KEY", "com export", true},
		{"  KEY = valor  ", "KEY", "valor", true},
		{"KEY=valor # comentário", "KEY", "valor", true},
		{"# comentário", "", "", false},
		{"", "", "", false},
		{"   ", "", "", false},
		{"SEMIGUAL", "", "", false},
		{"=semchave", "", "", false},
		{"CHAVE INVALIDA=valor", "", "", false},
		{"CHAVE-INVALIDA=valor", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			t.Parallel()
			key, value, ok := parseDotEnvLine(tt.line)
			assert.Equal(t, tt.wantOk, ok)
			if tt.wantOk {
				assert.Equal(t, tt.wantKey, key)
				assert.Equal(t, tt.wantValue, value)
			}
		})
	}
}

// --- LoadDotEnv ---

func TestLoadDotEnvSetsVar(t *testing.T) {
	// não paralelo: modifica variáveis de ambiente
	t.Setenv("TEST_DOTENV_KEY_LOAD", "")
	path := writeDotEnv(t, "TEST_DOTENV_KEY_LOAD=hello\n")

	require.NoError(t, LoadDotEnv(path))
	assert.Equal(t, "hello", os.Getenv("TEST_DOTENV_KEY_LOAD"))
}

func TestLoadDotEnvDoesNotOverwrite(t *testing.T) {
	// não paralelo: modifica variáveis de ambiente
	t.Setenv("TEST_DOTENV_NO_OVERWRITE", "original")
	path := writeDotEnv(t, "TEST_DOTENV_NO_OVERWRITE=novo\n")

	require.NoError(t, LoadDotEnv(path))
	assert.Equal(t, "original", os.Getenv("TEST_DOTENV_NO_OVERWRITE"))
}

func TestLoadDotEnvSkipsComments(t *testing.T) {
	// não paralelo: modifica variáveis de ambiente
	t.Setenv("TEST_DOTENV_COMMENT", "")
	path := writeDotEnv(t, "# apenas comentário\n")

	require.NoError(t, LoadDotEnv(path))
	assert.Equal(t, "", os.Getenv("TEST_DOTENV_COMMENT"))
}

func TestLoadDotEnvMissingFileSkipped(t *testing.T) {
	t.Parallel()
	err := LoadDotEnv("/caminho/que/nao/existe/.env")
	assert.NoError(t, err)
}

func TestLoadDotEnvFirstFileFound(t *testing.T) {
	// não paralelo: modifica variáveis de ambiente
	t.Setenv("TEST_DOTENV_FIRST", "")
	first := writeDotEnv(t, "TEST_DOTENV_FIRST=primeiro\n")
	second := writeDotEnv(t, "TEST_DOTENV_FIRST=segundo\n")

	require.NoError(t, LoadDotEnv(first, second))
	assert.Equal(t, "primeiro", os.Getenv("TEST_DOTENV_FIRST"))
}

func TestLoadDotEnvMultipleVars(t *testing.T) {
	// não paralelo: modifica variáveis de ambiente
	t.Setenv("TEST_DOTENV_A", "")
	t.Setenv("TEST_DOTENV_B", "")
	path := writeDotEnv(t, "TEST_DOTENV_A=aaa\nTEST_DOTENV_B=bbb\n")

	require.NoError(t, LoadDotEnv(path))
	assert.Equal(t, "aaa", os.Getenv("TEST_DOTENV_A"))
	assert.Equal(t, "bbb", os.Getenv("TEST_DOTENV_B"))
}

func TestLoadDotEnvQuotedValues(t *testing.T) {
	// não paralelo: modifica variáveis de ambiente
	t.Setenv("TEST_DOTENV_QUOTED", "")
	path := writeDotEnv(t, `TEST_DOTENV_QUOTED="sk-or-abc123"`)

	require.NoError(t, LoadDotEnv(path))
	assert.Equal(t, "sk-or-abc123", os.Getenv("TEST_DOTENV_QUOTED"))
}

func TestLoadDotEnvExportPrefix(t *testing.T) {
	// não paralelo: modifica variáveis de ambiente
	t.Setenv("TEST_DOTENV_EXPORT", "")
	path := writeDotEnv(t, "export TEST_DOTENV_EXPORT=exportado\n")

	require.NoError(t, LoadDotEnv(path))
	assert.Equal(t, "exportado", os.Getenv("TEST_DOTENV_EXPORT"))
}
