# EscribIA — Guia de Estilo de Código

> Regras aplicadas em todo o codebase. Toda PR deve respeitar este guia.
> Dúvidas? A resposta padrão é "siga a regra mais restritiva".

---

## 1. Tamanho de Funções e Arquivos

| Regra | Limite |
|---|---|
| Função | 4–20 linhas |
| Arquivo | < 500 linhas |

**Funções longas são sempre um sinal de responsabilidade múltipla.** Divida antes de fazer a PR.

```go
// ✗ ruim — 80 linhas fazendo 4 coisas
func executeTurn(ctx, prov, prompt, msgs, registry, scanner) []ChatMessage { ... }

// ✓ bom — cada função faz uma coisa
func runOneTurn(ctx, prov, prompt, msgs, registry) (TurnResult, string) { ... }
func printEvent(event StreamEvent, sb *strings.Builder)                  { ... }
func runToolCalls(ctx, calls, registry, scanner) []ChatMessage           { ... }
func resolveAskUser(results []ChatMessage, scanner *bufio.Scanner)       { ... }
```

---

## 2. Responsabilidade Única (SRP)

Uma função faz **uma coisa**. Um arquivo agrupa **uma responsabilidade**.

```
provider/
  openai_compat.go     → struct + métodos HTTP (CreateStream, CreateMessage)
  openai_sse.go        → consumo de SSE (consumeSSEStream, processChunk)
  openai_api_types.go  → structs da API OpenAI (request/response)
  types.go             → tipos internos do EscribIA
  factory.go           → criação e resolução de providers
```

---

## 3. Nomes Específicos

- Proibido: `data`, `handler`, `Manager`, `info`, `result`, `resp` como nomes de variável ou parâmetro em funções públicas.
- Prefira nomes que retornem **< 5 resultados** no grep do projeto.
- Parâmetros `[]byte` de conteúdo de arquivo → use `content`, não `data`.

```go
// ✗ ruim
func (v *Vault) WriteFile(relPath string, data []byte) error

// ✓ bom
func (v *Vault) WriteFile(relPath string, content []byte) error
```

---

## 4. Tipos Explícitos

- **Proibido**: `any`, `interface{}`, `Dict` como tipo de parâmetro ou retorno de função.
- Tipos dinâmicos necessários (ex: JSON Schema) devem ser nomeados explicitamente:

```go
// ✗ ruim
InputSchema() map[string]interface{}

// ✓ bom
type JSONSchema map[string]interface{}   // tipo nomeado com propósito claro
InputSchema() provider.JSONSchema
```

- Use structs tipados para corpos de requisição HTTP, não `map[string]interface{}`:

```go
// ✗ ruim
body := map[string]interface{}{"model": "gpt-4", "stream": true}

// ✓ bom
type openAIChatRequest struct {
    Model  string `json:"model"`
    Stream bool   `json:"stream,omitempty"`
}
```

---

## 5. Indentação Máxima de 2 Níveis

Máximo **2 níveis de indentação lógica** dentro de uma função.
Resolva com early return ou extraindo funções auxiliares.

```go
// ✗ ruim — 4 níveis
for _, call := range calls {
    if !ok {
        if len(batch) > 0 {
            if tool.IsReadOnly() {
                batch = append(batch, call)
            }
        }
    }
}

// ✓ bom — extrair isParallelSafe() reduz para 2 níveis
for _, call := range calls {
    if o.isParallelSafe(call) {
        readBatch = append(readBatch, call)
        continue
    }
    batches = flushReadBatch(batches, readBatch)
}
```

---

## 6. Mensagens de Erro com Valor

Toda mensagem de erro deve incluir o **valor ofensor** e/ou o **shape esperado**.

```go
// ✗ ruim — sem contexto
return nil, fmt.Errorf("no choices in response")
return nil, fmt.Errorf("idle timeout")
return nil, fmt.Errorf("no provider available")

// ✓ bom — com valor
return nil, fmt.Errorf("no choices in response from model %q", result.Model)
return nil, fmt.Errorf("idle timeout after %s without a chunk", p.streamIdleTimeout)
return nil, fmt.Errorf("no provider available: checked ESCRIBIA_PROVIDER=%q, default=%q", ...)
```

---

## 7. Sem Duplicação de Lógica

Lógica idêntica em dois lugares → extraia uma função ou tipo compartilhado.  
Mensagens de erro idênticas em arquivos diferentes são **aceitáveis** quando são wraps independentes da mesma operação de baixo nível.

```go
// ✓ aceitável — cada tool wraps independentemente a mesma operação vault
// file_read.go:  fmt.Errorf("read file: %w", err)
// file_edit.go:  fmt.Errorf("read file: %w", err)

// ✗ não aceitável — lógica de acumulação duplicada em dois lugares
```

---

## 8. Early Returns

Prefira early returns a ifs aninhados.

```go
// ✗ ruim
func process(x int) error {
    if x > 0 {
        if isValid(x) {
            return doWork(x)
        }
    }
    return nil
}

// ✓ bom
func process(x int) error {
    if x <= 0 || !isValid(x) {
        return nil
    }
    return doWork(x)
}
```

---

## 9. Comentários: WHY, não WHAT

Escreva o **porquê**, não o que o código faz (o código já diz isso).

```go
// ✗ ruim — descreve o que já é óbvio
// incrementa o contador
i++

// ✓ bom — explica a razão não-óbvia
// streamClient sem Timeout global — o controle de idle é feito por chunk.
// Um timeout de client interromperia respostas longas legítimas no meio do stream.
streamClient: &http.Client{Timeout: 0},
```

---

## 10. Docstrings em Funções Públicas

Toda função pública deve ter:
1. **Intenção** — o que ela faz e por quê.
2. **Uma linha `// Example:`** com uso concreto.

```go
// WithRetry executes fn with exponential backoff + jitter, retrying up to cfg.MaxRetries times.
// Stops early on context cancellation, auth errors (401/403), and 4xx when Retry4xx is false.
// Example: err := WithRetry(ctx, DefaultRetryConfig(), func() error { return callAPI() })
func WithRetry(ctx context.Context, cfg RetryConfig, fn func() error) error { ... }
```

Exceções aceitáveis: accessors triviais (`BasePath() string`) e implementações de interface sem lógica.

---

## 11. Testes: F.I.R.S.T.

| Letra | Significado |
|---|---|
| **F**ast | Sem sleeps desnecessários, sem I/O real |
| **I**ndependent | Cada teste é isolado — sem dependência entre testes |
| **R**epeatable | Mesmo resultado em qualquer ambiente |
| **S**elf-validating | `assert.*` ou `require.*` — sem prints manuais |
| **T**imely | Escrito junto com o código de produção |

**Mock de I/O externo com named fake classes** (não inline stubs):

```go
// ✗ ruim — stub inline anônimo
mock := struct{ ... }{ ... }

// ✓ bom — named fake class reutilizável
type MockProvider struct {
    streamEvents []provider.StreamEvent
    streamError  error
}
func (m *MockProvider) CreateStream(...) (<-chan StreamEvent, error) { ... }
```

---

## 12. Injeção de Dependência

Dependências entram por **construtor ou parâmetro**. Proibido `os.Getenv()` fora de `factory.go`.

```go
// ✗ ruim — lê env diretamente na lógica de negócio
func buildProvider() Provider {
    key := os.Getenv("OPENROUTER_API_KEY")
    ...
}

// ✓ bom — env resolvido na factory, injetado por parâmetro
p, err := provider.ResolveProvider(agentProvider, agentModel, factoryCfg)
```

---

## 13. Encapsulamento de Libs de Terceiros

Toda lib externa fica atrás de uma interface própria deste projeto.

```go
// ✓ provider/types.go — interface própria que oculta go-yaml, net/http, bufio
type Provider interface {
    CreateStream(ctx context.Context, params StreamParams) (<-chan StreamEvent, error)
    CreateMessage(ctx context.Context, params MessageParams) (*AssistantMessage, error)
    Name() string
    Model() string
    ContextWindow() int
    MaxOutput() int
}
```

Código de aplicação interage apenas com `Provider` — nunca com `*http.Client` diretamente.

---

## 14. Logging

| Contexto | Formato |
|---|---|
| Debugging / observabilidade | JSON estruturado |
| Output para o usuário (CLI) | Texto plano |

```go
// ✓ output de CLI — texto plano
fmt.Printf("Provider: %s (%s)\n", prov.Name(), prov.Model())

// ✓ log de debug interno (quando implementar)
log.Info("stream started", "model", prov.Model(), "tokens_max", params.MaxTokens)
```

---

## 15. Formatação

Use `gofmt` (incluído em `.tools/go/bin/gofmt`). Nenhuma discussão de estilo além disso.

```bash
.tools/go/bin/gofmt -w ./internal/... ./cmd/...
```

---

## Referência Rápida de Violações Comuns

| Violação | Fix |
|---|---|
| Função > 20 linhas | Identificar responsabilidades e extrair funções |
| `map[string]interface{}` em assinatura | Definir `type NomeClaro map[string]interface{}` |
| `interface{}` / `any` em parâmetro | Definir struct tipado |
| Erro sem valor ofensor | Adicionar `%q`, `%v`, `%d` com o valor problemático |
| Nesting > 2 níveis | Early return + extrair helper |
| Nome genérico (`data`, `handler`) | Escolher nome que descreva o domínio |
| Docstring sem `Example:` | Adicionar linha `// Example: uso_concreto()` |
| Lib de terceiro exposta na API | Criar interface interna e injetar |
