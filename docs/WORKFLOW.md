# EscribIA — Fluxo de Trabalho

> Fluxo completo de uso: terminal + Obsidian, comandos disponiveis e ciclo de escrita.

---

## 1. Visao Geral do Fluxo

```
┌─ Terminal (TUI) ──────────────────────────────────┐
│                                                    │
│  1. Selecionar time                                │
│  2. Criar/retomar sessao                           │
│  3. Responder perguntas de contextualizacao         │
│  4. Agentes geram template → salvo no vault        │
│  5. Conversar: pedir, revisar, expandir, corrigir  │
│  6. /sync para sincronizar edicoes do Obsidian     │
│  7. /review para revisao completa                  │
│  8. /export para versao final                      │
│                                                    │
└────────────────────────────────────────────────────┘
         ▲                              │
         │ /sync (le mudancas)          │ agentes escrevem .md
         │                              ▼
┌─ Obsidian (Vault) ────────────────────────────────┐
│                                                    │
│  projeto/                                          │
│  ├── artigo.md          ← documento principal      │
│  ├── .escribia/                                    │
│  │   ├── context.yaml   ← contexto estruturado    │
│  │   ├── notas/                                    │
│  │   │   ├── pesquisa.md                           │
│  │   │   └── revisao-checklist.md                  │
│  │   ├── session-memory.md                         │
│  │   └── teams/         ← override de config       │
│  └── assets/            ← imagens, dados           │
│                                                    │
└────────────────────────────────────────────────────┘
```

---

## 2. Fluxo Detalhado Passo a Passo

### Passo 1 — Iniciar o EscribIA

```bash
$ escribia
```

A TUI abre com a tela de selecao de time:

```
╭─ EscribIA ──────────────────────────────────╮
│                                              │
│  Selecione o time:                           │
│                                              │
│  > 📊 Relatorio Tecnico                     │
│    🎬 Roteiro (Video/Audio)                  │
│    📝 Artigo / Blog Post                     │
│    🎓 Texto Academico                        │
│                                              │
│  ↑↓ navegar  enter selecionar  q sair        │
╰──────────────────────────────────────────────╯
```

### Passo 2 — Selecionar/Criar Sessao

Apos selecionar o time:

```
╭─ EscribIA > Artigo / Blog Post ─────────────╮
│                                              │
│  Sessoes:                                    │
│                                              │
│  > + Nova sessao                             │
│    📄 "Testes em Microservicos" (25/04/2026) │
│    📄 "Guia de Docker Compose" (20/04/2026)  │
│                                              │
│  ↑↓ navegar  enter selecionar  d deletar     │
╰──────────────────────────────────────────────╯
```

Ao criar nova sessao, pede:
- **Nome do projeto**: "Testes em Microservicos"
- **Vault path**: `~/meu-vault/artigos/testes-microservicos`

O EscribIA cria a estrutura no vault:

```
testes-microservicos/
├── artigo.md              ← vazio por enquanto
└── .escribia/
    ├── context.yaml       ← vazio
    ├── notas/
    └── session-memory.md
```

### Passo 3 — Contextualizacao

O coordinator comeca com as perguntas iniciais:

```
╭─ EscribIA > Artigo > Testes em Microservicos ────────────╮
│                                                           │
│  🤖 Coordenador:                                         │
│  Vou te fazer algumas perguntas para entender melhor      │
│  o artigo que voce quer escrever:                         │
│                                                           │
│  1. Qual o publico-alvo? (juniores, plenos, seniors?)     │
│  2. Qual o tom? (tecnico formal, conversacional, tutorial)│
│  3. Qual o objetivo? (educar, documentar, promover)       │
│  4. Tamanho estimado? (500, 1000, 2000+ palavras)         │
│  5. Vai publicar onde? (blog, Medium, dev.to)             │
│                                                           │
│  ────────────────────────────────────────────────         │
│  Provider: OpenRouter (claude-sonnet)  Tokens: 1.2k       │
│  > _                                                      │
╰───────────────────────────────────────────────────────────╯
```

O usuario responde. O coordinator pode fazer perguntas de follow-up. Quando tiver contexto suficiente, salva o `context.yaml` e avanca para a proxima fase.

### Passo 4 — Geracao de Template

O coordinator (ou um architect agent) gera o template:

```
🤖 Coordenador:
Perfeito! Com base no que voce me disse, gerei o seguinte outline:

Arquivo: artigo.md (salvo no vault)

# Como Implementar Testes Automatizados em Microservicos
## Introducao
## 1. Por que Testar Microservicos e Diferente
## 2. Tipos de Teste
### 2.1 Testes Unitarios
### 2.2 Testes de Integracao
### 2.3 Testes End-to-End
## 3. Estrategia de Test Doubles
## 4. Pipeline CI/CD com Testes
## Conclusao

Abra o Obsidian para ver o template completo.
Quando estiver pronto, me diga para avancar para a pesquisa.
```

### Passo 5 — Ciclo Interativo (Escrita + Edicao)

A partir daqui, o fluxo e livre e interativo:

**No terminal:**
```
> pode comecar a escrever a introducao

🤖 Escritor:
Escrevi a introducao em artigo.md. Abra no Obsidian para revisar.

> /sync
Sincronizando... Detectei mudancas em artigo.md (3 linhas alteradas).

> ajusta o tom, ficou muito formal. quero algo mais conversacional

🤖 Editor:
Ajustado! Mudei o tom da introducao para mais conversacional.
Veja as alteracoes no Obsidian.

> /review secao 2
🤖 Revisor:
Revisao da secao "Tipos de Teste":
✅ Conteudo tecnico correto
⚠️ Falta exemplo pratico em 2.2
⚠️ Secao 2.3 esta curta demais
Sugestao: adicionar um snippet de codigo em cada subsecao.
```

**No Obsidian (simultaneamente):**
- O usuario ve o arquivo sendo atualizado em tempo real
- Pode editar diretamente (corrigir frases, adicionar notas, reorganizar)
- Ao voltar pro terminal, usa `/sync` para que os agentes vejam as mudancas

### Passo 6 — Revisao Final

```
> /review

🤖 Revisor:
Revisao completa do artigo:

Checklist:
✅ Introducao com hook claro
✅ Todos os topicos do outline cobertos
✅ Tom conversacional consistente
⚠️ Secao 3 sem exemplo de codigo
✅ Conclusao com CTA
✅ ~2100 palavras (dentro do alvo)
❌ Faltam links de referencia

Salvei o checklist em notas/revisao-checklist.md
```

### Passo 7 — Exportacao

```
> /export

Exportando versao final...
✅ artigo-final.md salvo no vault
✅ Metadados limpos (comentarios de agentes removidos)
✅ Formatacao verificada
```

---

## 3. Slash Commands

### 3.1 Comandos de Sincronizacao

| Comando | Descricao |
|---|---|
| `/sync` | Le arquivos do vault e atualiza contexto dos agentes |
| `/sync artigo.md` | Sincroniza arquivo especifico |
| `/diff` | Mostra diff desde a ultima sincronizacao |

### 3.2 Comandos de Revisao

| Comando | Descricao |
|---|---|
| `/review` | Revisao completa do documento principal |
| `/review secao N` | Revisao de uma secao especifica |
| `/review gramatica` | Foco em gramatica e ortografia |
| `/review tom` | Foco em consistencia de tom |
| `/review estrutura` | Foco em estrutura e fluxo |

### 3.3 Comandos de Time

| Comando | Descricao |
|---|---|
| `/team` | Mostra agentes do time atual e status |
| `/team status` | Status detalhado de cada agente |
| `/switch {agente}` | Forca conversa com agente especifico |
| `/phase` | Mostra fase atual e historico |
| `/phase next` | Avanca para proxima fase manualmente |
| `/phase back` | Volta para fase anterior |

### 3.4 Comandos de Sessao

| Comando | Descricao |
|---|---|
| `/save` | Forca salvamento da sessao |
| `/sessions` | Lista sessoes salvas |
| `/resume {id}` | Retoma sessao anterior |
| `/export` | Gera versao final limpa |
| `/export pdf` | Gera PDF (se pandoc disponivel) |

### 3.5 Comandos de Contexto

| Comando | Descricao |
|---|---|
| `/context` | Mostra contexto atual (resumo do context.yaml) |
| `/context edit` | Abre context.yaml para edicao |
| `/memory` | Mostra memoria da sessao |
| `/compact` | Forca compactacao da conversa |
| `/tokens` | Mostra uso de tokens atual |

### 3.6 Comandos de Provider

| Comando | Descricao |
|---|---|
| `/provider` | Mostra provider e modelo ativos |
| `/provider switch` | Alterna entre OpenRouter e Studio LM |
| `/model {nome}` | Troca modelo ativo |

### 3.7 Comandos Utilitarios

| Comando | Descricao |
|---|---|
| `/help` | Lista todos os comandos |
| `/clear` | Limpa tela (mantem sessao) |
| `/quit` ou `Ctrl+C` | Sai (sessao e salva automaticamente) |
| `/vault` | Mostra path do vault e arquivos |
| `/open` | Abre vault no file manager do sistema |

---

## 4. Ciclo de Sincronizacao (`/sync`)

### 4.1 O que acontece no `/sync`

```
1. Le todos os .md do vault do projeto
2. Compara com a ultima versao conhecida (hash SHA256)
3. Para cada arquivo modificado:
   a. Calcula diff (linhas adicionadas/removidas/alteradas)
   b. Injeta um resumo do diff no contexto dos agentes:
      "O usuario editou artigo.md: alterou 3 linhas na secao Introducao,
       adicionou 2 paragrafos na secao 2.1"
4. Atualiza hash de referencia
5. Mostra resumo para o usuario
```

### 4.2 Formato da Notificacao para Agentes

```xml
<user-edit>
  <file>artigo.md</file>
  <sections-changed>
    <section name="Introducao">3 linhas alteradas</section>
    <section name="2.1 Testes Unitarios">2 paragrafos adicionados</section>
  </sections-changed>
  <diff-summary>
    - Removeu frase sobre "testes sao opcionais"
    + Adicionou exemplo de pytest com fixtures
    + Adicionou nota sobre coverage minimo
  </diff-summary>
</user-edit>
```

---

## 5. Interacao Natural com Agentes

### 5.1 Tipos de Pedido do Usuario

O usuario pode interagir de forma natural. Exemplos:

**Pedir para escrever:**
```
> escreve a secao sobre testes de integracao
> pode preencher a secao 3 do outline
> faz um paragrafo sobre CI/CD
```

**Pedir para revisar:**
```
> revisa o que escrevi na introducao
> ta bom esse tom?
> tem algum erro na secao 2?
```

**Pedir para melhorar:**
```
> simplifica esse paragrafo
> adiciona um exemplo pratico
> ta muito longo, corta pela metade
> muda o tom pra mais informal
```

**Pedir pesquisa:**
```
> preciso de dados sobre adocao de microservicos em 2025
> pesquisa frameworks de teste pra Go
> quais sao as melhores praticas de contract testing?
```

**Pedir opiniao:**
```
> o que acha do outline?
> faz sentido essa ordem dos topicos?
> ta faltando algo?
```

### 5.2 Roteamento Automatico

O TeamOrchestrator detecta a intencao do usuario e roteia para o agente correto:

| Intencao | Agente |
|---|---|
| Escrever conteudo novo | `writer` |
| Editar/melhorar existente | `editor` |
| Revisar qualidade | `reviewer` |
| Pesquisar informacao | `researcher` |
| Mudar fase/estrategia | `coordinator` |
| Ambiguo | `coordinator` (decide e delega) |

### 5.3 Roteamento Explicito

O usuario pode forcar um agente:

```
> /switch researcher
> pesquisa sobre contract testing em microservicos

> /switch writer
> escreve uma secao sobre isso no artigo
```

---

## 6. Estrutura de Arquivos no Vault

### 6.1 Estrutura Padrao

```
vault/projeto/
├── {documento-principal}.md    ← Arquivo principal (artigo, relatorio, etc.)
├── .escribia/
│   ├── context.yaml            ← Contexto estruturado (gerado na contextualizacao)
│   ├── session-memory.md       ← Memoria ativa da sessao
│   ├── decisions.md            ← Decisoes tomadas (log)
│   ├── notas/
│   │   ├── pesquisa.md         ← Notas de pesquisa
│   │   ├── referencias.md      ← Links e citacoes
│   │   └── revisao-checklist.md ← Checklist de revisao
│   └── teams/
│       └── {time}.yaml         ← Override de config do time (opcional)
└── assets/                     ← Imagens, dados, anexos
```

### 6.2 Convencoes

- O documento principal fica na **raiz** do diretorio do projeto (facil de acessar no Obsidian)
- Metadados e notas dos agentes ficam em `.escribia/` (pasta oculta, nao polui o vault)
- O usuario pode ler/editar qualquer arquivo em `.escribia/` — eles sao Markdown puro
- Comentarios dos agentes no documento principal usam `<!-- AGENTE: ... -->` (invisiveis no preview do Obsidian)

---

## 7. Retomada de Sessao

### 7.1 O que e persistido

| Dado | Local | Formato |
|---|---|---|
| Conversa completa | `~/.config/escribia/sessions/{id}.jsonl` | JSONL com parentUuid |
| Contexto do projeto | `vault/.escribia/context.yaml` | YAML |
| Memoria da sessao | `vault/.escribia/session-memory.md` | Markdown |
| Decisoes | `vault/.escribia/decisions.md` | Markdown |
| Estado dos agentes | Dentro do JSONL (metadata por mensagem) | JSON |

### 7.2 Fluxo de Retomada

```
1. Usuario abre EscribIA
2. Seleciona time
3. Seleciona sessao existente
4. Sistema carrega:
   a. JSONL da sessao (pode carregar apenas pos-ultimo-compact)
   b. context.yaml do vault
   c. session-memory.md
5. Sistema faz /sync automatico (detecta mudancas no vault)
6. Agentes retomam com contexto completo
7. Usuario continua de onde parou
```

### 7.3 Resumo Automatico na Retomada

Ao retomar uma sessao, o sistema mostra:

```
╭─ EscribIA > Retomando sessao ────────────────────╮
│                                                    │
│  📄 "Testes em Microservicos"                      │
│  Ultima atividade: 23/04/2026 15:30                │
│                                                    │
│  Fase atual: Escrita                               │
│  Progresso:                                        │
│    ✅ Contextualizacao completa                    │
│    ✅ Template gerado                              │
│    ✅ Pesquisa concluida                           │
│    🔄 Escrita: 4/6 secoes escritas                 │
│    ⬜ Edicao                                       │
│    ⬜ Revisao                                      │
│                                                    │
│  Mudancas no vault desde ultima sessao:            │
│    📝 artigo.md: 12 linhas alteradas               │
│                                                    │
│  Pronto para continuar. O que deseja fazer?        │
╰────────────────────────────────────────────────────╯
```
