# EscribIA — Roadmap de Desenvolvimento

> Fases de implementacao com milestones, criterios de aceitacao e estimativas.

---

## Visao Geral das Fases

```
Fase 1: Fundacao          [~2 semanas]  → "Hello World" com LLM no terminal
Fase 2: Ferramentas       [~1 semana]   → Agente le/escreve no vault
Fase 3: Times             [~2 semanas]  → Times com multiplos agentes
Fase 4: TUI Rica          [~2 semanas]  → Interface completa com bubbletea
Fase 5: Persistencia      [~1 semana]   → Sessoes retomáveis
Fase 6: Compactacao       [~1 semana]   → Conversas longas sem estourar contexto
Fase 7: Polish            [~1 semana]   → Exportacao, /review, qualidade
```

**Total estimado: ~10 semanas** (considerando que voce esta aprendendo Go simultaneamente).

---

## Fase 1 — Fundacao (~2 semanas)

### Objetivo
Ter um loop basico funcionando: usuario digita → LLM responde via streaming no terminal.

### Tarefas

1. **Inicializar projeto Go**
   - `go mod init`
   - Estrutura de diretorios basica
   - Makefile

2. **Implementar Provider OpenAI-compatible**
   - `internal/provider/provider.go` — Interface
   - `internal/provider/openai_compat.go` — Implementacao HTTP + SSE
   - `internal/provider/stream_consumer.go` — Parser de SSE stream
   - `internal/provider/types.go` — Tipos (ChatMessage, StreamEvent, Usage)
   - Testar com OpenRouter E Studio LM

3. **Implementar Query Loop basico**
   - `internal/engine/query.go` — Loop com channels
   - `internal/engine/stream.go` — Consumo de stream e yield via channel
   - Sem tools por enquanto — apenas texto ida e volta

4. **CLI minimo**
   - `cmd/escribia/main.go` — Readline basico (sem bubbletea ainda)
   - Le input do usuario, chama query loop, imprime resposta streamed
   - Funciona como prova de conceito

5. **Config basico**
   - `internal/app/config.go` — Carrega `config.yaml`
   - Resolve provider por config + env vars

### Criterio de Aceitacao
- [x] `escribia` inicia e conecta ao OpenRouter
- [x] `escribia` conecta ao Studio LM (local)
- [x] Usuario digita mensagem → LLM responde com streaming visivel no terminal
- [x] Troca de provider via config ou env var funciona

---

## Fase 2 — Ferramentas (~1 semana)

### Objetivo
Agente consegue ler e escrever arquivos no vault do Obsidian via tool calling.

### Tarefas

1. **Interface e registry de tools**
   - `internal/tools/tool.go` — Interface Tool, ToolRegistry
   - Builder pattern para defaults seguros

2. **Implementar tools core**
   - `FileRead` — Le conteudo de .md
   - `FileWrite` — Cria/sobrescreve .md
   - `FileEdit` — Edita secao especifica (por linha ou por header)
   - `ListFiles` — Lista arquivos do vault
   - `AskUser` — Solicita input (interrompe o loop, pede input, retorna)

3. **Tool calling no query loop**
   - Enviar schemas de tools na request
   - Detectar `tool_calls` na resposta
   - Executar tool → retornar `tool` message → proximo turno
   - Acumulacao de tool calls parciais no stream

4. **Orquestracao de concorrencia**
   - `internal/tools/orchestrator.go`
   - Tools read-only (FileRead, ListFiles) rodam em goroutines paralelas
   - Tools de escrita (FileWrite, FileEdit) rodam serialmente

5. **Vault como sandbox**
   - `internal/vault/vault.go` — Todas operacoes restritas ao vault path
   - Validacao de path traversal

### Criterio de Aceitacao
- [x] Agente recebe instrucao → usa FileWrite para criar .md no vault
- [x] Agente le arquivo existente via FileRead
- [x] Agente edita secao de arquivo via FileEdit
- [x] AskUser interrompe o loop e pede input ao usuario
- [x] Path traversal bloqueado (agente nao pode sair do vault)

---

## Fase 3 — Times (~2 semanas)

### Objetivo
Sistema de times com multiplos agentes, fases de trabalho e comunicacao entre agentes.

### Tarefas

1. **Definicao e carregamento de times**
   - `internal/team/definition.go` — Tipos TeamDefinition, AgentDefinition
   - `internal/team/loader.go` — Carrega YAML, merge defaults + overrides
   - Embedded defaults via `go:embed`

2. **YAMLs dos 4 times**
   - `configs/teams/relatorio.yaml`
   - `configs/teams/roteiro.yaml`
   - `configs/teams/artigo.yaml`
   - `configs/teams/academico.yaml`

3. **TeamOrchestrator**
   - `internal/team/orchestrator.go` — Gerencia fases e roteamento
   - `internal/team/phase.go` — Maquina de estados (contextualizing → templating → writing → reviewing)
   - `internal/team/router.go` — Roteamento de mensagem → agente correto

4. **AgentRunner**
   - `internal/agent/runner.go` — Executa um agente com context.Context isolado
   - `internal/agent/context.go` — WithAgentContext / GetAgentContext
   - Cada agente tem seu proprio historico de mensagens + system prompt

5. **DelegateAgent tool**
   - `internal/tools/delegate_agent.go`
   - Coordinator delega para researcher/writer/etc.
   - Resultado do agente delegado retorna como tool_result

6. **Roteamento de provider por agente**
   - `internal/provider/factory.go` — ResolveProvider por agentID

7. **Geracao de template por time**
   - `internal/vault/template.go` — Templates de documento por tipo
   - `internal/prompt/templates.go` — Prompts de contextualizacao por time

8. **Contexto compartilhado via vault**
   - `context.yaml` gerado na fase de contextualizacao
   - Notas de pesquisa em `.escribia/notas/`

### Criterio de Aceitacao
- [x] Selecionar time → coordinator faz perguntas de contextualizacao
- [x] Apos contextualizacao → template gerado no vault
- [x] Writer escreve no documento principal
- [x] Coordinator delega para researcher/writer/reviewer
- [x] Cada agente usa o model/provider configurado no YAML
- [x] Troca de fase funciona (manual e automatica)

---

## Fase 4 — TUI Rica (~2 semanas)

### Objetivo
Substituir o readline basico por uma TUI completa com bubbletea.

### Tarefas

1. **Modelo principal bubbletea**
   - `internal/tui/tui.go` — Model com estados (selecting_team, managing_session, chatting)

2. **Tela de selecao de time**
   - `internal/tui/views/team_selector.go`
   - Lista com icones, descricoes, navegacao por setas

3. **Tela de sessoes**
   - `internal/tui/views/session_manager.go`
   - Listar sessoes, criar nova, deletar

4. **Tela de chat**
   - `internal/tui/views/chat.go`
   - Viewport scrollavel com mensagens renderizadas
   - Input box na base
   - Streaming visivel em tempo real (caractere por caractere)

5. **Barra de status**
   - `internal/tui/components/status_bar.go`
   - Provider ativo, modelo, tokens usados, fase atual, agente ativo

6. **Slash commands**
   - `internal/tui/views/command_palette.go`
   - Autocomplete de comandos apos digitar `/`
   - `internal/commands/registry.go` — Registry de handlers

7. **Estilos e tema**
   - `internal/tui/styles/theme.go`
   - Cores por agente, formatacao de markdown no terminal

### Criterio de Aceitacao
- [x] Fluxo completo funciona na TUI (selecionar time → conversar → slash commands)
- [x] Streaming renderiza em tempo real no viewport
- [x] Slash commands funcionam com autocomplete
- [x] Status bar mostra info relevante
- [x] Ctrl+C sai graciosamente

---

## Fase 5 — Persistencia (~1 semana)

### Objetivo
Sessoes podem ser salvas e retomadas.

### Tarefas

1. **Persistencia JSONL**
   - `internal/session/storage.go` — Append de mensagens, leitura de sessao
   - `internal/session/types.go` — PersistedMessage com UUID, ParentUUID

2. **Retomada de sessao**
   - `internal/session/resume.go` — Carrega JSONL, reconstroi conversa
   - Carrega context.yaml e session-memory.md do vault

3. **Auto-save**
   - Salvar a cada mensagem (append-only, sem risco de perda)
   - Graceful shutdown salva estado final

4. **Listagem e gestao de sessoes**
   - Listar sessoes com metadata (titulo, data, time, fase)
   - Deletar sessoes antigas

### Criterio de Aceitacao
- [x] Fechar e reabrir o EscribIA → sessao retomada exatamente onde parou
- [x] Conversa inteira preservada
- [x] Fase e contexto restaurados
- [x] /sync automatico na retomada detecta mudancas no vault

---

## Fase 6 — Compactacao e Memoria (~1 semana)

### Objetivo
Conversas longas nao estourem o limite de contexto.

### Tarefas

1. **Token counting**
   - `internal/engine/tokens.go` — Estimativa de tokens por mensagem
   - Usar contagem real da API (Usage) + estimativa para mensagens novas

2. **Auto-compact**
   - `internal/engine/compact.go` — Compactacao quando proximo do limite
   - Forked summarizer: chama LLM com prompt de sumarizacao
   - Mantem mensagens recentes + sumario das anteriores

3. **Session memory**
   - `internal/session/memory.go` — Extracao periodica de memoria
   - Salva em `vault/.escribia/session-memory.md`
   - Visivel e editavel pelo usuario no Obsidian

4. **Comando /compact**
   - Forca compactacao manual

### Criterio de Aceitacao
- [x] Conversa com 50+ turnos nao causa erro de contexto
- [x] Auto-compact dispara antes de atingir limite
- [x] Session memory reflete estado atual da conversa
- [x] /compact manual funciona

---

## Fase 7 — Polish (~1 semana)

### Objetivo
Funcionalidades de qualidade de vida e polimento.

### Tarefas

1. **/sync robusto**
   - Diff por secao (nao apenas por linha)
   - Notificacao XML para agentes

2. **/review completo**
   - Revisao por secao, por tipo (gramatica, tom, estrutura)
   - Checklist salvo no vault

3. **/export**
   - Versao limpa (sem comentarios de agentes)
   - Metadata frontmatter opcional
   - Export para PDF via pandoc (se disponivel)

4. **WebSearch tool**
   - Pesquisa basica na web para o researcher
   - Pode usar API do DuckDuckGo ou similar

5. **Tratamento de erros**
   - Mensagens de erro claras na TUI
   - Fallback gracioso quando provider falha

6. **Documentacao**
   - README com instrucoes de instalacao
   - `--help` com descricao de comandos

### Criterio de Aceitacao
- [x] Fluxo completo end-to-end funciona sem erros
- [x] /sync detecta e reporta mudancas corretamente
- [x] /review produz feedback acionavel
- [x] /export gera documento limpo
- [x] Erros de provider nao crasham a aplicacao

---

## Futuro (pos-v1)

| Feature | Descricao |
|---|---|
| **Novos times** | Poesia, e-mail marketing, documentacao tecnica, etc. |
| **MCP client** | Integrar com servidores MCP para tools externas |
| **Plugins** | Sistema de plugins para tools e agentes customizados |
| **Multi-documento** | Trabalhar em varios documentos simultaneamente |
| **Swarm mode** | Multiplos agentes trabalhando em paralelo real (como no OpenClaude) |
| **Git integration** | Versionamento automatico dos documentos |
| **Metricas** | Dashboard de produtividade (palavras/dia, tempo por fase, etc.) |
| **Templates customizados** | Usuario cria seus proprios templates de documento |
| **Modo headless** | API/CLI sem TUI para integracao com scripts |
| **i18n** | Suporte a ingles e outros idiomas na interface |
