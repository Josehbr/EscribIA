# EscribIA — Arquitetura do Sistema

> Copiloto de escrita no terminal com times de agentes de IA.
> Reimplementacao idiomatica em Go, inspirada nos patterns do OpenClaude.

---

## 1. Visao Geral

### 1.1 O que e o EscribIA

Um sistema **terminal-first** onde times de agentes de IA colaboram com o usuario para construir textos estruturados (relatorios, roteiros, artigos, textos academicos). O usuario trabalha em duas telas: **terminal** (comandos e conversas com agentes) e **Obsidian** (edicao do texto em Markdown).

### 1.2 Principios Fundamentais

1. **Provider-agnostic**: Shim unificado para OpenRouter (cloud) e Studio LM (local), ambos via API OpenAI-compatible.
2. **Team-driven execution**: Cada tipo de texto tem um time de agentes com papeis definidos (pesquisador, escritor, revisor, etc.).
3. **Streaming via channels**: Toda comunicacao com a IA usa goroutines + channels para renderizacao em tempo real na TUI.
4. **Filesystem como ponte**: Agentes leem/escrevem `.md` direto no vault do Obsidian. Sem plugins, sem API — filesystem puro.
5. **Sessoes retomáveis**: Projetos de escrita podem levar dias. A sessao persiste em JSONL e pode ser retomada a qualquer momento.
6. **Compactacao progressiva**: Conversas longas sao resumidas em camadas para nunca estourar o contexto.

### 1.3 Diagrama de Alto Nivel

```
┌─────────────────────────────────────────────────────────────────┐
│                     Usuario / Terminal (TUI)                     │
│                     bubbletea + lipgloss                         │
└──────────────────────────┬──────────────────────────────────────┘
                           │
                           v
┌─────────────────────────────────────────────────────────────────┐
│  SessionManager                                                  │
│  - Selecao de time                                               │
│  - Gerencia sessoes (criar, retomar, listar)                     │
│  - Persiste conversa em JSONL                                    │
└──────────────────────────┬──────────────────────────────────────┘
                           │
                           v
┌─────────────────────────────────────────────────────────────────┐
│  TeamOrchestrator                                                │
│  - Carrega definicao do time (YAML)                              │
│  - Roteia mensagens para o agente correto                        │
│  - Gerencia ciclo: perguntas → template → escrita → revisao     │
└──────────┬──────────────────────────────┬───────────────────────┘
           │                              │
           v                              v
┌────────────────────────┐    ┌──────────────────────────────────┐
│  AgentRunner            │    │  ToolOrchestrator                │
│  - Executa query loop   │    │  - FileRead (le .md do vault)    │
│  - Streaming via chan   │    │  - FileWrite (escreve .md)       │
│  - Contexto isolado     │    │  - FileEdit (edita secoes)       │
│  - Compactacao auto     │    │  - WebSearch (pesquisa)          │
└──────────┬──────────────┘    └──────────────┬───────────────────┘
           │                                  │
           v                                  v
┌────────────────────────┐    ┌──────────────────────────────────┐
│  ProviderShim           │    │  Obsidian Vault (filesystem)     │
│  - OpenRouter           │    │  - projeto/                      │
│  - Studio LM (local)    │    │    ├── template.md               │
│  - API OpenAI-compat    │    │    ├── rascunho.md               │
└────────────────────────┘    │    ├── revisao.md                 │
                              │    └── notas/                     │
                              └──────────────────────────────────┘
```

---

## 2. Mapeamento de Patterns: OpenClaude (TS) → EscribIA (Go)

### 2.1 Equivalencias Idiomaticas

| Pattern OpenClaude (TypeScript) | Equivalente EscribIA (Go) |
|---|---|
| `AsyncGenerator<Message>` | `chan Message` (channel unidirecional) |
| `for await (const msg of stream)` | `for msg := range ch` |
| `AsyncLocalStorage` (contexto implicito) | `context.Context` (contexto explicito) |
| `Promise.race()` para tool execution | `select {}` com multiplos channels |
| `EventEmitter` | Channels ou callback functions |
| Zod schemas | Struct tags + validacao manual ou `go-playground/validator` |
| `Map<string, Promise<ToolResult>>` | `sync.Map` ou map protegido com `sync.Mutex` |
| `memoize()` | `sync.Once` ou cache com `sync.Map` |
| JSONL com `parentUuid` | Mesmo formato, usando `encoding/json` |
| Branded types (`SessionId`) | Tipos nomeados: `type SessionID string` |

### 2.2 Concorrencia

```go
// Query Loop — equivalente ao AsyncGenerator do OpenClaude
func (r *AgentRunner) QueryLoop(ctx context.Context, params QueryParams) <-chan Message {
    out := make(chan Message)
    go func() {
        defer close(out)
        for {
            select {
            case <-ctx.Done():
                return
            default:
                // 1. Verificar compactacao
                if shouldAutoCompact(params.Messages) {
                    params.Messages = compactConversation(ctx, params.Messages)
                }

                // 2. Chamar modelo (streaming)
                stream := r.provider.CreateStream(ctx, params)

                // 3. Consumir stream
                var assistantMsg AssistantMessage
                for chunk := range stream {
                    out <- chunk // renderiza na TUI em tempo real
                    if chunk.Type == MessageTypeAssistant {
                        assistantMsg = chunk.AsAssistant()
                    }
                }

                // 4. Extrair tool_use
                toolUses := assistantMsg.ToolUses()
                if len(toolUses) == 0 {
                    return // terminal
                }

                // 5. Executar ferramentas
                results := r.tools.Execute(ctx, toolUses)
                params.Messages = append(params.Messages, assistantMsg.ToMessage(), results...)
            }
        }
    }()
    return out
}
```

### 2.3 Isolamento de Contexto por Agente

```go
// Contexto de agente via context.Context (idiomatico em Go)
type agentContextKey struct{}

type AgentContext struct {
    AgentID    string
    TeamID     string
    VaultPath  string
    ReadState  *FileReadState
    AbortChan  chan struct{}
}

func WithAgentContext(ctx context.Context, ac *AgentContext) context.Context {
    return context.WithValue(ctx, agentContextKey{}, ac)
}

func GetAgentContext(ctx context.Context) *AgentContext {
    val, _ := ctx.Value(agentContextKey{}).(*AgentContext)
    return val
}
```

---

## 3. Camadas do Sistema

### 3.1 Camada 1 — TUI (Terminal User Interface)

**Biblioteca**: [bubbletea](https://github.com/charmbracelet/bubbletea) + [lipgloss](https://github.com/charmbracelet/lipgloss) + [bubbles](https://github.com/charmbracelet/bubbles)

**Telas principais:**

| Tela | Descricao |
|---|---|
| `TeamSelector` | Lista de times disponiveis, selecao interativa |
| `SessionManager` | Listar sessoes anteriores / criar nova |
| `ChatView` | Conversa principal com o time de agentes |
| `StatusBar` | Provider ativo, tokens usados, agente atual, arquivo sendo editado |
| `CommandPalette` | Slash commands (`/sync`, `/review`, `/switch`, `/export`) |

**Modelo bubbletea:**

```go
type Model struct {
    state       AppState           // selecting_team | managing_session | chatting
    teams       []TeamDefinition
    session     *Session
    messages    []Message
    input       textinput.Model
    viewport    viewport.Model
    statusBar   StatusBarModel
    provider    Provider
    teamOrch    *TeamOrchestrator
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch msg.String() {
        case "ctrl+c":
            return m, tea.Quit
        case "enter":
            return m.handleInput()
        }
    case StreamChunkMsg:
        return m.appendChunk(msg)
    case ToolResultMsg:
        return m.handleToolResult(msg)
    }
    return m, nil
}
```

### 3.2 Camada 2 — Orquestracao de Times

**Responsabilidades:**
- Carregar definicao do time a partir do YAML
- Fase de contextualizacao: gerar perguntas iniciais para o usuario
- Fase de template: gerar estrutura inicial do documento
- Rotear mensagens do usuario para o agente adequado
- Gerenciar transicoes entre agentes (escritor → revisor, etc.)

```go
type TeamOrchestrator struct {
    team       TeamDefinition
    agents     map[string]*AgentRunner
    phase      TeamPhase // contextualizing | templating | writing | reviewing
    vaultPath  string
    session    *Session
}

type TeamPhase int

const (
    PhaseContextualizing TeamPhase = iota // Perguntas iniciais
    PhaseTemplating                        // Gerando template
    PhaseWriting                           // Escrita colaborativa
    PhaseReviewing                         // Revisao e refinamento
)

func (o *TeamOrchestrator) HandleUserMessage(ctx context.Context, msg string) <-chan Message {
    switch o.phase {
    case PhaseContextualizing:
        return o.routeToAgent(ctx, "coordinator", msg)
    case PhaseTemplating:
        return o.routeToAgent(ctx, "architect", msg)
    case PhaseWriting:
        return o.routeToAgent(ctx, "writer", msg)
    case PhaseReviewing:
        return o.routeToAgent(ctx, "reviewer", msg)
    default:
        return o.routeToAgent(ctx, "coordinator", msg)
    }
}
```

### 3.3 Camada 3 — AgentRunner

Cada agente e uma goroutine independente com seu proprio `context.Context` e channel de mensagens.

```go
type AgentRunner struct {
    definition AgentDefinition
    provider   Provider
    tools      *ToolOrchestrator
    messages   []Message
    mu         sync.RWMutex
}

func (r *AgentRunner) Run(ctx context.Context, input string) <-chan Message {
    agentCtx := WithAgentContext(ctx, &AgentContext{
        AgentID: r.definition.ID,
    })
    return r.QueryLoop(agentCtx, QueryParams{
        SystemPrompt: r.definition.SystemPrompt,
        Messages:     r.buildMessages(input),
        Tools:        r.definition.Tools,
    })
}
```

### 3.4 Camada 4 — Provider Shim

Ambos os providers (OpenRouter e Studio LM) falam a mesma API OpenAI-compatible. O shim e simples:

```go
type Provider interface {
    CreateStream(ctx context.Context, params StreamParams) <-chan StreamEvent
    CreateMessage(ctx context.Context, params MessageParams) (*AssistantMessage, error)
    Name() string
    Model() string
}

type OpenAICompatProvider struct {
    baseURL    string
    apiKey     string
    model      string
    httpClient *http.Client
}

// Ambos usam a mesma implementacao:
// openrouter := NewOpenAICompatProvider("https://openrouter.ai/api/v1", apiKey, model)
// studiolm   := NewOpenAICompatProvider("http://localhost:1234/v1", "", model)
```

### 3.5 Camada 5 — Ferramentas

```go
type Tool interface {
    Name() string
    Description() string
    InputSchema() map[string]interface{}  // JSON Schema
    Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error)
    IsConcurrencySafe() bool
    IsReadOnly() bool
}
```

**Ferramentas do EscribIA:**

| Ferramenta | Descricao | Concorrente? |
|---|---|---|
| `FileRead` | Le arquivo .md do vault | Sim |
| `FileWrite` | Cria novo arquivo .md no vault | Nao |
| `FileEdit` | Edita secao especifica de um .md | Nao |
| `ListFiles` | Lista arquivos do vault/projeto | Sim |
| `WebSearch` | Pesquisa na web (via provider ou API) | Sim |
| `AskUser` | Solicita input adicional do usuario | Nao |
| `DelegateAgent` | Passa tarefa para outro agente do time | Nao |

### 3.6 Camada 6 — Persistencia

```go
type SessionStorage struct {
    basePath string // ~/.config/escribia/sessions/
}

// Formato: um JSON por linha, com UUID e ParentUUID
type PersistedMessage struct {
    UUID       string          `json:"uuid"`
    ParentUUID string          `json:"parent_uuid"`
    Timestamp  time.Time       `json:"timestamp"`
    Role       string          `json:"role"`
    AgentID    string          `json:"agent_id,omitempty"`
    Content    json.RawMessage `json:"content"`
    TeamID     string          `json:"team_id"`
    Phase      string          `json:"phase"`
}

// Append-only: sempre escreve no final
func (s *SessionStorage) Append(sessionID string, msg PersistedMessage) error {
    path := filepath.Join(s.basePath, sessionID+".jsonl")
    f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    defer f.Close()
    return json.NewEncoder(f).Encode(msg)
}
```

---

## 4. Decisoes Arquiteturais

### 4.1 Por que Go?

- **Binario unico**: Distribuicao simples, sem runtime (Node.js, Python, etc.).
- **Concorrencia nativa**: Goroutines e channels mapeiam naturalmente para streaming e execucao paralela de tools.
- **Ecossistema TUI maduro**: Charm (bubbletea/lipgloss) e o melhor framework de TUI existente.
- **Performance**: Startup instantaneo, consumo minimo de memoria.
- **Cross-compilation**: Build para Linux, macOS, Windows sem toolchain extra.

### 4.2 Por que nao port direto do OpenClaude?

O OpenClaude e complexo (provider-agnostic para dezenas de provedores, IDE integrations, MCP, etc.). O EscribIA tem escopo menor e diferente:

| OpenClaude | EscribIA |
|---|---|
| Coding assistant generico | Copiloto de escrita estruturada |
| Dezenas de providers | 2 providers (OpenRouter + Studio LM) |
| MCP + IDE + Git integrations | Obsidian via filesystem |
| 1 agente principal + subagentes | Times pre-definidos de 4+ agentes |
| Terminal readline | TUI rica (bubbletea) |

Reutilizamos os **patterns**, nao o **codigo**.

### 4.3 Por que YAML para config de times?

- Suporta textos longos nativamente (system prompts multi-linha)
- Legivel e editavel por humanos
- Comentarios nativos
- Padrao em tools CLI (Docker Compose, GitHub Actions, etc.)

### 4.4 Por que JSONL para persistencia?

- Append-only: escrita O(1), sem locks
- Human-readable para debug
- Cadeia ligada (`parent_uuid`) permite fork/rewind/resume
- Mesmo pattern comprovado do OpenClaude

### 4.5 Por que filesystem para Obsidian?

- Zero dependencias (sem plugin, sem API, sem servidor)
- Obsidian detecta mudancas no filesystem automaticamente e atualiza a UI
- Bidirecional: agentes escrevem, usuario edita, agentes leem via `/sync`
- Funciona com qualquer editor Markdown (nao so Obsidian)

---

## 5. Streaming e Comunicacao

### 5.1 Pipeline de Dados

```
Provider API (SSE)
    │
    v
StreamConsumer (goroutine)
    │ decodifica SSE → StreamEvent
    v
AgentRunner (channel)
    │ acumula AssistantMessage
    │ detecta tool_use blocks
    v
ToolOrchestrator (goroutines paralelas para tools read-only)
    │ executa tools
    │ retorna tool_results
    v
AgentRunner (proximo turno)
    │ reincorpora resultados
    v
TUI (channel)
    │ renderiza em tempo real
    v
Usuario
```

### 5.2 SSE Consumer

```go
func ConsumeSSEStream(ctx context.Context, body io.ReadCloser) <-chan StreamEvent {
    out := make(chan StreamEvent)
    go func() {
        defer close(out)
        defer body.Close()
        scanner := bufio.NewScanner(body)
        for scanner.Scan() {
            select {
            case <-ctx.Done():
                return
            default:
                line := scanner.Text()
                if !strings.HasPrefix(line, "data: ") {
                    continue
                }
                data := strings.TrimPrefix(line, "data: ")
                if data == "[DONE]" {
                    return
                }
                var event StreamEvent
                if err := json.Unmarshal([]byte(data), &event); err != nil {
                    continue
                }
                out <- event
            }
        }
    }()
    return out
}
```

### 5.3 Idle Watchdog

```go
func WithIdleTimeout(ctx context.Context, ch <-chan StreamEvent, timeout time.Duration) <-chan StreamEvent {
    out := make(chan StreamEvent)
    go func() {
        defer close(out)
        timer := time.NewTimer(timeout)
        defer timer.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-timer.C:
                // Stream travou — timeout
                return
            case event, ok := <-ch:
                if !ok {
                    return
                }
                timer.Reset(timeout)
                out <- event
            }
        }
    }()
    return out
}
```

---

## 6. Compactacao e Memoria

### 6.1 Estrategia em Camadas (Mesma do OpenClaude, adaptada)

| Camada | Gatilho | Acao |
|---|---|---|
| **Microcompact** | >60 min sem mensagem do assistant | Limpa tool results antigos |
| **Session Memory** | 10k tokens + 3 tool calls | Atualiza .md de memoria no vault |
| **Auto-Compact** | ~80% do limite do modelo | Sumariza conversa, mantem recentes |
| **Reactive Compact** | API retorna 413 | Compactacao emergencial |

### 6.2 Session Memory no Obsidian

A memoria de sessao e salva como um `.md` dentro do vault do Obsidian, visivel e editavel pelo usuario:

```
vault/
└── .escribia/
    ├── session-memory.md     ← memoria ativa da sessao
    ├── project-context.md    ← contexto acumulado do projeto
    └── decisions.md          ← decisoes tomadas durante a escrita
```

Isso permite que o usuario veja e edite a "memoria" dos agentes diretamente no Obsidian.

---

## 7. Seguranca e Limites

- **Escrita restrita ao vault**: Agentes so podem ler/escrever dentro do diretorio do vault configurado.
- **Validacao de paths**: Prevencao de path traversal (`../`) em todas as operacoes de filesystem.
- **Rate limiting**: Respeitar limites do OpenRouter; Studio LM local nao tem limite.
- **Abort gracioso**: `context.WithCancel()` propagado por toda a cadeia de goroutines.
- **Limite de turnos por agente**: Configuravel via YAML, default 20 turnos.
