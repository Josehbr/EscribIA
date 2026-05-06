package app

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Josehbr/EscribIA/internal/team"
)

const registrationHelp = `
╔══════════════════════════════════════════════════════════════╗
║                   CADASTRAR NOVO TIME                        ║
╠══════════════════════════════════════════════════════════════╣
║                                                              ║
║  Um time é uma pasta com arquivos .md. Cada .md define um    ║
║  agente (nome, papel, system prompt). O arquivo _team.md     ║
║  define o time em si (nome, fases, provider padrão).         ║
║                                                              ║
║  Estrutura esperada:                                         ║
║    meu-time/                                                 ║
║    ├── _team.md          ← metadados (id, nome, fases)       ║
║    ├── coordinator.md    ← agente coordenador                ║
║    ├── writer.md         ← agente escritor                   ║
║    └── reviewer.md       ← agente revisor                    ║
║                                                              ║
║  Após o cadastro o time fica disponível permanentemente      ║
║  em ~/.config/escribia/teams/.                               ║
║                                                              ║
║  Opções:                                                     ║
║    1. Importar de uma pasta existente                        ║
║    2. Criar pasta com template (edite depois e reimporte)    ║
║    q. Cancelar                                               ║
║                                                              ║
╚══════════════════════════════════════════════════════════════╝`

// RegisterTeamFlow guides the user through registering a new team.
// Returns true if a new team was successfully registered (caller should reload the loader).
func RegisterTeamFlow(scanner *bufio.Scanner, out io.Writer) bool {
	fmt.Fprintln(out, registrationHelp)
	fmt.Fprint(out, "> ")
	if !scanner.Scan() {
		return false
	}
	switch strings.TrimSpace(scanner.Text()) {
	case "1":
		return importTeamFlow(scanner, out)
	case "2":
		createTemplateFlow(scanner, out)
		return false
	default:
		fmt.Fprintln(out, "Opção inválida. Cadastro cancelado.")
		return false
	}
}

func importTeamFlow(scanner *bufio.Scanner, out io.Writer) bool {
	fmt.Fprint(out, "\nCaminho da pasta do time: ")
	if !scanner.Scan() {
		return false
	}
	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		return false
	}
	input = expandHome(input)

	fmt.Fprintln(out, "\nValidando...")
	destPath, err := team.RegisterFromDir(input, "")
	if err != nil {
		fmt.Fprintf(out, "\n%v\n\n", err)
		return false
	}
	fmt.Fprintf(out, "✅ Time cadastrado com sucesso em %s\n\n", destPath)
	return true
}

func createTemplateFlow(scanner *bufio.Scanner, out io.Writer) {
	fmt.Fprint(out, "\nOnde criar a pasta do template? [~/meus-times/meu-time]: ")
	if !scanner.Scan() {
		return
	}
	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		home, _ := os.UserHomeDir()
		input = filepath.Join(home, "meus-times", "meu-time")
	} else {
		input = expandHome(input)
	}

	if err := team.WriteTemplate(input); err != nil {
		fmt.Fprintf(out, "Erro ao criar template: %v\n", err)
		return
	}
	fmt.Fprintf(out, `
Template criado em %s
  📄 _team.md        ← metadados do time (id, nome, fases)
  📄 coordinator.md  ← agente coordenador
  📄 writer.md       ← agente escritor
  📄 reviewer.md     ← agente revisor

Edite os arquivos e depois use a opção 1 para cadastrar o time.

`, input)
}

// expandHome expands a leading ~/ to the user's home directory.
func expandHome(path string) string {
	if !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[2:])
}
