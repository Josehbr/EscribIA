package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStripAgentComments(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"sem comentários", "texto normal", "texto normal"},
		{"comentário editor", "antes\n<!-- EDITOR: nota -->\ndepois", "antes\n\ndepois"},
		{"comentário reviewer", "<!-- REVIEWER: revisar isto -->", ""},
		{"comentário coordinator", "<!-- COORDINATOR: ok -->", ""},
		{"comentário agent", "<!-- AGENT: info -->", ""},
		{"comentário writer", "<!-- WRITER: draft -->", ""},
		{"multiline", "<!-- EDITOR:\nmultiline\ncomment -->\ntexto", "\ntexto"},
		{"múltiplos", "<!-- EDITOR: a -->x<!-- REVIEWER: b -->", "x"},
		{"preserva conteúdo", "# Título\n<!-- EDITOR: corte -->\n## Seção", "# Título\n\n## Seção"},
		{"com sinal de maior", "<!-- EDITOR: 2 > 1 é verdade -->texto", "texto"},
		{"multiline com maior", "<!-- COORDINATOR:\nse x > 0\nremover -->\nok", "\nok"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, stripAgentComments(tt.input))
		})
	}
}

func TestExportVaultCreatesExportDir(t *testing.T) {
	t.Parallel()
	vaultDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "artigo.md"), []byte("# Artigo\nConteúdo."), 0600))

	var out strings.Builder
	err := exportVault(vaultDir, &out)
	require.NoError(t, err)

	_, err = os.Stat(filepath.Join(vaultDir, "export"))
	assert.NoError(t, err)
}

func TestExportVaultStripsComments(t *testing.T) {
	t.Parallel()
	vaultDir := t.TempDir()
	content := "# Artigo\n<!-- EDITOR: remover -->\nConteúdo final."
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "doc.md"), []byte(content), 0600))

	var out strings.Builder
	require.NoError(t, exportVault(vaultDir, &out))

	exported, err := os.ReadFile(filepath.Join(vaultDir, "export", "doc.md"))
	require.NoError(t, err)
	assert.NotContains(t, string(exported), "EDITOR")
	assert.Contains(t, string(exported), "Conteúdo final.")
}

func TestExportVaultSkipsExportDir(t *testing.T) {
	t.Parallel()
	vaultDir := t.TempDir()
	exportSubDir := filepath.Join(vaultDir, "export")
	require.NoError(t, os.MkdirAll(exportSubDir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(exportSubDir, "old.md"), []byte("old"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "novo.md"), []byte("novo"), 0600))

	var out strings.Builder
	require.NoError(t, exportVault(vaultDir, &out))
	assert.Contains(t, out.String(), "novo.md")
	assert.NotContains(t, out.String(), "old.md")
}

func TestExportVaultNoMdFiles(t *testing.T) {
	t.Parallel()
	vaultDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(vaultDir, "readme.txt"), []byte("txt"), 0600))

	var out strings.Builder
	require.NoError(t, exportVault(vaultDir, &out))
	assert.Contains(t, out.String(), "Nenhum arquivo")
}

func TestExportFileStripsAndWrites(t *testing.T) {
	t.Parallel()
	src := filepath.Join(t.TempDir(), "src.md")
	dst := filepath.Join(t.TempDir(), "dst.md")
	require.NoError(t, os.WriteFile(src, []byte("# T\n<!-- AGENT: x -->\nok"), 0600))

	require.NoError(t, exportFile(src, dst))
	data, err := os.ReadFile(dst)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "AGENT")
	assert.Contains(t, string(data), "ok")
}
