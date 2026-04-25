# EscribIA — Configuracao de Providers

> OpenRouter (cloud) e Studio LM (local), ambos via API OpenAI-compatible.

---

## 1. Visao Geral

O EscribIA usa **um unico shim** para ambos os providers, ja que tanto o OpenRouter quanto o Studio LM sao compativeis com a API OpenAI (`/v1/chat/completions`).

```
┌─────────────────────┐
│  AgentRunner         │
│  (quer chamar LLM)   │
└──────────┬──────────┘
           │
           v
┌─────────────────────┐
│  Provider Interface  │   ← Interface unica
│  CreateStream()      │
│  CreateMessage()     │
└──────────┬──────────┘
           │
     ┌─────┴─────┐
     │           │
     v           v
┌──────────┐ ┌──────────────┐
│OpenRouter│ │ Studio LM    │
│ (cloud)  │ │ (local)      │
│ :443     │ │ :1234        │
└──────────┘ └──────────────┘
```

---

## 2. Configuracao

### 2.1 Arquivo de Configuracao Global

Local: `~/.config/escribia/config.yaml`

```yaml
# ~/.config/escribia/config.yaml

providers:
  openrouter:
    name: "OpenRouter"
    base_url: "https://openrouter.ai/api/v1"
    api_key: "${OPENROUTER_API_KEY}"  # Referencia env var
    default_model: "anthropic/claude-sonnet-4"
    models:
      - id: "anthropic/claude-sonnet-4"
        name: "Claude Sonnet 4"
        context_window: 200000
        max_output: 8192
      - id: "anthropic/claude-haiku-3.5"
        name: "Claude Haiku 3.5"
        context_window: 200000
        max_output: 8192
      - id: "google/gemini-2.5-pro"
        name: "Gemini 2.5 Pro"
        context_window: 1000000
        max_output: 8192
      - id: "deepseek/deepseek-chat-v3"
        name: "DeepSeek V3"
        context_window: 128000
        max_output: 8192

  studiolm:
    name: "Studio LM (Local)"
    base_url: "http://localhost:1234/v1"
    api_key: ""  # Studio LM nao exige API key
    default_model: "qwen2.5-72b"
    models:
      - id: "qwen2.5-72b"
        name: "Qwen 2.5 72B"
        context_window: 32768
        max_output: 4096
      - id: "llama-3.3-70b"
        name: "Llama 3.3 70B"
        context_window: 128000
        max_output: 4096

# Provider padrao
default_provider: "openrouter"
```

### 2.2 Variaveis de Ambiente

```bash
# OpenRouter
export OPENROUTER_API_KEY="sk-or-v1-..."

# Studio LM (opcional, normalmente nao precisa)
export STUDIOLM_BASE_URL="http://localhost:1234/v1"

# Override global de provider via env
export ESCRIBIA_PROVIDER="studiolm"       # Forca provider local
export ESCRIBIA_MODEL="qwen2.5-72b"       # Forca modelo
```

### 2.3 Hierarquia de Resolucao

```
1. Env vars (ESCRIBIA_PROVIDER, ESCRIBIA_MODEL) — override absoluto
2. Config do time/agente (teams/*.yaml → agents.writer.provider)
3. Config do time (teams/*.yaml → default_provider)
4. Config global (~/.config/escribia/config.yaml → default_provider)
5. Fallback: openrouter
```

---

## 3. Implementacao do Provider Shim

### 3.1 Interface

```go
package provider

import "context"

type Provider interface {
    // Streaming: retorna channel de eventos SSE
    CreateStream(ctx context.Context, params StreamParams) (<-chan StreamEvent, error)

    // Sincrono: retorna mensagem completa (fallback)
    CreateMessage(ctx context.Context, params MessageParams) (*AssistantMessage, error)

    // Metadata
    Name() string
    Model() string
    ContextWindow() int
    MaxOutput() int
}

type StreamParams struct {
    Model       string
    Messages    []ChatMessage
    Tools       []ToolDefinition
    MaxTokens   int
    Temperature float64
    Stream      bool
}

type StreamEvent struct {
    Type    StreamEventType
    Delta   *ContentDelta  // Texto parcial
    ToolCall *ToolCallDelta // Tool call parcial
    Usage   *Usage         // Tokens usados
    Done    bool
}

type StreamEventType int

const (
    EventContentDelta StreamEventType = iota
    EventToolCallDelta
    EventUsage
    EventDone
    EventError
)
```

### 3.2 Implementacao OpenAI-Compatible

```go
package provider

import (
    "bufio"
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
)

type OpenAICompatProvider struct {
    name       string
    baseURL    string
    apiKey     string
    model      string
    ctxWindow  int
    maxOutput  int
    httpClient *http.Client
}

func NewOpenAICompatProvider(cfg ProviderConfig) *OpenAICompatProvider {
    return &OpenAICompatProvider{
        name:      cfg.Name,
        baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
        apiKey:    cfg.APIKey,
        model:     cfg.DefaultModel,
        ctxWindow: cfg.ContextWindow,
        maxOutput: cfg.MaxOutput,
        httpClient: &http.Client{
            Timeout: 5 * time.Minute,
        },
    }
}

func (p *OpenAICompatProvider) CreateStream(ctx context.Context, params StreamParams) (<-chan StreamEvent, error) {
    // 1. Montar request body
    body := p.buildRequestBody(params)
    body["stream"] = true

    jsonBody, err := json.Marshal(body)
    if err != nil {
        return nil, fmt.Errorf("marshal request: %w", err)
    }

    // 2. Criar HTTP request
    req, err := http.NewRequestWithContext(ctx, "POST",
        p.baseURL+"/chat/completions",
        bytes.NewReader(jsonBody))
    if err != nil {
        return nil, fmt.Errorf("create request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    if p.apiKey != "" {
        req.Header.Set("Authorization", "Bearer "+p.apiKey)
    }

    // Headers especificos do OpenRouter
    if strings.Contains(p.baseURL, "openrouter.ai") {
        req.Header.Set("HTTP-Referer", "https://github.com/escribia")
        req.Header.Set("X-Title", "EscribIA")
    }

    // 3. Executar request
    resp, err := p.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("http request: %w", err)
    }

    if resp.StatusCode != http.StatusOK {
        defer resp.Body.Close()
        errBody, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("api error %d: %s", resp.StatusCode, string(errBody))
    }

    // 4. Consumir SSE stream em goroutine
    out := make(chan StreamEvent, 100)
    go p.consumeSSEStream(ctx, resp.Body, out)

    return out, nil
}

func (p *OpenAICompatProvider) consumeSSEStream(ctx context.Context, body io.ReadCloser, out chan<- StreamEvent) {
    defer close(out)
    defer body.Close()

    // Idle watchdog: aborta se nenhum chunk em 90s
    idleTimeout := 90 * time.Second
    timer := time.NewTimer(idleTimeout)
    defer timer.Stop()

    scanner := bufio.NewScanner(body)

    // Estado para acumular tool calls parciais
    toolCallBuffers := make(map[int]*ToolCallAccumulator)

    for {
        select {
        case <-ctx.Done():
            out <- StreamEvent{Type: EventError}
            return
        case <-timer.C:
            out <- StreamEvent{Type: EventError}
            return
        default:
            if !scanner.Scan() {
                return
            }
            timer.Reset(idleTimeout)

            line := scanner.Text()
            if !strings.HasPrefix(line, "data: ") {
                continue
            }

            data := strings.TrimPrefix(line, "data: ")
            if data == "[DONE]" {
                out <- StreamEvent{Type: EventDone, Done: true}
                return
            }

            var chunk OpenAIChatChunk
            if err := json.Unmarshal([]byte(data), &chunk); err != nil {
                continue
            }

            events := p.processChunk(chunk, toolCallBuffers)
            for _, event := range events {
                out <- event
            }
        }
    }
}

func (p *OpenAICompatProvider) buildRequestBody(params StreamParams) map[string]interface{} {
    messages := make([]map[string]interface{}, 0, len(params.Messages))
    for _, msg := range params.Messages {
        messages = append(messages, msg.ToOpenAIFormat())
    }

    body := map[string]interface{}{
        "model":       params.Model,
        "messages":    messages,
        "max_tokens":  params.MaxTokens,
        "temperature": params.Temperature,
    }

    if len(params.Tools) > 0 {
        tools := make([]map[string]interface{}, 0, len(params.Tools))
        for _, t := range params.Tools {
            tools = append(tools, map[string]interface{}{
                "type": "function",
                "function": map[string]interface{}{
                    "name":        t.Name,
                    "description": t.Description,
                    "parameters":  t.InputSchema,
                },
            })
        }
        body["tools"] = tools
    }

    return body
}
```

### 3.3 Conversao de Mensagens

```go
// Formato interno EscribIA → formato OpenAI API
func (m *ChatMessage) ToOpenAIFormat() map[string]interface{} {
    switch m.Role {
    case "system":
        return map[string]interface{}{
            "role":    "system",
            "content": m.Content,
        }

    case "user":
        // Se tem tool_results, converte para role "tool"
        if m.ToolResult != nil {
            return map[string]interface{}{
                "role":         "tool",
                "tool_call_id": m.ToolResult.ToolCallID,
                "content":      m.ToolResult.Content,
            }
        }
        return map[string]interface{}{
            "role":    "user",
            "content": m.Content,
        }

    case "assistant":
        msg := map[string]interface{}{
            "role":    "assistant",
            "content": m.Content,
        }
        if len(m.ToolCalls) > 0 {
            toolCalls := make([]map[string]interface{}, 0, len(m.ToolCalls))
            for _, tc := range m.ToolCalls {
                toolCalls = append(toolCalls, map[string]interface{}{
                    "id":   tc.ID,
                    "type": "function",
                    "function": map[string]interface{}{
                        "name":      tc.Name,
                        "arguments": tc.ArgumentsJSON,
                    },
                })
            }
            msg["tool_calls"] = toolCalls
        }
        return msg
    }
    return nil
}
```

### 3.4 Acumulacao de Tool Calls Parciais

```go
type ToolCallAccumulator struct {
    ID            string
    Name          string
    ArgumentsJSON strings.Builder
}

func (p *OpenAICompatProvider) processChunk(
    chunk OpenAIChatChunk,
    accumulators map[int]*ToolCallAccumulator,
) []StreamEvent {
    var events []StreamEvent

    if len(chunk.Choices) == 0 {
        return events
    }

    delta := chunk.Choices[0].Delta

    // Texto parcial
    if delta.Content != "" {
        events = append(events, StreamEvent{
            Type:  EventContentDelta,
            Delta: &ContentDelta{Text: delta.Content},
        })
    }

    // Tool calls parciais
    for _, tc := range delta.ToolCalls {
        acc, exists := accumulators[tc.Index]
        if !exists {
            acc = &ToolCallAccumulator{
                ID:   tc.ID,
                Name: tc.Function.Name,
            }
            accumulators[tc.Index] = acc
        }
        if tc.Function.Name != "" {
            acc.Name = tc.Function.Name
        }
        if tc.ID != "" {
            acc.ID = tc.ID
        }
        acc.ArgumentsJSON.WriteString(tc.Function.Arguments)
    }

    // Quando o stream termina um choice, emite tool calls completas
    if chunk.Choices[0].FinishReason == "tool_calls" || chunk.Choices[0].FinishReason == "stop" {
        for _, acc := range accumulators {
            if acc.Name != "" {
                args := acc.ArgumentsJSON.String()
                // Tenta reparar JSON incompleto
                args = repairJSON(args)

                events = append(events, StreamEvent{
                    Type: EventToolCallDelta,
                    ToolCall: &ToolCallDelta{
                        ID:            acc.ID,
                        Name:          acc.Name,
                        ArgumentsJSON: args,
                        Complete:      true,
                    },
                })
            }
        }
    }

    // Uso de tokens
    if chunk.Usage != nil {
        events = append(events, StreamEvent{
            Type: EventUsage,
            Usage: &Usage{
                PromptTokens:     chunk.Usage.PromptTokens,
                CompletionTokens: chunk.Usage.CompletionTokens,
                TotalTokens:      chunk.Usage.TotalTokens,
            },
        })
    }

    return events
}

// Tenta reparar JSON truncado pelo stream
func repairJSON(s string) string {
    s = strings.TrimSpace(s)
    if json.Valid([]byte(s)) {
        return s
    }
    // Tenta adicionar fechamentos comuns
    for _, suffix := range []string{"}", "\"}", "\"]}", "\"]}}"} {
        candidate := s + suffix
        if json.Valid([]byte(candidate)) {
            return candidate
        }
    }
    return s
}
```

---

## 4. Provider Factory

```go
package provider

import (
    "fmt"
    "os"
    "strings"
)

func NewProvider(cfg ProviderConfig) (Provider, error) {
    // Resolve API key de env var se necessario
    apiKey := cfg.APIKey
    if strings.HasPrefix(apiKey, "${") && strings.HasSuffix(apiKey, "}") {
        envVar := apiKey[2 : len(apiKey)-1]
        apiKey = os.Getenv(envVar)
        if apiKey == "" {
            return nil, fmt.Errorf("env var %s not set for provider %s", envVar, cfg.Name)
        }
    }

    resolved := cfg
    resolved.APIKey = apiKey

    return NewOpenAICompatProvider(resolved), nil
}

// Resolve qual provider usar para um agente especifico
func ResolveProvider(
    agentID string,
    teamConfig TeamDefinition,
    globalConfig GlobalConfig,
) (Provider, error) {
    // 1. Env var override
    if envProvider := os.Getenv("ESCRIBIA_PROVIDER"); envProvider != "" {
        cfg, ok := globalConfig.Providers[envProvider]
        if !ok {
            return nil, fmt.Errorf("provider %s not found in config", envProvider)
        }
        if envModel := os.Getenv("ESCRIBIA_MODEL"); envModel != "" {
            cfg.DefaultModel = envModel
        }
        return NewProvider(cfg)
    }

    // 2. Config do agente no time
    if agent, ok := teamConfig.Agents[agentID]; ok {
        if agent.Provider != "" {
            cfg, ok := globalConfig.Providers[agent.Provider]
            if !ok {
                return nil, fmt.Errorf("provider %s not found", agent.Provider)
            }
            if agent.Model != "" && agent.Model != "inherit" {
                cfg.DefaultModel = agent.Model
            }
            return NewProvider(cfg)
        }
    }

    // 3. Config default do time
    if teamConfig.DefaultProvider != "" {
        cfg, ok := globalConfig.Providers[teamConfig.DefaultProvider]
        if !ok {
            return nil, fmt.Errorf("provider %s not found", teamConfig.DefaultProvider)
        }
        cfg.DefaultModel = teamConfig.DefaultModel
        return NewProvider(cfg)
    }

    // 4. Config global default
    cfg, ok := globalConfig.Providers[globalConfig.DefaultProvider]
    if !ok {
        return nil, fmt.Errorf("default provider %s not found", globalConfig.DefaultProvider)
    }
    return NewProvider(cfg)
}
```

---

## 5. Roteamento de Modelo por Agente

Cada agente pode usar um modelo/provider diferente. Exemplo pratico:

```yaml
# teams/artigo.yaml
default_provider: openrouter
default_model: "anthropic/claude-sonnet-4"

agents:
  coordinator:
    model: "anthropic/claude-sonnet-4"   # Cloud, mais capaz
    provider: openrouter

  researcher:
    model: "google/gemini-2.5-pro"       # Cloud, janela grande de contexto
    provider: openrouter

  writer:
    model: "qwen2.5-72b"                 # Local, rapido para escrita
    provider: studiolm

  editor:
    model: "qwen2.5-72b"                 # Local, rapido para edicoes
    provider: studiolm

  reviewer:
    model: "anthropic/claude-sonnet-4"   # Cloud, mais criterioso para revisao
    provider: openrouter
```

**Logica**: Tarefas que exigem mais raciocinio (coordenacao, revisao) usam modelos cloud. Tarefas de volume (escrita, edicao) usam modelos locais para economia e velocidade.

---

## 6. Fallback e Resiliencia

### 6.1 Fallback de Streaming para Sincrono

```go
func (r *AgentRunner) callModel(ctx context.Context, params StreamParams) (<-chan StreamEvent, error) {
    // Tenta streaming primeiro
    stream, err := r.provider.CreateStream(ctx, params)
    if err == nil {
        return stream, nil
    }

    // Fallback: chamada sincrona
    params.Stream = false
    msg, err := r.provider.CreateMessage(ctx, MessageParams(params))
    if err != nil {
        return nil, err
    }

    // Converte mensagem completa em channel de evento unico
    ch := make(chan StreamEvent, 1)
    ch <- StreamEvent{
        Type:  EventContentDelta,
        Delta: &ContentDelta{Text: msg.Content},
        Done:  true,
    }
    close(ch)
    return ch, nil
}
```

### 6.2 Fallback de Provider

```go
func (r *AgentRunner) callModelWithFallback(ctx context.Context, params StreamParams) (<-chan StreamEvent, error) {
    // Tenta provider principal
    stream, err := r.callModel(ctx, params)
    if err == nil {
        return stream, nil
    }

    // Se falhou e tem fallback configurado
    if r.fallbackProvider != nil {
        log.Printf("Provider %s falhou, tentando fallback %s: %v",
            r.provider.Name(), r.fallbackProvider.Name(), err)
        return r.fallbackProvider.CreateStream(ctx, params)
    }

    return nil, err
}
```

### 6.3 Retry com Backoff

```go
func withRetry(ctx context.Context, maxRetries int, fn func() error) error {
    var lastErr error
    for attempt := 0; attempt <= maxRetries; attempt++ {
        if err := fn(); err != nil {
            lastErr = err

            // Nao retry em erros de contexto (cancelamento)
            if ctx.Err() != nil {
                return err
            }

            // Nao retry em erros 4xx (exceto 429)
            if isClientError(err) && !isRateLimited(err) {
                return err
            }

            // Backoff exponencial
            wait := time.Duration(1<<attempt) * time.Second
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(wait):
                continue
            }
        } else {
            return nil
        }
    }
    return lastErr
}
```

---

## 7. Tracking de Tokens

```go
type UsageTracker struct {
    mu       sync.RWMutex
    sessions map[string]*SessionUsage
}

type SessionUsage struct {
    PromptTokens     int64
    CompletionTokens int64
    TotalTokens      int64
    EstimatedCost    float64 // USD
    ByAgent          map[string]*AgentUsage
    ByProvider       map[string]*ProviderUsage
}

func (t *UsageTracker) Record(sessionID, agentID, providerName string, usage Usage) {
    t.mu.Lock()
    defer t.mu.Unlock()

    session, ok := t.sessions[sessionID]
    if !ok {
        session = &SessionUsage{
            ByAgent:    make(map[string]*AgentUsage),
            ByProvider: make(map[string]*ProviderUsage),
        }
        t.sessions[sessionID] = session
    }

    session.PromptTokens += int64(usage.PromptTokens)
    session.CompletionTokens += int64(usage.CompletionTokens)
    session.TotalTokens += int64(usage.TotalTokens)
    // ... atualiza por agente e por provider
}
```

O comando `/tokens` mostra:

```
╭─ Uso de tokens ────────────────────────────╮
│                                             │
│  Sessao: "Testes em Microservicos"          │
│                                             │
│  Total: 45.2k tokens (~$0.18)              │
│                                             │
│  Por agente:                                │
│    coordinator:  8.1k  (18%)               │
│    researcher:  12.4k  (27%)               │
│    writer:      18.3k  (40%)  [local]      │
│    editor:       4.1k  (9%)   [local]      │
│    reviewer:     2.3k  (5%)                │
│                                             │
│  Por provider:                              │
│    OpenRouter:  22.8k  (~$0.18)            │
│    Studio LM:   22.4k  (gratis)            │
│                                             │
╰─────────────────────────────────────────────╯
```
