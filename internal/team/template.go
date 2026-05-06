package team

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// templateFiles maps filename → content for a new team directory template.
var templateFiles = map[string]string{
	"_team.md": "---\n" +
		"id: meu-time\n" +
		"name: \"Meu Time\"\n" +
		"description: \"Descreva o propósito deste time\"\n" +
		"icon: \"✏️\"\n" +
		"default_provider: openrouter\n" +
		"default_model: claude-sonnet-4-5\n" +
		"phases:\n" +
		"  - id: contextualizando\n" +
		"    name: \"Contextualizando\"\n" +
		"    agent: coordinator\n" +
		"  - id: escrita\n" +
		"    name: \"Escrita\"\n" +
		"    agent: writer\n" +
		"  - id: revisao\n" +
		"    name: \"Revisão\"\n" +
		"    agent: reviewer\n" +
		"---\n",

	"coordinator.md": "---\n" +
		"name: \"Coordenador\"\n" +
		"role: \"Entende o objetivo e coordena o time\"\n" +
		"model: inherit\n" +
		"max_turns: 15\n" +
		"tools: [\"AskUser\"]\n" +
		"---\n\n" +
		"Você é o coordenador do time. Sua função é entender o objetivo do usuário,\n" +
		"fazer perguntas de contexto quando necessário, e guiar o fluxo de trabalho.\n\n" +
		"Antes de avançar para a escrita, confirme que entendeu o objetivo com clareza.\n",

	"writer.md": "---\n" +
		"name: \"Escritor\"\n" +
		"role: \"Escreve o conteúdo principal\"\n" +
		"model: inherit\n" +
		"max_turns: 20\n" +
		"tools: [\"FileWrite\", \"FileRead\", \"FileEdit\"]\n" +
		"---\n\n" +
		"Você é o escritor do time. Escreva conteúdo de alta qualidade com base no\n" +
		"contexto fornecido pelo coordenador.\n\n" +
		"Seja claro, objetivo e adaptado ao público-alvo informado.\n",

	"reviewer.md": "---\n" +
		"name: \"Revisor\"\n" +
		"role: \"Revisa e melhora o conteúdo produzido\"\n" +
		"model: inherit\n" +
		"max_turns: 10\n" +
		"tools: [\"FileRead\", \"FileEdit\"]\n" +
		"---\n\n" +
		"Você é o revisor do time. Revise o conteúdo produzido verificando coerência,\n" +
		"gramática, tom e estrutura.\n\n" +
		"Forneça feedback construtivo e aplique as correções necessárias.\n",
}

// TemplateFileNames returns the names of files created by WriteTemplate, sorted alphabetically.
func TemplateFileNames() []string {
	names := make([]string, 0, len(templateFiles))
	for name := range templateFiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// WriteTemplate creates a team directory with starter .md files at destDir.
// The directory is created if it does not exist.
func WriteTemplate(destDir string) error {
	if err := os.MkdirAll(destDir, 0700); err != nil {
		return fmt.Errorf("criar diretório %q: %w", destDir, err)
	}
	for name, content := range templateFiles {
		if err := os.WriteFile(filepath.Join(destDir, name), []byte(content), 0600); err != nil {
			return fmt.Errorf("escrever %s: %w", name, err)
		}
	}
	return nil
}
