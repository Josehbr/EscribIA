package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Vault represents the working directory for a writing project (Obsidian vault).
type Vault struct {
	basePath string
}

// NewVault creates a Vault rooted at basePath, creating the directory if absent.
// The path is resolved to an absolute form and the directory is created with 0700 permissions.
// Example: v, err := NewVault("/home/user/EscribIA-Vault/artigo")
func NewVault(basePath string) (*Vault, error) {
	abs, err := filepath.Abs(basePath)
	if err != nil {
		return nil, fmt.Errorf("resolve vault path: %w", err)
	}

	// 0700 = apenas o dono lê/escreve/executa
	if err := os.MkdirAll(abs, 0700); err != nil {
		return nil, fmt.Errorf("create vault dir: %w", err)
	}

	return &Vault{basePath: abs}, nil
}

// BasePath returns the absolute path of the vault root.
// Example: fmt.Println(v.BasePath()) // → "/home/user/EscribIA-Vault/artigo"
func (v *Vault) BasePath() string {
	return v.basePath
}

// Resolve validates and resolves relPath against the vault root.
// Blocks path traversal (../) and symlinks that point outside the vault.
// Example: path, err := v.Resolve("notes/draft.md")
func (v *Vault) Resolve(relPath string) (string, error) {
	relPath = filepath.Clean(relPath)
	relPath = strings.TrimPrefix(relPath, "/")
	relPath = strings.TrimPrefix(relPath, "./")

	if strings.Contains(relPath, "..") {
		return "", fmt.Errorf("path traversal detected: %s", relPath)
	}

	fullPath := filepath.Join(v.basePath, relPath)

	// Resolve symlinks no diretório pai para bloquear bypass via link para fora do vault,
	// mesmo quando o arquivo final ainda não existe (evita bypass em writes).
	parentDir := filepath.Dir(fullPath)
	realParent, err := filepath.EvalSymlinks(parentDir)
	if err != nil {
		realParent = parentDir
	}
	realPath := filepath.Join(realParent, filepath.Base(fullPath))

	realVault, err := filepath.EvalSymlinks(v.basePath)
	if err != nil {
		realVault = v.basePath
	}

	// Separador no prefixo evita falso-positivo: /vault vs /vault-backup
	vaultPrefix := realVault + string(filepath.Separator)
	if realPath != realVault && !strings.HasPrefix(realPath, vaultPrefix) {
		return "", fmt.Errorf("path outside vault: %s", relPath)
	}

	return fullPath, nil
}

// ReadFile reads relPath from the vault and returns its contents.
// Example: content, err := v.ReadFile("artigo.md")
func (v *Vault) ReadFile(relPath string) ([]byte, error) {
	path, err := v.Resolve(relPath)
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", relPath, err)
	}

	return content, nil
}

// WriteFile writes content to relPath in the vault, creating parent directories as needed.
// Permissions: directories 0700, file 0600.
// Example: err := v.WriteFile("notes/draft.md", []byte("# Draft"))
func (v *Vault) WriteFile(relPath string, content []byte) error {
	path, err := v.Resolve(relPath)
	if err != nil {
		return err
	}

	// 0700 = apenas o dono
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create parent dirs for %q: %w", relPath, err)
	}

	// 0600 = apenas o dono lê e escreve
	if err := os.WriteFile(path, content, 0600); err != nil {
		return fmt.Errorf("write file %s: %w", relPath, err)
	}

	return nil
}

// ListFiles returns all .md file paths relative to the vault root, found recursively.
// Skips .git directories and files with permission errors.
// Example: files, err := v.ListFiles() // → ["artigo.md", "notas/pesquisa.md"]
func (v *Vault) ListFiles() ([]string, error) {
	var files []string

	err := filepath.Walk(v.basePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsPermission(err) {
				return nil // pula arquivo/dir sem permissão de leitura e continua o walk
			}
			return err
		}
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".md") {
			rel, _ := filepath.Rel(v.basePath, path)
			files = append(files, rel)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walk vault: %w", err)
	}

	return files, nil
}

// FileExists reports whether relPath exists inside the vault.
// Returns false for paths that would escape the vault.
// Example: if v.FileExists("draft.md") { ... }
func (v *Vault) FileExists(relPath string) bool {
	path, err := v.Resolve(relPath)
	if err != nil {
		return false
	}

	_, err = os.Stat(path)
	return err == nil
}
