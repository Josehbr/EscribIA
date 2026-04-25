package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/Josehbr/EscribIA/internal/vault"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Helpers ---

func newTestVault(t *testing.T) *vault.Vault {
	t.Helper()
	v, err := vault.NewVault(t.TempDir())
	require.NoError(t, err)
	return v
}

// --- FileReadTool ---

func TestFileReadToolMetadata(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileReadTool(v)
	assert.Equal(t, "FileRead", tool.Name())
	assert.True(t, tool.IsReadOnly())
	assert.True(t, tool.IsConcurrencySafe())
	assert.NotEmpty(t, tool.Description())
}

func TestFileReadToolInputSchema(t *testing.T) {
	v := newTestVault(t)
	schema := NewFileReadTool(v).InputSchema()
	assert.Equal(t, "object", schema["type"])
	props := schema["properties"].(provider.JSONSchema)
	assert.Contains(t, props, "file_path")
	required := schema["required"].([]string)
	assert.Contains(t, required, "file_path")
}

func TestFileReadToolExecuteSuccess(t *testing.T) {
	v := newTestVault(t)
	require.NoError(t, v.WriteFile("artigo.md", []byte("# Conteudo do artigo")))

	tool := NewFileReadTool(v)
	result, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"artigo.md"}`))
	require.NoError(t, err)
	assert.Equal(t, "# Conteudo do artigo", result.Content)
	assert.False(t, result.IsError)
}

func TestFileReadToolExecuteNotFound(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileReadTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"nao_existe.md"}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read file")
}

func TestFileReadToolExecuteInvalidJSON(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileReadTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{invalid}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse args")
}

func TestFileReadToolExecutePathTraversal(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileReadTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"../fora.md"}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path traversal")
}

// --- FileWriteTool ---

func TestFileWriteToolMetadata(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileWriteTool(v)
	assert.Equal(t, "FileWrite", tool.Name())
	assert.False(t, tool.IsReadOnly())
	assert.False(t, tool.IsConcurrencySafe())
	assert.NotEmpty(t, tool.Description())
}

func TestFileWriteToolInputSchema(t *testing.T) {
	v := newTestVault(t)
	schema := NewFileWriteTool(v).InputSchema()
	props := schema["properties"].(provider.JSONSchema)
	assert.Contains(t, props, "file_path")
	assert.Contains(t, props, "content")
	required := schema["required"].([]string)
	assert.Contains(t, required, "file_path")
	assert.Contains(t, required, "content")
}

func TestFileWriteToolExecuteSuccess(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileWriteTool(v)

	result, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"novo.md","content":"# Novo"}`))
	require.NoError(t, err)
	assert.Contains(t, result.Content, "salvo com sucesso")

	data, err := v.ReadFile("novo.md")
	require.NoError(t, err)
	assert.Equal(t, "# Novo", string(data))
}

func TestFileWriteToolExecuteCreatesDirs(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileWriteTool(v)

	_, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"sub/dir/arquivo.md","content":"x"}`))
	require.NoError(t, err)

	data, err := v.ReadFile("sub/dir/arquivo.md")
	require.NoError(t, err)
	assert.Equal(t, "x", string(data))
}

func TestFileWriteToolExecuteOverwrite(t *testing.T) {
	v := newTestVault(t)
	require.NoError(t, v.WriteFile("existe.md", []byte("conteudo original")))

	tool := NewFileWriteTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"existe.md","content":"conteudo novo"}`))
	require.NoError(t, err)

	data, err := v.ReadFile("existe.md")
	require.NoError(t, err)
	assert.Equal(t, "conteudo novo", string(data))
}

func TestFileWriteToolExecuteInvalidJSON(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileWriteTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{invalid}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse args")
}

// --- FileEditTool ---

func TestFileEditToolMetadata(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileEditTool(v)
	assert.Equal(t, "FileEdit", tool.Name())
	assert.False(t, tool.IsReadOnly())
	assert.False(t, tool.IsConcurrencySafe())
	assert.NotEmpty(t, tool.Description())
}

func TestFileEditToolInputSchema(t *testing.T) {
	v := newTestVault(t)
	schema := NewFileEditTool(v).InputSchema()
	required := schema["required"].([]string)
	assert.Contains(t, required, "file_path")
	assert.Contains(t, required, "section_header")
	assert.Contains(t, required, "new_content")
}

func TestFileEditToolExecuteSuccess(t *testing.T) {
	v := newTestVault(t)
	content := "# Titulo\n\n## Introducao\n\nTexto original.\n\n## Conclusao\n\nFim.\n"
	require.NoError(t, v.WriteFile("doc.md", []byte(content)))

	tool := NewFileEditTool(v)
	input, _ := json.Marshal(map[string]string{
		"file_path":      "doc.md",
		"section_header": "## Introducao",
		"new_content":    "\nTexto novo.\n",
	})
	result, err := tool.Execute(context.Background(), json.RawMessage(input))
	require.NoError(t, err)
	assert.Contains(t, result.Content, "editada com sucesso")

	data, err := v.ReadFile("doc.md")
	require.NoError(t, err)
	edited := string(data)
	assert.Contains(t, edited, "## Introducao")
	assert.Contains(t, edited, "Texto novo.")
	assert.NotContains(t, edited, "Texto original.")
	assert.Contains(t, edited, "## Conclusao")
}

func TestFileEditToolExecutePreservesHeader(t *testing.T) {
	v := newTestVault(t)
	content := "## Secao\n\nAntigo.\n"
	require.NoError(t, v.WriteFile("doc.md", []byte(content)))

	tool := NewFileEditTool(v)
	input, _ := json.Marshal(map[string]string{
		"file_path":      "doc.md",
		"section_header": "## Secao",
		"new_content":    "\nNovo conteudo.\n",
	})
	tool.Execute(context.Background(), json.RawMessage(input))

	data, err := v.ReadFile("doc.md")
	require.NoError(t, err)
	assert.Contains(t, string(data), "## Secao")
}

func TestFileEditToolExecuteHeaderNotFound(t *testing.T) {
	v := newTestVault(t)
	require.NoError(t, v.WriteFile("doc.md", []byte("## Existe\n\nConteudo.\n")))

	tool := NewFileEditTool(v)
	input, _ := json.Marshal(map[string]string{
		"file_path":      "doc.md",
		"section_header": "## NaoExiste",
		"new_content":    "algo",
	})
	_, err := tool.Execute(context.Background(), json.RawMessage(input))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nao encontrado")
}

func TestFileEditToolExecuteNestedHeaders(t *testing.T) {
	v := newTestVault(t)
	// Editar H2 não deve afetar H3 abaixo (H3 é filho, deve ser removido junto com a seção)
	content := "## H2 Principal\n\n### H3 Filho\n\nConteudo filho.\n\n## H2 Outro\n\nOutro.\n"
	require.NoError(t, v.WriteFile("doc.md", []byte(content)))

	tool := NewFileEditTool(v)
	input, _ := json.Marshal(map[string]string{
		"file_path":      "doc.md",
		"section_header": "## H2 Principal",
		"new_content":    "\nConteudo novo sem filho.\n",
	})
	_, err := tool.Execute(context.Background(), json.RawMessage(input))
	require.NoError(t, err)

	data, err := v.ReadFile("doc.md")
	require.NoError(t, err)
	edited := string(data)
	// H2 Outro deve ser preservado (mesmo nível = limita seção)
	assert.Contains(t, edited, "## H2 Outro")
}

func TestFileEditToolExecuteLastSection(t *testing.T) {
	v := newTestVault(t)
	content := "## Primeira\n\nConteudo 1.\n\n## Ultima\n\nConteudo final.\n"
	require.NoError(t, v.WriteFile("doc.md", []byte(content)))

	tool := NewFileEditTool(v)
	input, _ := json.Marshal(map[string]string{
		"file_path":      "doc.md",
		"section_header": "## Ultima",
		"new_content":    "\nNovo final.\n",
	})
	_, err := tool.Execute(context.Background(), json.RawMessage(input))
	require.NoError(t, err)

	data, err := v.ReadFile("doc.md")
	require.NoError(t, err)
	assert.Contains(t, string(data), "Novo final.")
	assert.Contains(t, string(data), "## Primeira")
}

func TestFileEditToolExecuteInvalidJSON(t *testing.T) {
	v := newTestVault(t)
	tool := NewFileEditTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{invalid}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse args")
}

// --- ListFilesTool ---

func TestListFilesToolMetadata(t *testing.T) {
	v := newTestVault(t)
	tool := NewListFilesTool(v)
	assert.Equal(t, "ListFiles", tool.Name())
	assert.True(t, tool.IsReadOnly())
	assert.True(t, tool.IsConcurrencySafe())
	assert.NotEmpty(t, tool.Description())
}

func TestListFilesToolInputSchema(t *testing.T) {
	v := newTestVault(t)
	schema := NewListFilesTool(v).InputSchema()
	assert.Equal(t, "object", schema["type"])
}

func TestListFilesToolExecuteEmpty(t *testing.T) {
	v := newTestVault(t)
	tool := NewListFilesTool(v)

	result, err := tool.Execute(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.Contains(t, result.Content, "Nenhum")
}

func TestListFilesToolExecuteMultipleFiles(t *testing.T) {
	v := newTestVault(t)
	require.NoError(t, v.WriteFile("a.md", []byte("a")))
	require.NoError(t, v.WriteFile("b.md", []byte("b")))
	require.NoError(t, v.WriteFile("c.md", []byte("c")))

	tool := NewListFilesTool(v)
	result, err := tool.Execute(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.Contains(t, result.Content, "3 arquivo(s)")
	assert.Contains(t, result.Content, "a.md")
	assert.Contains(t, result.Content, "b.md")
	assert.Contains(t, result.Content, "c.md")
}

func TestListFilesToolExecuteOnlyMarkdown(t *testing.T) {
	v := newTestVault(t)
	require.NoError(t, v.WriteFile("arquivo.md", []byte("md")))
	require.NoError(t, v.WriteFile("readme.txt", []byte("txt")))
	require.NoError(t, v.WriteFile("script.go", []byte("go")))

	tool := NewListFilesTool(v)
	result, err := tool.Execute(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.Contains(t, result.Content, "arquivo.md")
	assert.NotContains(t, result.Content, "readme.txt")
	assert.NotContains(t, result.Content, "script.go")
}

func TestListFilesToolExecuteSubdirectory(t *testing.T) {
	v := newTestVault(t)
	require.NoError(t, v.WriteFile("notas/pesquisa.md", []byte("pesquisa")))
	require.NoError(t, v.WriteFile("rascunho.md", []byte("rascunho")))

	tool := NewListFilesTool(v)
	result, err := tool.Execute(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)

	assert.True(t,
		strings.Contains(result.Content, filepath.Join("notas", "pesquisa.md")) ||
			strings.Contains(result.Content, "notas/pesquisa.md"),
		"deve listar arquivo em subdiretório")
}

// --- Erros de I/O ---

func TestFileWriteToolExecuteWriteError(t *testing.T) {
	// Caminho traversal dispara erro de Resolve dentro de WriteFile
	v := newTestVault(t)
	tool := NewFileWriteTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"../fora.md","content":"x"}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "write file")
}

func TestFileReadToolExecuteResolveError(t *testing.T) {
	// Garante que o branch de erro do Resolve dentro de ReadFile é coberto
	v := newTestVault(t)
	tool := NewFileReadTool(v)
	// path traversal mais profundo — Resolve falha antes do os.ReadFile
	_, err := tool.Execute(context.Background(), json.RawMessage(`{"file_path":"../../etc/passwd"}`))
	require.Error(t, err)
}

func TestFileEditToolExecuteReadError(t *testing.T) {
	// Arquivo não existe → ReadFile falha
	v := newTestVault(t)
	tool := NewFileEditTool(v)
	input, _ := json.Marshal(map[string]string{
		"file_path":      "inexistente.md",
		"section_header": "## Secao",
		"new_content":    "novo",
	})
	_, err := tool.Execute(context.Background(), json.RawMessage(input))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read file")
}

func TestListFilesToolExecuteGitDirSkipped(t *testing.T) {
	v := newTestVault(t)
	// Cria arquivo dentro de .git — não deve aparecer na lista
	require.NoError(t, v.WriteFile(".git/HEAD", []byte("ref: refs/heads/main")))
	require.NoError(t, v.WriteFile("artigo.md", []byte("# Artigo")))

	tool := NewListFilesTool(v)
	result, err := tool.Execute(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.Contains(t, result.Content, "artigo.md")
	assert.NotContains(t, result.Content, ".git")
}

func TestFileEditToolExecuteWriteError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root ignora permissões de arquivo")
	}
	v := newTestVault(t)
	content := "## Secao\n\nAntigo.\n"
	require.NoError(t, v.WriteFile("doc.md", []byte(content)))

	// Torna o arquivo read-only: ReadFile funciona, WriteFile falha
	docPath := filepath.Join(v.BasePath(), "doc.md")
	require.NoError(t, os.Chmod(docPath, 0400))
	defer os.Chmod(docPath, 0600)

	tool := NewFileEditTool(v)
	input, _ := json.Marshal(map[string]string{
		"file_path":      "doc.md",
		"section_header": "## Secao",
		"new_content":    "\nNovo.\n",
	})
	_, err := tool.Execute(context.Background(), json.RawMessage(input))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "write file")
}

func TestListFilesToolExecuteVaultError(t *testing.T) {
	// Remove o diretório base do vault após a criação: ListFiles retorna erro
	v := newTestVault(t)
	require.NoError(t, os.RemoveAll(v.BasePath()))

	tool := NewListFilesTool(v)
	_, err := tool.Execute(context.Background(), json.RawMessage(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "list files")
}

// --- T4a: countHashes retorna len(line) quando todos os chars são '#' ---

func TestFindSectionBoundsAllHashes(t *testing.T) {
	// Linha composta só de '#' — countHashes retorna len(line), não um índice parcial
	lines := []string{"#####", "", "content", "## Next"}
	start, end, err := findSectionBounds(lines, "#####")
	require.NoError(t, err)
	assert.Equal(t, 0, start)
	assert.Equal(t, 3, end) // "## Next" encerra a seção (nível 2 ≤ nível 5)
}
