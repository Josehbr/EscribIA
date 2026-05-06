package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var agentCommentRe = regexp.MustCompile(`(?s)<!--\s*(EDITOR|REVIEWER|COORDINATOR|AGENT|WRITER|RESEARCHER).*?-->`)

// exportVault strips agent comments from all .md files in vaultPath and writes
// cleaned copies to <vaultPath>/export/.
func exportVault(vaultPath string, out io.Writer) error {
	exportDir := filepath.Join(vaultPath, "export")
	if err := os.MkdirAll(exportDir, 0700); err != nil {
		return fmt.Errorf("criar diretório export: %w", err)
	}

	var exported int
	err := filepath.Walk(vaultPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(vaultPath, path)
		if info.IsDir() {
			if info.Name() == "export" || info.Name() == ".escribia" || info.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".md") {
			return nil
		}
		dest := filepath.Join(exportDir, rel)
		if err := exportFile(path, dest); err != nil {
			fmt.Fprintf(out, "  ⚠️  %s: %v\n", rel, err)
			return nil
		}
		fmt.Fprintf(out, "  ✅ %s\n", rel)
		exported++
		return nil
	})
	if err != nil {
		return fmt.Errorf("percorrer vault: %w", err)
	}
	if exported == 0 {
		fmt.Fprintln(out, "Nenhum arquivo .md encontrado no vault.")
		return nil
	}
	fmt.Fprintf(out, "\n%d arquivo(s) exportado(s) para %s\n", exported, exportDir)
	return nil
}

// stripAgentComments removes <!-- EDITOR: ... --> style comment blocks from content.
func stripAgentComments(content string) string {
	return agentCommentRe.ReplaceAllString(content, "")
}

func exportFile(srcPath, destPath string) error {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	clean := stripAgentComments(string(data))
	if err := os.MkdirAll(filepath.Dir(destPath), 0700); err != nil {
		return err
	}
	return os.WriteFile(destPath, []byte(clean), 0600)
}
