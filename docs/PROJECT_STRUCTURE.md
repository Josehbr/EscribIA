# EscribIA — Estrutura do Projeto

> Estrutura de diretorios Go, dependencias e organizacao de pacotes.

---

## 1. Estrutura de Diretorios

```
escribia/
├── cmd/
│   └── escribia/
│       └── main.go                    # Entry point
├── internal/
│   ├── app/
│   │   ├── app.go                     # Inicializacao da aplicacao
│   │   └── config.go                  # Carregamento de config YAML
│   ├── tui/
│   │   ├── tui.go                     # Modelo principal bubbletea
│   │   ├── views/
│   │   │   ├── team_selector.go       # Tela de selecao de time
│   │   │   ├── session_manager.go     # Tela de sessoes
│   │   │   ├── chat.go               # Tela principal de chat
│   │   │   └── command_palette.go     # Slash commands
│   │   ├── components/
│   │   │   ├── status_bar.go          # Barra de status
│   │   │   ├── message_list.go        # Lista de mensagens renderizada
│   │   │   └── input_box.go           # Caixa de input do usuario
│   │   └── styles/
│   │       └── theme.go               # Cores e estilos lipgloss
│   ├── engine/
│   │   ├── query.go                   # Query loop principal (channel-based)
│   │   ├── stream.go                  # Consumidor de SSE stream
│   │   └── compact.go                 # Compactacao de conversa
│   ├── team/
│   │   ├── orchestrator.go            # TeamOrchestrator (gerencia fases e agentes)
│   │   ├── definition.go              # Tipos de definicao de time
│   │   ├── loader.go                  # Carrega YAML de times (defaults + override)
│   │   ├── phase.go                   # Maquina de estados de fases
│   │   └── router.go                  # Roteamento de mensagem → agente
│   ├── agent/
│   │   ├── runner.go                  # AgentRunner (executa um agente)
│   │   ├── definition.go             # Tipos de definicao de agente
│   │   ├── context.go                 # Contexto isolado por agente (context.Context)
│   │   └── delegate.go               # Delegacao entre agentes
│   ├── provider/
│   │   ├── provider.go                # Interface Provider
│   │   ├── openai_compat.go           # Implementacao OpenAI-compatible (shim)
│   │   ├── factory.go                 # Provider factory e resolucao
│   │   ├── stream_consumer.go         # Consumo de SSE e acumulacao de tool calls
│   │   └── types.go                   # StreamEvent, ChatMessage, Usage, etc.
│   ├── tools/
│   │   ├── tool.go                    # Interface Tool + registry
│   │   ├── orchestrator.go            # Execucao concorrente/serial de tools
│   │   ├── file_read.go              # FileRead: le .md do vault
│   │   ├── file_write.go             # FileWrite: cria .md no vault
│   │   ├── file_edit.go              # FileEdit: edita secoes de .md
│   │   ├── list_files.go             # ListFiles: lista arquivos do vault
│   │   ├── web_search.go             # WebSearch: pesquisa na web
│   │   ├── ask_user.go               # AskUser: solicita input do usuario
│   │   └── delegate_agent.go         # DelegateAgent: delega para outro agente
│   ├── vault/
│   │   ├── vault.go                   # Operacoes no vault do Obsidian
│   │   ├── sync.go                    # /sync: detecta mudancas no vault
│   │   ├── diff.go                    # Calcula diff entre versoes
│   │   ├── template.go               # Geracao de templates
│   │   └── export.go                  # Exportacao de versao final
│   ├── session/
│   │   ├── storage.go                 # Persistencia JSONL
│   │   ├── resume.go                  # Retomada de sessao
│   │   ├── memory.go                  # Session memory (markdown)
│   │   └── types.go                   # Tipos de mensagem persistida
│   ├── prompt/
│   │   ├── system.go                  # Montagem de system prompt
│   │   ├── templates.go               # Templates de prompt por fase
│   │   └── variables.go               # Substituicao de variaveis ({vault_path}, etc.)
│   └── commands/
│       ├── registry.go                # Registry de slash commands
│       ├── sync.go                    # /sync
│       ├── review.go                  # /review
│       ├── team.go                    # /team, /switch, /phase
│       ├── session.go                 # /save, /sessions, /resume
│       ├── provider.go               # /provider, /model
│       ├── context.go                 # /context, /memory, /compact, /tokens
│       └── export.go                  # /export
├── configs/
│   ├── teams/
│   │   ├── relatorio.yaml             # Defaults: Time Relatorio Tecnico
│   │   ├── roteiro.yaml               # Defaults: Time Roteiro
│   │   ├── artigo.yaml                # Defaults: Time Artigo
│   │   └── academico.yaml             # Defaults: Time Texto Academico
│   └── config.example.yaml            # Exemplo de config global
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## 2. Dependencias Go

### 2.1 Dependencias Principais

```go
// go.mod
module github.com/jose/escribia

go 1.22

require (
    // TUI
    github.com/charmbracelet/bubbletea   v1.x  // Framework de TUI
    github.com/charmbracelet/lipgloss    v1.x  // Styling
    github.com/charmbracelet/bubbles     v0.x  // Componentes prontos (input, viewport, list, spinner)

    // Config
    gopkg.in/yaml.v3                     v3.x  // Parser YAML

    // UUID
    github.com/google/uuid               v1.x  // Geracao de UUIDs

    // Hashing (para /sync)
    // Usa crypto/sha256 da stdlib

    // HTTP (stdlib)
    // Usa net/http da stdlib

    // JSON (stdlib)
    // Usa encoding/json da stdlib
)
```

### 2.2 Sem Dependencias Pesadas

O projeto intencionalmente evita:
- ORMs ou bancos de dados (usa JSONL)
- Frameworks web (nao tem API HTTP)
- SDKs de LLM (implementa o shim diretamente sobre net/http)
- Frameworks de teste (usa `testing` da stdlib + `testify` opcional)

---

## 3. Relacao entre Pacotes

```
cmd/escribia/main.go
    └── internal/app         (inicializacao)
        ├── internal/tui     (interface do terminal)
        │   └── internal/tui/views
        │   └── internal/tui/components
        ├── internal/engine  (loop de query, streaming)
        │   └── internal/provider  (chamadas ao LLM)
        ├── internal/team    (orquestracao de times e fases)
        │   └── internal/agent     (execucao de agente individual)
        │       └── internal/tools (execucao de ferramentas)
        │           └── internal/vault (operacoes no filesystem)
        ├── internal/session (persistencia)
        ├── internal/prompt  (system prompts)
        └── internal/commands (slash commands)
```

**Regras de dependencia:**
- `tui` depende de `engine`, `team`, `commands`, `session`
- `engine` depende de `provider` (e nada mais de alto nivel)
- `team` depende de `agent`, `engine`
- `agent` depende de `tools`, `provider`, `prompt`
- `tools` depende de `vault` (e nada mais)
- `session` nao depende de nenhum outro pacote interno (independente)
- `commands` depende de `team`, `vault`, `session`, `provider`

---

## 4. Configuracao em Runtime

### 4.1 Paths Padrao

```go
package app

import (
    "os"
    "path/filepath"
)

func DefaultConfigDir() string {
    home, _ := os.UserHomeDir()
    return filepath.Join(home, ".config", "escribia")
}

// ~/.config/escribia/
// ├── config.yaml          ← Config global
// ├── teams/               ← Override de times do usuario
// │   └── artigo.yaml
// └── sessions/            ← Sessoes persistidas
//     ├── abc123.jsonl
//     └── def456.jsonl
```

### 4.2 Carregamento de Config

```go
func LoadConfig() (*GlobalConfig, error) {
    configDir := DefaultConfigDir()

    // 1. Carrega config global
    globalPath := filepath.Join(configDir, "config.yaml")
    global, err := loadYAML[GlobalConfig](globalPath)
    if err != nil {
        return nil, fmt.Errorf("load global config: %w", err)
    }

    // 2. Carrega times embedded (defaults)
    embeddedTeams := loadEmbeddedTeams() // go:embed configs/teams/*.yaml

    // 3. Carrega overrides do usuario
    userTeamsDir := filepath.Join(configDir, "teams")
    userTeams := loadTeamsFromDir(userTeamsDir)

    // 4. Merge: embedded ← user override
    global.Teams = mergeTeams(embeddedTeams, userTeams)

    return global, nil
}
```

### 4.3 Embedded Defaults

```go
package configs

import "embed"

//go:embed teams/*.yaml
var EmbeddedTeams embed.FS
```

Os YAMLs default dos 4 times sao embarcados no binario via `go:embed`, garantindo que o EscribIA funciona sem instalacao adicional.

---

## 5. Build e Distribuicao

### 5.1 Makefile

```makefile
BINARY_NAME=escribia
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

.PHONY: build run test clean install

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/escribia

run:
	go run ./cmd/escribia

test:
	go test ./...

clean:
	rm -rf bin/

install: build
	cp bin/$(BINARY_NAME) $(GOPATH)/bin/$(BINARY_NAME)

# Cross-compilation
build-all:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/escribia
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd/escribia
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe ./cmd/escribia
```

### 5.2 Primeiro Run

Na primeira execucao, o EscribIA:
1. Cria `~/.config/escribia/` se nao existir
2. Cria `config.yaml` a partir do template embedded
3. Pede ao usuario para configurar `OPENROUTER_API_KEY`
4. Testa conexao com os providers configurados
5. Abre a TUI normalmente
