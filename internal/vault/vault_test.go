package vault

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewVault(t *testing.T) {
	tmpDir := t.TempDir()
	v, err := NewVault(tmpDir)

	require.NoError(t, err)
	assert.NotNil(t, v)
	assert.Equal(t, tmpDir, v.BasePath())

	// Deve criar diretorio se nao existir
	nonExistent := filepath.Join(tmpDir, "sub", "vault")
	v2, err := NewVault(nonExistent)
	require.NoError(t, err)
	assert.DirExists(t, nonExistent)
	assert.Equal(t, nonExistent, v2.BasePath())
}

func TestVaultResolve(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	tests := []struct {
		name    string
		input   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "simple file",
			input:   "artigo.md",
			wantErr: false,
		},
		{
			name:    "nested file",
			input:   "notas/pesquisa.md",
			wantErr: false,
		},
		{
			name:    "with leading slash",
			input:   "/artigo.md",
			wantErr: false,
		},
		{
			name:    "with leading dot slash",
			input:   "./artigo.md",
			wantErr: false,
		},
		{
			name:    "path traversal",
			input:   "../fora.md",
			wantErr: true,
			errMsg:  "path traversal",
		},
		{
			name:    "path traversal nested",
			input:   "foo/../../fora.md",
			wantErr: true,
			errMsg:  "path traversal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := v.Resolve(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, result)
				assert.True(t, filepath.IsAbs(result))
			}
		})
	}
}

func TestVaultWriteAndReadFile(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// Write
	content := []byte("# Hello EscribIA\n\nThis is a test.")
	err := v.WriteFile("test.md", content)
	require.NoError(t, err)

	// Read
	data, err := v.ReadFile("test.md")
	require.NoError(t, err)
	assert.Equal(t, content, data)

	// Read non-existent
	_, err = v.ReadFile("nao_existe.md")
	assert.Error(t, err)
}

func TestVaultWriteFileCreatesDirs(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	err := v.WriteFile(".escribia/notas/pesquisa.md", []byte("dados"))
	require.NoError(t, err)

	assert.DirExists(t, filepath.Join(tmpDir, ".escribia", "notas"))

	data, err := v.ReadFile(".escribia/notas/pesquisa.md")
	require.NoError(t, err)
	assert.Equal(t, []byte("dados"), data)
}

func TestVaultListFiles(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// Cria arquivos
	v.WriteFile("artigo.md", []byte("# Artigo"))
	v.WriteFile(".escribia/notas.md", []byte("notas"))
	v.WriteFile(".git/config", []byte("git")) // deve ignorar
	v.WriteFile("readme.txt", []byte("txt"))  // deve ignorar (nao e .md)

	files, err := v.ListFiles()
	require.NoError(t, err)
	assert.Len(t, files, 2)
	assert.Contains(t, files, "artigo.md")
	assert.Contains(t, files, filepath.Join(".escribia", "notas.md"))
}

func TestVaultFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	v.WriteFile("existe.md", []byte("x"))

	assert.True(t, v.FileExists("existe.md"))
	assert.False(t, v.FileExists("nao_existe.md"))
	assert.False(t, v.FileExists("../fora.md")) // path traversal = false
}

func TestVaultResolveSymlinkOutside(t *testing.T) {
	tmpDir := t.TempDir()
	outsideDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// Cria symlink dentro do vault apontando para fora
	symlinkPath := filepath.Join(tmpDir, "link_externo")
	if err := os.Symlink(outsideDir, symlinkPath); err != nil {
		t.Skip("sistema não suporta symlinks")
	}

	// DEVE falhar: escrever em "link_externo/novo.md" seguiria o symlink para fora do vault
	_, err := v.Resolve("link_externo/arquivo.md")
	require.Error(t, err, "symlink para fora do vault deve ser bloqueado")
	assert.Contains(t, err.Error(), "outside vault")
}

func TestVaultWriteFileViaSymlinkOutside(t *testing.T) {
	tmpDir := t.TempDir()
	outsideDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	symlinkPath := filepath.Join(tmpDir, "link_externo")
	if err := os.Symlink(outsideDir, symlinkPath); err != nil {
		t.Skip("sistema não suporta symlinks")
	}

	// WriteFile via symlink que aponta para fora deve falhar
	err := v.WriteFile("link_externo/secreto.md", []byte("dados sigilosos"))
	require.Error(t, err, "WriteFile via symlink externo deve falhar")

	// Confirma que o arquivo NÃO foi criado fora do vault
	_, statErr := os.Stat(filepath.Join(outsideDir, "secreto.md"))
	assert.True(t, os.IsNotExist(statErr), "arquivo não deve ter sido criado fora do vault")
}

func TestVaultResolveSeparatorBoundary(t *testing.T) {
	tmpDir := t.TempDir()
	// Cria um diretório com nome que começa igual ao vault (ex: vault vs vault-backup)
	// HasPrefix sem separador poderia dar falso positivo neste caso
	adjacentPath := tmpDir + "-backup"
	require.NoError(t, os.MkdirAll(adjacentPath, 0700))
	defer os.RemoveAll(adjacentPath)

	v, _ := NewVault(tmpDir)

	// "arquivo.md" dentro do vault — deve funcionar
	resolved, err := v.Resolve("arquivo.md")
	require.NoError(t, err)
	assert.True(t, filepath.IsAbs(resolved))
}

func TestVaultWriteFileInvalidPath(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// Tentar escrever fora do vault
	err := v.WriteFile("../fora.md", []byte("data"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "path traversal")
}

func TestVaultReadFileTraversalError(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// ReadFile com path traversal deve retornar erro (cobre o branch Resolve em ReadFile)
	_, err := v.ReadFile("../senha.md")
	require.Error(t, err)
}

func TestVaultWriteFileTraversalError(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// WriteFile com path traversal cobre o branch de Resolve em WriteFile
	err := v.WriteFile("../../etc/passwd", []byte("x"))
	require.Error(t, err)
}

func TestVaultListFilesSkipsGit(t *testing.T) {
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// Cria estrutura com .git — deve ser ignorado
	require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, ".git"), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, ".git", "HEAD"), []byte("ref"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "artigo.md"), []byte("# Artigo"), 0600))

	files, err := v.ListFiles()
	require.NoError(t, err)
	assert.Len(t, files, 1)
	assert.Contains(t, files, "artigo.md")
}

func TestVaultNewVaultCreatesNestedDir(t *testing.T) {
	// Vault com subdiretórios inexistentes deve criá-los automaticamente
	tmpDir := t.TempDir()
	nestedPath := filepath.Join(tmpDir, "a", "b", "c")

	v, err := NewVault(nestedPath)
	require.NoError(t, err)
	assert.DirExists(t, nestedPath)
	assert.Equal(t, nestedPath, v.BasePath())
}

func TestVaultNewVaultFailsIfParentReadOnly(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root ignora permissões de arquivo")
	}
	tmpDir := t.TempDir()
	// Torna o diretório pai read-only para que MkdirAll falhe
	readOnlyParent := filepath.Join(tmpDir, "readonly")
	require.NoError(t, os.MkdirAll(readOnlyParent, 0500)) // r-x, não pode criar subdir
	defer os.Chmod(readOnlyParent, 0700)

	_, err := NewVault(filepath.Join(readOnlyParent, "vault"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "create vault dir")
}

func TestVaultWriteFileReadOnlyDir(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root ignora permissões de arquivo")
	}
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// Cria arquivo e torna o diretório pai somente-leitura
	require.NoError(t, v.WriteFile("sub/arquivo.md", []byte("conteudo")))
	subDir := filepath.Join(tmpDir, "sub")
	require.NoError(t, os.Chmod(subDir, 0500)) // r-x
	defer os.Chmod(subDir, 0700)

	// Criar um NOVO arquivo em diretório read-only deve falhar.
	// Nota: sobrescrever um arquivo já existente não requer permissão de escrita
	// no diretório pai — apenas na entrada do arquivo. O teste correto é criar
	// uma nova entrada (novo nome) onde a permissão de escrita do dir é necessária.
	err := v.WriteFile("sub/novo_arquivo.md", []byte("novo"))
	assert.Error(t, err)
}

func TestVaultWriteFileMkdirAllError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root ignora permissões de arquivo")
	}
	tmpDir := t.TempDir()
	v, _ := NewVault(tmpDir)

	// Torna o vault read-only: MkdirAll não consegue criar subdiretório novo
	require.NoError(t, os.Chmod(tmpDir, 0500))
	defer os.Chmod(tmpDir, 0700)

	err := v.WriteFile("newsubdir/arquivo.md", []byte("x"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create parent dirs")
}

func TestVaultListFilesNonExistentBasePath(t *testing.T) {
	// Vault com basePath que some após a criação: Walk retorna erro que não é de
	// permissão → propagado como "walk vault: ..."
	tmpDir := t.TempDir()
	v, err := NewVault(tmpDir)
	require.NoError(t, err)

	// Remove o diretório base depois de criar o vault
	require.NoError(t, os.RemoveAll(tmpDir))

	_, err = v.ListFiles()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "walk vault")
}
