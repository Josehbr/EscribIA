# EscribIA — TODO

> Marcos macro de desenvolvimento com referencias para a documentacao detalhada.
> Marque com `[x]` conforme completar cada item.

---

## Marco 0: Setup do Projeto ✅
> **Objetivo**: Repositorio pronto para desenvolvimento.

- [x] Inicializar repositorio Git
- [x] `go mod init github.com/jose/escribia`
- [x] Criar estrutura de diretorios conforme `PROJECT_STRUCTURE.md` §1
- [x] Criar `Makefile` com targets `build`, `run`, `test` — ver `PROJECT_STRUCTURE.md` §5.1
- [x] Instalar dependencias: `bubbletea`, `lipgloss`, `bubbles`, `yaml.v3`, `uuid` — ver `PROJECT_STRUCTURE.md` §2
- [x] Criar `configs/config.example.yaml` com template de configuracao — ver `PROVIDERS.md` §2.1
- [x] Go local em `.tools/go/` (sem necessidade de Go instalado globalmente)

**Ref**: [PROJECT_STRUCTURE.md §1-5](docs/PROJECT_STRUCTURE.md) | [DEVELOPMENT_ROADMAP.md Fase 1](docs/DEVELOPMENT_ROADMAP.md)

---

## Marco 1: Provider Shim + Streaming ✅
> **Objetivo**: Chamar LLM (OpenRouter ou Studio LM) e receber resposta via streaming.

- [x] Definir interface `Provider` (`CreateStream`, `CreateMessage`, `Name`, `Model`) — ver `ARCHITECTURE.md` §3.4
- [x] Implementar `OpenAICompatProvider` com HTTP POST + SSE — ver `PROVIDERS.md` §3.2
- [x] Implementar consumer de SSE stream com parser de `data:` lines — ver `ARCHITECTURE.md` §5.2
- [x] Implementar idle watchdog (timeout 90s sem chunk) — ver `ARCHITECTURE.md` §5.3
- [x] Implementar acumulacao de tool calls parciais no stream — ver `PROVIDERS.md` §3.4
- [x] Implementar `repairJSON()` para JSON truncado — ver `PROVIDERS.md` §3.4
- [x] Implementar `Provider Factory` com resolucao por config/env — ver `PROVIDERS.md` §4
- [x] CLI minimo para testar o provider (Hello World com LLM)
- [ ] Testar conexao com OpenRouter (cloud) — aguardando API key
- [ ] Testar conexao com Studio LM (local) — aguardando servidor local

**Ref**: [PROVIDERS.md §3-4](docs/PROVIDERS.md) | [ARCHITECTURE.md §3.4, §5](docs/ARCHITECTURE.md)

---

## Marco 2: Query Loop ✅
> **Objetivo**: Loop funcional — usuario envia mensagem, LLM responde, repete.

- [x] Consumo de stream e yield via channel — ver `ARCHITECTURE.md` §5.1
- [x] CLI minimo com readline (sem bubbletea ainda) para testar o loop
- [x] Validar: usuario digita → resposta streamed aparece no terminal (quando provider disponivel)
- [x] Extrair `QueryLoop` para `internal/engine/query.go` como goroutine reutilizavel — ver `ARCHITECTURE.md` §2.2
- [x] Implementar fallback sincrono quando streaming falha — ver `PROVIDERS.md` §6.1 (`QueryWithRetry`)
- [x] Implementar retry com backoff exponencial — ver `PROVIDERS.md` §6.3 (`internal/engine/retry.go`)

**Ref**: [ARCHITECTURE.md §2.2, §5](docs/ARCHITECTURE.md) | [DEVELOPMENT_ROADMAP.md Fase 1.3-1.4](docs/DEVELOPMENT_ROADMAP.md)

---

## Marco 3: Sistema de Ferramentas (Tools) ✅
> **Objetivo**: Agente consegue invocar tools (ler/escrever arquivos no vault).

- [x] Definir interface `Tool` (`Name`, `Description`, `InputSchema`, `Execute`, `IsConcurrencySafe`, `IsReadOnly`) — ver `ARCHITECTURE.md` §3.5
- [x] Implementar `ToolRegistry` para registro e lookup de tools
- [x] Implementar `FileRead` — le .md do vault
- [x] Implementar `FileWrite` — cria/sobrescreve .md no vault
- [x] Implementar `FileEdit` — edita secao especifica de .md
- [x] Implementar `ListFiles` — lista arquivos do vault
- [x] Implementar `AskUser` — solicita input do usuario (interrompe loop)
- [x] Integrar tool calling no query loop: enviar schemas → detectar `tool_calls` → executar → retornar `tool` message
- [x] Implementar orquestracao de concorrencia: read-only em paralelo, escrita serial — ver `ARCHITECTURE.md` §3.5
- [x] Implementar `vault.go` com sandbox de paths (bloquear path traversal) — ver `ARCHITECTURE.md` §7

**Ref**: [ARCHITECTURE.md §3.5, §7](docs/ARCHITECTURE.md) | [DEVELOPMENT_ROADMAP.md Fase 2](docs/DEVELOPMENT_ROADMAP.md)

---

## Marco 4: Configuracao YAML + Carregamento de Times ✅
> **Objetivo**: Carregar definicoes de times a partir de YAML (defaults embarcados + overrides).

- [x] Definir structs `TeamDefinition`, `AgentDefinition`, `PhaseDefinition` — ver `TEAMS.md` §3.1
- [x] Implementar carregamento de `~/.config/escribia/config.yaml` — ver `PROJECT_STRUCTURE.md` §4.2
- [x] Embarcar YAMLs default dos 4 times via `go:embed` — ver `PROJECT_STRUCTURE.md` §4.3
- [x] Implementar merge de config: embedded ← user override ← project override — ver `TEAMS.md` §3.3
- [x] Criar YAML: `configs/teams/relatorio.yaml` — ver `TEAMS.md` §2.1
- [x] Criar YAML: `configs/teams/roteiro.yaml` — ver `TEAMS.md` §2.2
- [x] Criar YAML: `configs/teams/artigo.yaml` — ver `TEAMS.md` §2.3, §3.1
- [x] Criar YAML: `configs/teams/academico.yaml` — ver `TEAMS.md` §2.4

**Pendente:**
- [ ] Substituicao de variaveis nos prompts (`{vault_path}`, etc.) — ver `TEAMS.md` §3.2
- [ ] Hierarquia de resolucao de provider por agente — ver `PROVIDERS.md` §2.3

**Ref**: [TEAMS.md §2-3](docs/TEAMS.md) | [PROVIDERS.md §2](docs/PROVIDERS.md) | [PROJECT_STRUCTURE.md §4](docs/PROJECT_STRUCTURE.md)

---

## Marco 5: Orquestracao de Times e Agentes
> **Objetivo**: Times funcionais com multiplos agentes, fases e delegacao.

- [ ] Implementar `TeamOrchestrator` — gerencia fases e roteia mensagens — ver `ARCHITECTURE.md` §3.2
- [ ] Implementar maquina de estados de fases (`PhaseContextualizing` → `PhaseTemplating` → `PhaseWriting` → `PhaseReviewing`) — ver `ARCHITECTURE.md` §3.2
- [ ] Implementar `AgentRunner` — executa agente com `context.Context` isolado — ver `ARCHITECTURE.md` §3.3
- [ ] Implementar `WithAgentContext` / `GetAgentContext` via `context.Context` — ver `ARCHITECTURE.md` §2.3
- [ ] Implementar roteamento automatico de mensagem → agente correto — ver `WORKFLOW.md` §5.2
- [ ] Implementar `DelegateAgent` tool — coordinator delega para outros agentes — ver `TEAMS.md` §6.1
- [ ] Implementar geracao de perguntas iniciais por time — ver `TEAMS.md` §4
- [ ] Implementar geracao de template de documento no vault — ver `TEAMS.md` §5
- [ ] Implementar `context.yaml` — contexto estruturado gerado na contextualizacao — ver `TEAMS.md` §6.3
- [ ] Implementar notas compartilhadas em `.escribia/notas/` — ver `TEAMS.md` §6.2
- [ ] Validar fluxo completo: selecionar time → perguntas → template → escrita → revisao

**Ref**: [ARCHITECTURE.md §3.2-3.3](docs/ARCHITECTURE.md) | [TEAMS.md §4-6](docs/TEAMS.md) | [WORKFLOW.md §2, §5](docs/WORKFLOW.md)

---

## Marco 6: TUI com Bubbletea
> **Objetivo**: Interface de terminal rica substituindo o readline basico.

- [ ] Implementar modelo principal `tui.go` com estados (`selecting_team`, `managing_session`, `chatting`)
- [ ] Implementar tela `TeamSelector` — lista de times com navegacao por setas — ver `WORKFLOW.md` §2 Passo 1
- [ ] Implementar tela `SessionManager` — listar/criar/deletar sessoes — ver `WORKFLOW.md` §2 Passo 2
- [ ] Implementar tela `ChatView` — viewport scrollavel + input box + streaming em tempo real — ver `WORKFLOW.md` §2 Passo 5
- [ ] Implementar `StatusBar` — provider, modelo, tokens, fase, agente ativo — ver `ARCHITECTURE.md` §3.1
- [ ] Implementar `CommandPalette` — autocomplete de slash commands apos `/` — ver `WORKFLOW.md` §3
- [ ] Implementar estilos e tema (cores por agente, markdown no terminal) — ver `ARCHITECTURE.md` §3.1
- [ ] Integrar TUI com `TeamOrchestrator` e `AgentRunner`
- [ ] Validar: Ctrl+C sai graciosamente, streaming renderiza em tempo real

**Ref**: [ARCHITECTURE.md §3.1](docs/ARCHITECTURE.md) | [WORKFLOW.md §2-3](docs/WORKFLOW.md) | [DEVELOPMENT_ROADMAP.md Fase 4](docs/DEVELOPMENT_ROADMAP.md)

---

## Marco 7: Slash Commands
> **Objetivo**: Todos os comandos do usuario funcionais.

- [ ] Implementar registry de slash commands — ver `WORKFLOW.md` §3
- [ ] `/sync` — le vault, calcula diff, injeta contexto nos agentes — ver `WORKFLOW.md` §4
- [ ] `/diff` — mostra diff desde ultima sincronizacao — ver `WORKFLOW.md` §3.1
- [ ] `/review` — revisao completa ou por secao — ver `WORKFLOW.md` §3.2
- [ ] `/team` — mostra agentes e status do time — ver `WORKFLOW.md` §3.3
- [ ] `/switch {agente}` — forca conversa com agente especifico — ver `WORKFLOW.md` §5.3
- [ ] `/phase` / `/phase next` / `/phase back` — navegacao de fases — ver `WORKFLOW.md` §3.3
- [ ] `/context` — mostra resumo do `context.yaml` — ver `WORKFLOW.md` §3.5
- [ ] `/tokens` — mostra uso de tokens (total, por agente, por provider) — ver `PROVIDERS.md` §7
- [ ] `/provider` / `/provider switch` — alterna provider — ver `WORKFLOW.md` §3.6
- [ ] `/model {nome}` — troca modelo ativo — ver `WORKFLOW.md` §3.6
- [ ] `/save` — forca salvamento — ver `WORKFLOW.md` §3.4
- [ ] `/sessions` / `/resume {id}` — listar e retomar sessoes — ver `WORKFLOW.md` §3.4
- [ ] `/help` — lista todos os comandos — ver `WORKFLOW.md` §3.7
- [ ] `/clear` — limpa tela mantendo sessao — ver `WORKFLOW.md` §3.7
- [ ] `/vault` — mostra path e arquivos do vault — ver `WORKFLOW.md` §3.7

**Ref**: [WORKFLOW.md §3-4](docs/WORKFLOW.md)

---

## Marco 8: Persistencia e Retomada de Sessao
> **Objetivo**: Fechar o EscribIA e retomar exatamente de onde parou.

- [ ] Implementar `SessionStorage` — append-only JSONL com UUID/ParentUUID — ver `ARCHITECTURE.md` §3.6
- [ ] Implementar auto-save (salvar a cada mensagem) — ver `DEVELOPMENT_ROADMAP.md` Fase 5
- [ ] Implementar carregamento de sessao a partir de JSONL — ver `WORKFLOW.md` §7.2
- [ ] Restaurar fase, contexto e estado dos agentes na retomada
- [ ] Implementar `/sync` automatico na retomada (detectar mudancas no vault) — ver `WORKFLOW.md` §7.2
- [ ] Implementar tela de resumo na retomada (progresso por fase, mudancas no vault) — ver `WORKFLOW.md` §7.3
- [ ] Implementar graceful shutdown (salvar estado final no Ctrl+C)
- [ ] Implementar listagem de sessoes com metadata (titulo, data, time, fase)
- [ ] Implementar delecao de sessoes antigas

**Ref**: [ARCHITECTURE.md §3.6](docs/ARCHITECTURE.md) | [WORKFLOW.md §7](docs/WORKFLOW.md) | [DEVELOPMENT_ROADMAP.md Fase 5](docs/DEVELOPMENT_ROADMAP.md)

---

## Marco 9: Compactacao e Memoria
> **Objetivo**: Conversas longas nao estouram o limite de contexto do modelo.

- [ ] Implementar estimativa de tokens por mensagem (contagem real da API + estimativa) — ver `ARCHITECTURE.md` §6.1
- [ ] Implementar auto-compact quando proximo de 80% do limite — ver `ARCHITECTURE.md` §6.1
- [ ] Implementar forked summarizer (chama LLM com prompt de sumarizacao) — ver `ARCHITECTURE_REPLICABLE.md` §7.2
- [ ] Implementar session memory — extracao periodica para `vault/.escribia/session-memory.md` — ver `ARCHITECTURE.md` §6.2
- [ ] Implementar `/compact` — compactacao manual — ver `WORKFLOW.md` §3.5
- [ ] Implementar `/memory` — mostra memoria atual da sessao — ver `WORKFLOW.md` §3.5
- [ ] Validar: conversa com 50+ turnos funciona sem erro de contexto

**Ref**: [ARCHITECTURE.md §6](docs/ARCHITECTURE.md) | [ARCHITECTURE_REPLICABLE.md §7](../ARCHITECTURE_REPLICABLE.md) | [DEVELOPMENT_ROADMAP.md Fase 6](docs/DEVELOPMENT_ROADMAP.md)

---

## Marco 10: Exportacao e Polimento
> **Objetivo**: Versao final limpa, revisao robusta, tratamento de erros.

- [ ] Implementar `/export` — gera versao limpa (remove comentarios de agentes, metadata) — ver `WORKFLOW.md` §2 Passo 7
- [ ] Implementar `/export pdf` via pandoc (se disponivel)
- [ ] Implementar `/review` robusto — por secao, por tipo (gramatica, tom, estrutura) — ver `WORKFLOW.md` §3.2
- [ ] Implementar checklist de revisao salvo no vault — ver `TEAMS.md` §3.1 (reviewer agent)
- [ ] Implementar `WebSearch` tool para o researcher — ver `ARCHITECTURE.md` §3.5
- [ ] Implementar mensagens de erro claras na TUI (provider falhou, vault inacessivel, etc.)
- [ ] Implementar fallback de provider (cloud falha → tenta local) — ver `PROVIDERS.md` §6.2
- [ ] Testar fluxo completo end-to-end: selecionar time → perguntas → template → escrita no Obs → /sync → revisao → /export
- [ ] Verificar que erros de provider nao crasham a aplicacao

**Ref**: [WORKFLOW.md §2-3](docs/WORKFLOW.md) | [PROVIDERS.md §6](docs/PROVIDERS.md) | [DEVELOPMENT_ROADMAP.md Fase 7](docs/DEVELOPMENT_ROADMAP.md)

---

## Marco 11: First Run Experience
> **Objetivo**: Primeira execucao guia o usuario pela configuracao.

- [ ] Detectar primeira execucao (sem `~/.config/escribia/`) — ver `PROJECT_STRUCTURE.md` §5.2
- [ ] Criar diretorios de config automaticamente
- [ ] Gerar `config.yaml` a partir do template embedded
- [ ] Guiar usuario para configurar `OPENROUTER_API_KEY`
- [ ] Testar conexao com providers configurados
- [ ] Mostrar mensagem de boas-vindas e abrir TUI

**Ref**: [PROJECT_STRUCTURE.md §5.2](docs/PROJECT_STRUCTURE.md)

---

## Indice de Referencia Rapida

| Doc | Conteudo |
|---|---|
| [ARCHITECTURE.md](docs/ARCHITECTURE.md) | Camadas do sistema, patterns Go, diagramas, streaming, compactacao |
| [TEAMS.md](docs/TEAMS.md) | Definicao dos 4 times, agentes, YAML de config, templates, comunicacao |
| [WORKFLOW.md](docs/WORKFLOW.md) | Fluxo passo a passo, slash commands, /sync, retomada de sessao |
| [PROVIDERS.md](docs/PROVIDERS.md) | Shim OpenAI-compatible, config, roteamento, fallback, tokens |
| [PROJECT_STRUCTURE.md](docs/PROJECT_STRUCTURE.md) | Estrutura de diretorios Go, dependencias, build, first run |
| [DEVELOPMENT_ROADMAP.md](docs/DEVELOPMENT_ROADMAP.md) | 7 fases detalhadas com tarefas e criterios de aceitacao |
| [ARCHITECTURE_REPLICABLE.md](../ARCHITECTURE_REPLICABLE.md) | Arquitetura original do OpenClaude (referencia base) |
