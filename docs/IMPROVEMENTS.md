# EscribIA — Melhorias Pendentes

> Documento gerado a partir da auditoria de qualidade (nota 8.4/10).
> Organizado por categoria e prioridade. Cada item contém referência de código, descrição
> do problema, critério de aceite e exemplo de solução.

---

## Índice

| # | Categoria | Prioridade | Esforço |
|---|---|---|---|
| [T1](#t1) | Testes — extrair `internal/app` e cobrir lógica de orquestração | 🔴 Alta | Grande |
| [T2](#t2) | Testes — adicionar `t.Parallel()` nos testes independentes | 🟡 Média | Pequeno |
| [T3](#t3) | Testes — converter testes repetitivos para table-driven | 🟡 Média | Médio |
| [T4](#t4) | Testes — cobrir branches faltantes em 5 funções | 🟡 Média | Médio |
| [Q1](#q1) | Qualidade — `setupSession` com 6 retornos viola SRP | 🔴 Alta | Médio |
| [Q2](#q2) | Qualidade — `NewOrchestrator` recriado a cada `runToolCalls` | 🟢 Baixa | Pequeno |
| [Q3](#q3) | Qualidade — `mergeAgent.Tools` sem cobertura de teste | 🟢 Baixa | Pequeno |
| [P1](#p1) | Performance — `WithRetry` ausente no path de stream | 🔴 Alta | Médio |
| [P2](#p2) | Performance — `bufio.Scanner` sem buffer customizado no SSE | 🟡 Média | Pequeno |
| [P3](#p3) | Performance — buffer de `StreamEvent` fixo em 100 | 🟢 Baixa | Pequeno |
| [S1](#s1) | Segurança — sem retry automático em HTTP 429 no stream | 🔴 Alta | Médio |
| [S2](#s2) | Segurança — `AskUserTool` sem validação de `question` vazio | 🟢 Baixa | Pequeno |

---

## Testes

---

### T1

**Extrair lógica de orquestração para `internal/app` e cobrir com testes**

**Prioridade:** 🔴 Alta  
**Cobertura atual:** `cmd/escribia/main.go` → **26.1%** (8 funções a 0%)

#### Problema

As funções de orquestração do fluxo principal estão no pacote `main`, impossibilitando
testes unitários sem refatoração. Todas as 8 funções abaixo têm 0% de cobertura:

```
cmd/escribia/main.go:48   setupSession   — inicializa time, provider, vault, tools
cmd/escribia/main.go:82   buildRegistry  — cria vault e registra 5 tools
cmd/escribia/main.go:103  buildSystemPrompt
cmd/escribia/main.go:115  chatLoop       — REPL principal (loop de entrada do usuário)
cmd/escribia/main.go:176  executeTurn    — executa até 10 turnos de LLM+tools
cmd/escribia/main.go:205  runOneTurn     — 1 chamada ao QueryLoop
cmd/escribia/main.go:218  printEvent     — renderiza StreamEvent no terminal
cmd/escribia/main.go:233  runToolCalls   — executa tool calls e trata AskUser
cmd/escribia/main.go:247  resolveAskUser — pausa e lê resposta do usuário
```

O `main_test.go` atual cobre apenas funções de parsing de input (`handleCommand`, `selectTeam`),
que são triviais comparadas à lógica acima.

#### Solução

Mover essas funções para `internal/app` onde podem ser testadas com mocks:

```
internal/
  app/
    session.go      — Session struct, setupSession, buildRegistry
    loop.go         — chatLoop, executeTurn
    turn.go         — runOneTurn, printEvent, runToolCalls, resolveAskUser
    app_test.go     — testes com MockProvider e MockRegistry
```

Exemplo de como `executeTurn` fica testável:

```go
// internal/app/turn.go
type TurnRunner struct {
    prov    provider.Provider
    reg     *tools.Registry
    scanner io.Reader   // injetado — permite mock em testes
    output  io.Writer   // injetado — permite capturar saída nos testes
}

func (t *TurnRunner) ExecuteTurn(ctx context.Context, systemPrompt string, messages []provider.ChatMessage) []provider.ChatMessage { ... }

// internal/app/turn_test.go
func TestExecuteTurnWithToolCall(t *testing.T) {
    mock := &MockProvider{streamEvents: []provider.StreamEvent{ ... }}
    runner := &TurnRunner{prov: mock, reg: testRegistry(), scanner: strings.NewReader(""), output: io.Discard}
    msgs := runner.ExecuteTurn(ctx, "system", nil)
    assert.Len(t, msgs, 2) // user + assistant
}
```

#### Critério de aceite

- `internal/app` com cobertura ≥ 80%
- `cmd/escribia/main.go` reduzido a ≤ 30 linhas (só bootstrap + `os.Exit`)
- Testes para: turno simples, turno com tool call, turno com AskUser, ctx cancelado mid-turn, maxTurns atingido

---

### T2

**Adicionar `t.Parallel()` nos testes independentes de filesystem**

**Prioridade:** 🟡 Média  
**Impacto:** Reduzir tempo total de suite de ~2s para ~0.8s

#### Problema

Nenhum teste usa `t.Parallel()`. Os testes de `engine` e `provider` são completamente
independentes (sem filesystem, sem globals) e poderiam rodar em paralelo:

```go
// internal/engine/retry_test.go — todos são candidatos
func TestWithRetrySuccessFirstTry(t *testing.T) {   // sem t.Parallel()
func TestWithRetryExhausted(t *testing.T) {          // sem t.Parallel()
func TestWithRetryContextCancellation(t *testing.T) { // sem t.Parallel()

// internal/provider/openai_compat_test.go — usa httptest.Server (safe para parallel)
func TestCreateStreamSuccess(t *testing.T) {    // sem t.Parallel()
func TestCreateStreamHTTPError(t *testing.T) {  // sem t.Parallel()
```

#### Solução

Adicionar `t.Parallel()` no início de cada teste que não compartilha estado global.
Testes com `t.TempDir()` já são seguros para paralelo.

```go
// Antes
func TestWithRetrySuccessFirstTry(t *testing.T) {
    callCount := 0
    ...
}

// Depois
func TestWithRetrySuccessFirstTry(t *testing.T) {
    t.Parallel()
    callCount := 0
    ...
}
```

Candidatos em `retry_test.go`: todos os 20 testes.
Candidatos em `query_test.go`: todos exceto `TestQueryLoopContextCancelledMidStream` (usa goroutine com timing).
Candidatos em `provider/openai_compat_test.go`: os 32 que usam `httptest.NewServer`.

#### Critério de aceite

- `go test -race ./...` passa sem data race
- Tempo total de suite ≤ 1s (atualmente ~2.2s)
- Testes com `os.Getenv` precedidos por `t.Setenv` (já safe para parallel)

---

### T3

**Converter testes repetitivos para table-driven**

**Prioridade:** 🟡 Média  
**Benefício:** Reduzir ~60 funções de teste em ~20 table-driven mais expressivos

#### Problema

Vários grupos de testes testam variações do mesmo comportamento como funções independentes,
em vez de usar table-driven com `t.Run`. Isso dificulta adicionar novos casos:

```go
// internal/engine/retry_test.go:125-177 — 4 funções para a mesma função isClientError/isAuthError
func TestIsClientError(t *testing.T) {
    assert.False(t, isClientError(nil))
    assert.False(t, isClientError(errors.New("ok")))
    assert.True(t, isClientError(&provider.HTTPStatusError{StatusCode: 400}))
    assert.True(t, isClientError(&provider.HTTPStatusError{StatusCode: 404}))
    assert.True(t, isClientError(&provider.HTTPStatusError{StatusCode: 499}))
    assert.False(t, isClientError(&provider.HTTPStatusError{StatusCode: 500}))
    assert.False(t, isClientError(errors.New("timeout after 4000ms")))
}

func TestIsClientErrorHTTPStatusError(t *testing.T) {  // duplicação parcial
    assert.True(t, isClientError(&provider.HTTPStatusError{StatusCode: 400}))
    assert.True(t, isClientError(&provider.HTTPStatusError{StatusCode: 422}))
    assert.False(t, isClientError(&provider.HTTPStatusError{StatusCode: 500}))
}
```

#### Solução

```go
// Depois — table-driven unificado
func TestHTTPErrorClassification(t *testing.T) {
    t.Parallel()
    tests := []struct {
        name          string
        err           error
        wantClient    bool
        wantAuth      bool
        wantRateLimit bool
    }{
        {"nil error", nil, false, false, false},
        {"plain error", errors.New("timeout"), false, false, false},
        {"400 bad request", &provider.HTTPStatusError{StatusCode: 400}, true, false, false},
        {"401 unauthorized", &provider.HTTPStatusError{StatusCode: 401}, true, true, false},
        {"403 forbidden", &provider.HTTPStatusError{StatusCode: 403}, true, true, false},
        {"404 not found", &provider.HTTPStatusError{StatusCode: 404}, true, false, false},
        {"422 unprocessable", &provider.HTTPStatusError{StatusCode: 422}, true, false, false},
        {"429 rate limit", &provider.HTTPStatusError{StatusCode: 429}, true, false, true},
        {"500 server error", &provider.HTTPStatusError{StatusCode: 500}, false, false, false},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            assert.Equal(t, tt.wantClient, isClientError(tt.err))
            assert.Equal(t, tt.wantAuth, isAuthError(tt.err))
            assert.Equal(t, tt.wantRateLimit, IsRateLimited(tt.err))
        })
    }
}
```

Outros candidatos:
- `internal/vault/vault_test.go` — `TestVaultResolve` já usa table, mas `TestVaultWriteFileReadOnlyDir`, `TestVaultWriteFileMkdirAllError`, `TestVaultWriteFileTraversalError` poderiam ser unificados
- `internal/provider/openai_compat_test.go` — `TestRepairJSON*` (3 funções → 1 table)
- `internal/tools/file_tools_test.go` — `TestFileReadToolExecute*` (5 funções → 1 table)

#### Critério de aceite

- Grupos de testes para a mesma função consolidados em ≤ 1 função table-driven
- Cada caso tem nome descritivo no `t.Run`
- Nenhum comportamento removido — apenas reorganizado

---

### T4

**Cobrir os 5 branches faltantes de cobertura**

**Prioridade:** 🟡 Média

#### T4a — `countHashes` retorna `len(line)` quando todos os chars são `#`

**Arquivo:** `internal/tools/file_edit.go:110`

```go
func countHashes(line string) int {
    for i, ch := range line {
        if ch != '#' {
            return i
        }
    }
    return len(line)  // ← branch não coberto (cobertura: 75%)
}
```

**Fix:** Adicionar em `file_tools_test.go`:
```go
func TestFindSectionBoundsAllHashes(t *testing.T) {
    // Linha composta só de '#' — countHashes retorna len(line)
    lines := []string{"#####", "", "content", "## Next"}
    start, end, err := findSectionBounds(lines, "#####")
    require.NoError(t, err)
    assert.Equal(t, 0, start)
    assert.Equal(t, 3, end)
}
```

---

#### T4b — `startLineReader` ctx.Done() durante envio ao channel

**Arquivo:** `internal/provider/openai_sse.go:62`

```go
func startLineReader(ctx context.Context, body io.Reader) <-chan string {
    ch := make(chan string, 8)
    go func() {
        defer close(ch)
        scanner := bufio.NewScanner(body)
        for scanner.Scan() {
            select {
            case ch <- scanner.Text():
            case <-ctx.Done():
                return  // ← branch não coberto (cobertura: 87.5%)
            }
        }
    }()
    return ch
}
```

**Fix:** Adicionar teste onde `ctx` é cancelado enquanto o channel está cheio (buffer 8 + 9ª linha bloqueante):
```go
func TestStartLineReaderCtxCancelled(t *testing.T) {
    // Cria reader com 10 linhas mas channel buffer = 8
    // A 9ª linha bloqueia → ctx.Done() dispara
    content := strings.Repeat("data: chunk\n", 10)
    ctx, cancel := context.WithCancel(context.Background())

    ch := startLineReader(ctx, strings.NewReader(content))
    // Drena apenas 5 linhas, depois cancela
    for i := 0; i < 5; i++ { <-ch }
    cancel()
    // Channel deve fechar sem bloquear
    select {
    case <-time.After(500 * time.Millisecond):
        t.Fatal("startLineReader não saiu após ctx.Done()")
    case _, ok := <-ch:
        _ = ok // channel fechado ou linha recebida — ambos OK
    }
}
```

---

#### T4c — `decodeMessageResponse` branch `len(Choices) == 0`

**Arquivo:** `internal/provider/openai_compat.go:138`

```go
func (p *OpenAICompatProvider) decodeMessageResponse(body io.Reader) (*AssistantMessage, error) {
    var result openAIChatResponse
    if err := json.NewDecoder(body).Decode(&result); err != nil {
        return nil, fmt.Errorf("decode response: %w", err)
    }
    if len(result.Choices) == 0 {
        return nil, fmt.Errorf("no choices in response from model %q", result.Model) // ← 90.9%
    }
```

O teste `TestCreateMessageNoChoices` já existe mas vai pelo path HTTP — precisamos de um teste
direto de `decodeMessageResponse` que é o método privado. O path HTTP já cobre isso, mas
o coverage conta como não coberto porque o teste cobre o método público.

**Verificar:** Rodar `.tools/go/bin/go test -v -run TestCreateMessageNoChoices ./internal/provider/...`
e confirmar se o branch já está coberto. Se não estiver, adicionar request direta ao método.

---

#### T4d — `mergeAgent` branch `override.Tools` com len > 0

**Arquivo:** `internal/team/loader.go:163`

```go
func mergeAgent(base, override AgentDefinition) AgentDefinition {
    ...
    if len(override.Tools) > 0 {
        base.Tools = override.Tools  // ← branch não coberto (cobertura: 93.3%)
    }
    ...
}
```

**Fix:** Adicionar em `loader_test.go`:
```go
func TestMergeAgentTools(t *testing.T) {
    base := AgentDefinition{Name: "Writer", Tools: []string{"FileRead"}}
    override := AgentDefinition{Tools: []string{"FileRead", "FileWrite", "FileEdit"}}

    result := mergeAgent(base, override)
    assert.Equal(t, []string{"FileRead", "FileWrite", "FileEdit"}, result.Tools)
}
```

---

#### T4e — `loadEmbedded` branches de erro do `embed.FS`

**Arquivo:** `internal/team/loader.go:76-99`

```go
func (l *Loader) loadEmbedded() {
    entries, err := defaultTeamsFS.ReadDir("defaults")
    if err != nil {
        return  // ← não testado (69.2% coverage)
    }
    ...
    data, err := defaultTeamsFS.ReadFile("defaults/" + entry.Name())
    if err != nil {
        continue  // ← não testado
    }
    ...
    if err := yaml.Unmarshal(data, &team); err != nil {
        continue  // ← não testado
    }
}
```

**Observação:** Esses três branches são **defensivos para um filesystem embedded imutável** —
`embed.FS` nunca falha em binário compilado. São essencialmente dead code de produção.

**Decisão:** Documentar explicitamente por que não são testados, ou extrair a lógica de loading
para uma função que receba uma `fs.FS` injetável:

```go
// Torna o Loader testável com fs.FS injetado
type Loader struct {
    teamsFS    fs.FS   // injetado — permite mock em testes
    embedded   map[string]TeamDefinition
    userDir    string
    projectDir string
}

func NewLoader() *Loader {
    return newLoaderFromFS(defaultTeamsFS)
}

func newLoaderFromFS(teamsFS fs.FS) *Loader {
    l := &Loader{
        teamsFS:    teamsFS,
        embedded:   make(map[string]TeamDefinition),
        userDir:    filepath.Join(configDir(), "teams"),
        projectDir: ".escribia/teams",
    }
    l.loadEmbedded()
    return l
}
```

Isso permite testar com um `fstest.MapFS` customizado com YAML inválido.

#### Critério de aceite

- Cobertura de `countHashes` → 100%
- Cobertura de `startLineReader` → 100%  
- Cobertura de `mergeAgent` → 100%
- `loadEmbedded` documentado ou refatorado com `fs.FS` injetável

---

## Qualidade

---

### Q1

**`setupSession` retorna 6 valores — refatorar para struct `AppSession`**

**Prioridade:** 🔴 Alta  
**Arquivo:** `cmd/escribia/main.go:48`

#### Problema

```go
// cmd/escribia/main.go:48
func setupSession(scanner *bufio.Scanner) (*team.TeamDefinition, provider.FactoryConfig, provider.Provider, *tools.Registry, string, error) {
```

Retornar 6 valores viola o princípio de responsabilidade única e é impraticável para testes.
Cada valor nulo (quando o usuário cancela na seleção de time) precisa de um `nil` placeholder
para cada tipo diferente.

Exemplo do call site com a confusão dos 6 returns:
```go
// cmd/escribia/main.go:31
selectedTeam, factoryCfg, prov, reg, systemPrompt, err := setupSession(scanner)
if err != nil { ... }
if selectedTeam == nil { ... }  // nil check separado do erro
```

#### Solução

Definir `AppSession` em `internal/app/session.go`:

```go
// internal/app/session.go
type AppSession struct {
    Team         *team.TeamDefinition
    FactoryCfg   provider.FactoryConfig
    Provider     provider.Provider
    Registry     *tools.Registry
    SystemPrompt string
}

// Setup constrói a session a partir das interações iniciais.
// Retorna nil, nil quando o usuário cancela a seleção de time.
// Example: sess, err := Setup(ctx, scanner)
func Setup(scanner *bufio.Scanner) (*AppSession, error) {
    ...
}
```

O call site fica:
```go
sess, err := app.Setup(scanner)
if err != nil { os.Exit(1) }
if sess == nil { return } // usuário cancelou
```

#### Critério de aceite

- `setupSession` removida de `main.go`
- `AppSession` struct em `internal/app/session.go`
- `Setup` testável com `MockProvider` e `strings.NewReader` como scanner
- `main.go` reduz de ~30 para ~20 linhas

---

### Q2

**`NewOrchestrator` recriado a cada chamada de `runToolCalls`**

**Prioridade:** 🟢 Baixa  
**Arquivo:** `cmd/escribia/main.go:235`

#### Problema

```go
// cmd/escribia/main.go:233-240
func runToolCalls(ctx context.Context, calls []provider.ToolCall, registry *tools.Registry, scanner *bufio.Scanner) []provider.ChatMessage {
    fmt.Printf("[Executando %d tool(s)...]\n", len(calls))
    orchestrator := tools.NewOrchestrator(registry)  // ← recriado a cada turno com tools
    results, err := orchestrator.ExecuteTools(ctx, calls)
```

`NewOrchestrator` é criado a cada chamada — a cada turno do loop que contiver tool calls.
Embora a alocação seja trivial (apenas copia o ponteiro do registry), é semanticamente
incorreto criar e descartar um objeto stateless repetidamente.

#### Solução

Passar o `Orchestrator` como parâmetro ou criar uma vez em `executeTurn`:

```go
// Opção A — criar uma vez em executeTurn e passar para runToolCalls
func executeTurn(ctx context.Context, prov provider.Provider, systemPrompt string,
    messages []provider.ChatMessage, reg *tools.Registry, scanner *bufio.Scanner) []provider.ChatMessage {

    orch := tools.NewOrchestrator(reg)  // criado uma vez, reutilizado em todos os turnos

    for turn := 0; turn < maxTurns; turn++ {
        ...
        toolResults := runToolCalls(ctx, result.AssistantMsg.ToolCalls, orch, scanner)
        ...
    }
}

func runToolCalls(ctx context.Context, calls []provider.ToolCall, orch *tools.Orchestrator, scanner *bufio.Scanner) []provider.ChatMessage {
    results, err := orch.ExecuteTools(ctx, calls)
    ...
}
```

#### Critério de aceite

- `NewOrchestrator` chamado apenas uma vez por `executeTurn`
- Comportamento idêntico ao atual
- Testes passam sem alteração

---

### Q3

**`mergeAgent.Tools` não coberto por nenhum teste existente**

> Ver [T4d](#t4d) — já documentado na seção de Testes.

---

## Performance

---

### P1

**`WithRetry` ausente no path de stream — sem proteção contra falhas transitórias**

**Prioridade:** 🔴 Alta  
**Arquivo:** `cmd/escribia/main.go:207` e `internal/engine/retry.go:35`

#### Problema

`WithRetry` existe e está bem implementado, mas **nunca é chamado no path crítico de stream**:

```go
// cmd/escribia/main.go:207 — chamada direta, sem retry
func runOneTurn(ctx context.Context, prov provider.Provider, systemPrompt string,
    messages []provider.ChatMessage, registry *tools.Registry) (engine.TurnResult, string) {

    doneCh := make(chan engine.TurnResult, 1)
    stream := engine.QueryLoop(ctx, prov, systemPrompt, messages, registry.ToToolDefinitions(), doneCh)
    // ↑ Se isso falhar (503, timeout de rede, 429), o erro vai direto para o usuário
    // sem nenhuma tentativa de retry
```

Enquanto `WithRetry` em `internal/engine/retry.go:35` aguarda ser usado:

```go
// internal/engine/retry.go:35 — nunca chamado no path de stream
func WithRetry(ctx context.Context, cfg RetryConfig, fn func() error) error {
    for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
        ...
    }
}
```

Em produção com OpenRouter, erros 429 (rate limit) e 503 (sobrecarga) são comuns.
Sem retry, o usuário vê um erro imediatamente e precisa redigitar a mensagem.

#### Solução

Integrar `WithRetry` diretamente em `runQueryOnce` no engine:

```go
// internal/engine/query.go — runQueryOnce com retry
func runQueryOnce(
    ctx context.Context,
    prov provider.Provider,
    systemPrompt string,
    messages []provider.ChatMessage,
    tools []provider.ToolDefinition,
    out chan<- provider.StreamEvent,
    doneCh chan<- TurnResult,
) {
    all := buildMessages(systemPrompt, messages)

    var stream <-chan provider.StreamEvent
    err := WithRetry(ctx, DefaultRetryConfig(), func() error {
        var e error
        stream, e = prov.CreateStream(ctx, provider.StreamParams{
            Model: prov.Model(), Messages: all, Tools: tools,
            MaxTokens: 2048, Temperature: 0.7, Stream: true,
        })
        return e
    })
    if err != nil {
        sendError(out, doneCh, fmt.Errorf("create stream: %w", err))
        return
    }
    ...
}
```

**Comportamento esperado:**
- HTTP 429 → aguarda backoff e retenta (até 3x por padrão)
- HTTP 5xx → retenta
- HTTP 401/403 → falha imediata (sem retry)
- ctx cancelado → falha imediata

#### Critério de aceite

- `runQueryOnce` usa `WithRetry` com `DefaultRetryConfig()` para `CreateStream`
- Teste: mock que falha 2x com 429 e succeeds na 3ª → `QueryLoop` retorna resultado correto
- Teste: mock que falha com 401 → falha imediata sem retry
- Comportamento manual: simular OpenRouter offline → usuário vê "tentando novamente..." em vez de erro imediato

---

### P2

**`bufio.Scanner` sem buffer customizado — trunca SSE lines > 64 KB**

**Prioridade:** 🟡 Média  
**Arquivo:** `internal/provider/openai_sse.go:57`

#### Problema

```go
// internal/provider/openai_sse.go:57
func startLineReader(ctx context.Context, body io.Reader) <-chan string {
    ch := make(chan string, 8)
    go func() {
        defer close(ch)
        scanner := bufio.NewScanner(body)  // ← buffer padrão de 64 KB
        for scanner.Scan() {
```

O `bufio.Scanner` usa buffer padrão de **64 KB por linha**. Uma linha SSE com um tool result
contendo um arquivo `.md` grande (ex: artigo de 100 KB) seria **silenciosamente truncada**,
causando um JSON mal-formado que é descartado sem erro (o chunk inválido é ignorado).

Este comportamento já está parcialmente protegido por `repairJSON`, mas o root cause
permanece: a linha seria cortada, não apenas truncada no JSON.

#### Solução

```go
// internal/provider/openai_sse.go
const sseMaxLineBytes = 1 << 20 // 1 MB — suficiente para qualquer tool result razoável

func startLineReader(ctx context.Context, body io.Reader) <-chan string {
    ch := make(chan string, 8)
    go func() {
        defer close(ch)
        scanner := bufio.NewScanner(body)
        scanner.Buffer(make([]byte, sseMaxLineBytes), sseMaxLineBytes) // ← fix
        for scanner.Scan() {
            select {
            case ch <- scanner.Text():
            case <-ctx.Done():
                return
            }
        }
    }()
    return ch
}
```

#### Critério de aceite

- `startLineReader` usa `scanner.Buffer` com limite de 1 MB
- Teste: SSE com linha de 100 KB → processada corretamente sem truncamento
- Constante `sseMaxLineBytes` documentada e configurável via `OpenAICompatConfig` (opcional)

---

### P3

**Buffer de `StreamEvent` fixo em 100 — pode bloquear com respostas muito longas**

**Prioridade:** 🟢 Baixa  
**Arquivo:** `internal/provider/openai_compat.go:80` e `internal/engine/query.go:30`

#### Problema

```go
// internal/provider/openai_compat.go:80
out := make(chan StreamEvent, 100)  // buffer fixo

// internal/engine/query.go:30
out := make(chan provider.StreamEvent, 100)  // buffer fixo
```

Um modelo que gera mais de 100 tokens antes que o consumer processe o primeiro
causará bloqueio do sender. Na prática, o consumer (a TUI futura ou o `main`) processa
rápido o suficiente, mas com latência de terminal alta (ex: SSH remoto) pode ocorrer.

#### Solução

Tornar o buffer configurável via `OpenAICompatConfig`:

```go
// internal/provider/types.go — adicionar ao OpenAICompatConfig
type OpenAICompatConfig struct {
    ...
    StreamBufferSize int // 0 usa o default de 100
}

// internal/provider/openai_compat.go
func (p *OpenAICompatProvider) CreateStream(...) (<-chan StreamEvent, error) {
    ...
    bufSize := p.streamBufferSize
    if bufSize == 0 { bufSize = 100 }
    out := make(chan StreamEvent, bufSize)
    go p.consumeSSEStream(ctx, resp.Body, out)
    return out, nil
}
```

#### Critério de aceite

- `OpenAICompatConfig` aceita `StreamBufferSize int` (0 = default 100)
- Comportamento atual preservado quando zero
- Documentado no comentário do struct

---

## Segurança

---

### S1

**Sem retry automático em HTTP 429 no path de stream**

> **Ver [P1](#p1)** — o retry de `WithRetry` resolve simultaneamente a questão de performance
> (falhas transitórias) e segurança (evita que rate limiting seja interpretado como falha permanente,
> o que poderia levar o usuário a reenviar mensagens rapidamente, agravando o rate limit).

---

### S2

**`AskUserTool` não valida `question` vazio**

**Prioridade:** 🟢 Baixa  
**Arquivo:** `internal/tools/ask_user.go:40`

#### Problema

```go
// internal/tools/ask_user.go:40
func (t *AskUserTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
    var args struct {
        Question string `json:"question"`
    }
    if err := json.Unmarshal(input, &args); err != nil {
        return ToolResult{}, fmt.Errorf("parse args: %w", err)
    }
    // ← sem validação de args.Question == ""
    return ToolResult{AskUser: args.Question}, nil
}
```

Se o LLM invocar `AskUser` com `question: ""` (não deveria, mas pode acontecer com
modelos menores ou prompts mal calibrados), o loop principal mostrará uma prompt vazia
ao usuário (`[Pergunta do assistente]: `), que é confuso.

#### Solução

```go
func (t *AskUserTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
    var args struct {
        Question string `json:"question"`
    }
    if err := json.Unmarshal(input, &args); err != nil {
        return ToolResult{}, fmt.Errorf("parse args: %w", err)
    }
    if args.Question == "" {
        return ToolResult{}, fmt.Errorf("question is required, got empty string")
    }
    return ToolResult{AskUser: args.Question}, nil
}
```

#### Critério de aceite

- `Execute` retorna erro quando `Question == ""`
- Novo teste: `TestAskUserToolExecuteEmptyQuestion`
- Comportamento com question válida idêntico ao atual

---

## Referência de Impacto

```
Item  Nota atual  Nota esperada  Δ
────────────────────────────────────────
T1    7.8         8.5            +0.7  (cmd/escribia 26% → 80%)
T2    7.8         8.1            +0.3  (suite 2s → <1s)
T3    7.8         8.0            +0.2  (legibilidade)
T4    7.8         8.0            +0.2  (5 branches faltantes)
Q1    8.0         8.4            +0.4  (SRP na assinatura)
Q2    8.0         8.1            +0.1  (minor)
P1    8.8         9.3            +0.5  (retry em stream)
P2    8.8         9.0            +0.2  (SSE buffer)
S1    9.3         9.6            +0.3  (idem P1)
────────────────────────────────────────
Geral  8.4        ~9.0           +0.6
```

---

## Referências

| Doc | Conteúdo |
|---|---|
| [CODE_STYLE.md](CODE_STYLE.md) | Regras de estilo aplicadas ao codebase |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Arquitetura target do EscribIA |
| [DEVELOPMENT_ROADMAP.md](DEVELOPMENT_ROADMAP.md) | Fases de desenvolvimento |
