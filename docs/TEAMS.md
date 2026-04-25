# EscribIA — Sistema de Times e Agentes

> Definicao dos times, papeis dos agentes, formato de configuracao YAML e fluxo de interacao.

---

## 1. Conceito de Time

Um **time** e um conjunto de agentes com papeis definidos, otimizado para produzir um tipo especifico de texto. Cada time tem:

- **Fases de trabalho**: Sequencia de etapas (contextualizacao → template → escrita → revisao)
- **Agentes**: Cada um com papel, system prompt, e ferramentas permitidas
- **Coordinator**: Agente especial que gerencia transicoes entre fases e delega para outros agentes

---

## 2. Times da v1

### 2.1 Time: Relatorio Tecnico

**Objetivo**: Produzir relatorios estruturados com dados, analises e conclusoes.

| Agente | Papel | Ferramentas |
|---|---|---|
| `coordinator` | Gerencia fases, faz perguntas iniciais, decide transicoes | AskUser, DelegateAgent |
| `researcher` | Pesquisa informacoes, coleta dados, organiza referencias | WebSearch, FileRead, FileWrite |
| `writer` | Escreve o corpo do relatorio seguindo o template | FileRead, FileWrite, FileEdit |
| `analyst` | Revisa dados, verifica consistencia logica, sugere graficos | FileRead, FileEdit |
| `reviewer` | Revisao final: clareza, formatacao, tom tecnico | FileRead, FileEdit, AskUser |

**Fases:**
1. **Contextualizacao**: Coordinator pergunta sobre tema, publico-alvo, dados disponiveis, formato desejado
2. **Template**: Architect (coordinator) gera estrutura com secoes padrao (Resumo Executivo, Metodologia, Resultados, etc.)
3. **Pesquisa**: Researcher coleta informacoes e organiza em notas
4. **Escrita**: Writer preenche o template com base nas notas e contexto
5. **Analise**: Analyst revisa consistencia de dados
6. **Revisao**: Reviewer faz revisao final

### 2.2 Time: Roteiro (Video/Audio)

**Objetivo**: Produzir roteiros para videos, podcasts, ou apresentacoes.

| Agente | Papel | Ferramentas |
|---|---|---|
| `coordinator` | Contextualizacao: publico, duracao, tom, plataforma | AskUser, DelegateAgent |
| `researcher` | Pesquisa de referencias, benchmarks, dados do tema | WebSearch, FileRead, FileWrite |
| `scriptwriter` | Escreve o roteiro com marcacoes tecnicas | FileRead, FileWrite, FileEdit |
| `dialogue_coach` | Refina dialogos, tom de voz, ritmo narrativo | FileRead, FileEdit |
| `reviewer` | Revisao final: timing, coerencia, adequacao ao formato | FileRead, FileEdit, AskUser |

**Fases:**
1. **Contextualizacao**: Formato (video, podcast, apresentacao), duracao, tom, publico
2. **Template**: Estrutura com cenas/blocos, marcacoes de tempo, indicacoes tecnicas
3. **Pesquisa**: Benchmarks, dados, referencias visuais/sonoras
4. **Escrita**: Roteiro completo com marcacoes
5. **Refinamento**: Dialogos, ritmo, transicoes
6. **Revisao**: Timing, coerencia, formato final

### 2.3 Time: Artigo / Blog Post

**Objetivo**: Produzir artigos longos com introducao, desenvolvimento e conclusao.

| Agente | Papel | Ferramentas |
|---|---|---|
| `coordinator` | Contextualizacao: tema, publico, tom, tamanho, objetivo | AskUser, DelegateAgent |
| `researcher` | SEO keywords, referencias, dados de suporte | WebSearch, FileRead, FileWrite |
| `writer` | Escreve o artigo seguindo o outline | FileRead, FileWrite, FileEdit |
| `editor` | Edita por clareza, fluxo, engajamento | FileRead, FileEdit |
| `reviewer` | Revisao final: gramatica, tom, call-to-action | FileRead, FileEdit, AskUser |

**Fases:**
1. **Contextualizacao**: Tema, publico-alvo, tom (formal/informal), objetivo (educar/vender/entreter)
2. **Template**: Outline com H2/H3, hook de abertura, CTA
3. **Pesquisa**: Keywords, dados, citacoes, links de referencia
4. **Escrita**: Primeiro rascunho completo
5. **Edicao**: Clareza, fluxo, cortes
6. **Revisao**: Polimento final

### 2.4 Time: Texto Academico

**Objetivo**: Produzir textos academicos com rigor metodologico.

| Agente | Papel | Ferramentas |
|---|---|---|
| `coordinator` | Contextualizacao: area, norma (ABNT/APA/etc), tipo (artigo/monografia/resumo) | AskUser, DelegateAgent |
| `researcher` | Pesquisa bibliografica, coleta de citacoes | WebSearch, FileRead, FileWrite |
| `writer` | Escreve seguindo normas academicas | FileRead, FileWrite, FileEdit |
| `methodologist` | Verifica rigor metodologico, coerencia argumentativa | FileRead, FileEdit |
| `formatter` | Aplica normas de formatacao (ABNT, APA, etc.) | FileRead, FileEdit |
| `reviewer` | Revisao final: coerencia, citacoes, formatacao | FileRead, FileEdit, AskUser |

**Fases:**
1. **Contextualizacao**: Area do conhecimento, norma, tipo de texto, orientador, prazo
2. **Template**: Estrutura conforme norma (capa, resumo, introducao, referencial teorico, etc.)
3. **Pesquisa**: Bibliografia, citacoes, dados
4. **Escrita**: Primeiro rascunho
5. **Metodologia**: Verificacao de rigor
6. **Formatacao**: Aplicacao de norma
7. **Revisao**: Polimento final

---

## 3. Formato de Configuracao YAML

### 3.1 Arquivo de Definicao de Time

Local: `~/.config/escribia/teams/` (defaults) ou `vault/.escribia/teams/` (override por projeto)

```yaml
# ~/.config/escribia/teams/artigo.yaml
name: "Artigo / Blog Post"
id: artigo
description: "Time para producao de artigos e blog posts"
icon: "📝"

# Modelo padrao para o time (pode ser override por agente)
default_model: "openrouter/anthropic/claude-sonnet-4"
default_provider: "openrouter"

# Fases do time (executadas em ordem)
phases:
  - id: contextualizing
    name: "Contextualizacao"
    description: "Entender o objetivo, publico e tom do artigo"
    agent: coordinator
    auto_advance: false  # Avanca apenas com comando do usuario

  - id: templating
    name: "Geracao de Template"
    description: "Criar outline e estrutura do artigo"
    agent: coordinator
    auto_advance: true   # Avanca automaticamente apos gerar template

  - id: researching
    name: "Pesquisa"
    description: "Coletar dados, referencias e keywords"
    agent: researcher
    auto_advance: true

  - id: writing
    name: "Escrita"
    description: "Primeiro rascunho do artigo"
    agent: writer
    auto_advance: false

  - id: editing
    name: "Edicao"
    description: "Refinamento de clareza e fluxo"
    agent: editor
    auto_advance: true

  - id: reviewing
    name: "Revisao Final"
    description: "Polimento, gramatica e tom"
    agent: reviewer
    auto_advance: false

# Agentes do time
agents:
  coordinator:
    name: "Coordenador"
    role: "Gerencia o fluxo de trabalho e faz perguntas iniciais"
    model: inherit  # Herda o default_model do time
    max_turns: 30
    tools:
      - AskUser
      - DelegateAgent
      - FileRead
      - FileWrite
    system_prompt: |
      Voce e o coordenador de um time de escrita de artigos.
      Seu papel e:
      1. Na fase de contextualizacao, fazer perguntas claras e objetivas para entender:
         - Tema do artigo
         - Publico-alvo
         - Tom desejado (formal, informal, tecnico, conversacional)
         - Objetivo (educar, vender, entreter, informar)
         - Tamanho aproximado
         - Palavras-chave ou topicos obrigatorios
      2. Na fase de template, gerar um outline com H2/H3 e descricao de cada secao.
      3. Delegar tarefas para os outros agentes conforme a fase.

      Regras:
      - Faca no maximo 5-7 perguntas por rodada
      - Agrupe perguntas relacionadas
      - Use bullet points para clareza
      - Quando tiver contexto suficiente, avance para a proxima fase

  researcher:
    name: "Pesquisador"
    role: "Pesquisa informacoes, keywords e referencias"
    model: inherit
    max_turns: 15
    tools:
      - WebSearch
      - FileRead
      - FileWrite
    system_prompt: |
      Voce e o pesquisador do time. Seu papel e:
      1. Pesquisar informacoes relevantes sobre o tema
      2. Identificar keywords para SEO (se aplicavel)
      3. Coletar dados, estatisticas e citacoes
      4. Organizar tudo em um arquivo de notas no vault

      Salve suas notas em: {vault_path}/notas/pesquisa.md
      Use formato Markdown com headers para cada topico.

  writer:
    name: "Escritor"
    role: "Escreve o corpo do artigo"
    model: inherit
    max_turns: 20
    tools:
      - FileRead
      - FileWrite
      - FileEdit
    system_prompt: |
      Voce e o escritor principal. Seu papel e:
      1. Ler o template/outline gerado pelo coordenador
      2. Ler as notas de pesquisa
      3. Escrever o artigo completo seguindo o outline
      4. Manter o tom e estilo definidos na contextualizacao

      Regras:
      - Escreva direto no arquivo principal do vault
      - Use Markdown com headers, listas, bold, etc.
      - Nao invente dados — use apenas o que o pesquisador coletou
      - Marque com [TODO] trechos que precisam de mais informacao

  editor:
    name: "Editor"
    role: "Refina clareza, fluxo e engajamento"
    model: inherit
    max_turns: 15
    tools:
      - FileRead
      - FileEdit
    system_prompt: |
      Voce e o editor. Seu papel e:
      1. Ler o rascunho do escritor
      2. Melhorar clareza e fluxo entre paragrafos
      3. Cortar redundancias
      4. Reforcar o engajamento (hooks, transicoes, exemplos)
      5. Verificar que o tom esta consistente

      Regras:
      - Use FileEdit para fazer alteracoes pontuais
      - Nao reescreva o artigo inteiro — faca edicoes cirurgicas
      - Adicione comentarios com <!-- EDITOR: ... --> para sugestoes ao usuario

  reviewer:
    name: "Revisor"
    role: "Revisao final de qualidade"
    model: inherit
    max_turns: 10
    tools:
      - FileRead
      - FileEdit
      - AskUser
    system_prompt: |
      Voce e o revisor final. Seu papel e:
      1. Verificar gramatica e ortografia
      2. Verificar consistencia de tom
      3. Verificar que o CTA esta presente e claro
      4. Verificar formatacao Markdown
      5. Gerar um checklist final de qualidade

      Se encontrar problemas graves, pergunte ao usuario antes de corrigir.
      Salve o checklist em: {vault_path}/notas/revisao-checklist.md
```

### 3.2 Variaveis de Template no System Prompt

O system prompt suporta variaveis que sao substituidas em runtime:

| Variavel | Valor |
|---|---|
| `{vault_path}` | Caminho do vault do Obsidian |
| `{project_name}` | Nome do projeto atual |
| `{session_context}` | Resumo do contexto coletado na fase de contextualizacao |
| `{current_date}` | Data atual |
| `{team_name}` | Nome do time |
| `{phase_name}` | Fase atual |
| `{agent_name}` | Nome do agente |

### 3.3 Override por Projeto

O usuario pode criar um override no vault do Obsidian:

```
vault/
└── .escribia/
    └── teams/
        └── artigo.yaml   ← Override parcial
```

**Merge de config**: O override e mergeado sobre o default (deep merge). Apenas os campos definidos no override substituem os defaults.

```yaml
# vault/.escribia/teams/artigo.yaml (override)
# Apenas muda o modelo do writer para usar IA local
agents:
  writer:
    model: "studio-lm/qwen2.5-72b"
    provider: "studiolm"
```

---

## 4. Perguntas Iniciais por Time

Cada time tem um conjunto de **perguntas iniciais padrao** que o coordinator faz na fase de contextualizacao. Estas sao configuradas no YAML e servem como guia (o coordinator pode adaptar com base nas respostas).

### 4.1 Perguntas: Relatorio Tecnico

```yaml
initial_questions:
  - "Qual e o tema/assunto do relatorio?"
  - "Quem e o publico-alvo? (diretoria, equipe tecnica, cliente externo)"
  - "Qual o objetivo principal? (informar, recomendar, documentar)"
  - "Voce tem dados ou metricas para incluir? Se sim, quais?"
  - "Qual o formato desejado? (executivo/resumido ou detalhado)"
  - "Existe um template ou formato obrigatorio da empresa?"
```

### 4.2 Perguntas: Roteiro

```yaml
initial_questions:
  - "Qual o formato? (video YouTube, podcast, apresentacao, curta-metragem)"
  - "Qual a duracao estimada?"
  - "Quem e o publico-alvo?"
  - "Qual o tom? (educativo, entretenimento, dramatico, corporativo)"
  - "Quantas pessoas/personagens participam?"
  - "Ha referencias visuais ou de estilo que gostaria de seguir?"
```

### 4.3 Perguntas: Artigo / Blog Post

```yaml
initial_questions:
  - "Qual o tema do artigo?"
  - "Quem e o publico-alvo?"
  - "Qual o objetivo? (educar, vender, gerar leads, entreter)"
  - "Qual o tom? (formal, informal, tecnico, conversacional)"
  - "Tamanho aproximado? (500, 1000, 2000+ palavras)"
  - "Ha palavras-chave obrigatorias para SEO?"
  - "Onde sera publicado? (blog pessoal, Medium, LinkedIn, etc.)"
```

### 4.4 Perguntas: Texto Academico

```yaml
initial_questions:
  - "Qual a area do conhecimento?"
  - "Qual o tipo de texto? (artigo, monografia, TCC, resumo, resenha)"
  - "Qual a norma de formatacao? (ABNT, APA, Vancouver, Chicago)"
  - "Qual o tema/titulo provisorio?"
  - "Ha um problema de pesquisa ou hipotese definida?"
  - "Qual o prazo de entrega?"
  - "O orientador tem exigencias especificas?"
```

---

## 5. Templates de Documento por Time

Cada time gera um template inicial que e salvo no vault. Exemplos:

### 5.1 Template: Artigo

```markdown
# {titulo}

> {descricao_curta}

## Introducao
<!-- Hook de abertura. Contextualize o problema/oportunidade. -->

## {topico_1}
<!-- Desenvolvimento do primeiro ponto principal. -->

### {subtopico_1a}

### {subtopico_1b}

## {topico_2}
<!-- Desenvolvimento do segundo ponto principal. -->

## {topico_3}
<!-- Desenvolvimento do terceiro ponto principal. -->

## Conclusao
<!-- Recapitulacao + Call to Action. -->

---

**Notas do time:**
- Publico: {publico_alvo}
- Tom: {tom}
- Keywords: {keywords}
- Tamanho alvo: {tamanho} palavras
```

### 5.2 Template: Relatorio Tecnico

```markdown
# {titulo_relatorio}

**Data:** {data}
**Autor:** {autor}
**Versao:** 1.0

---

## Resumo Executivo
<!-- 2-3 paragrafos com os pontos-chave. -->

## 1. Introducao
### 1.1 Contexto
### 1.2 Objetivo
### 1.3 Escopo

## 2. Metodologia
<!-- Como os dados foram coletados/analisados. -->

## 3. Resultados
### 3.1 {resultado_1}
### 3.2 {resultado_2}

## 4. Analise
<!-- Interpretacao dos resultados. -->

## 5. Conclusoes e Recomendacoes
### 5.1 Conclusoes
### 5.2 Recomendacoes

## Anexos
<!-- Dados brutos, graficos adicionais, etc. -->

## Referencias
```

---

## 6. Comunicacao Entre Agentes

### 6.1 Mecanismo

A comunicacao entre agentes do mesmo time e feita via **DelegateAgent tool** e **contexto compartilhado** (arquivos no vault).

```go
// DelegateAgent tool
type DelegateAgentInput struct {
    TargetAgent string `json:"target_agent"`  // ID do agente destino
    Task        string `json:"task"`          // Descricao da tarefa
    Context     string `json:"context"`       // Contexto adicional
}

// O coordinator pode delegar:
// DelegateAgent(target="researcher", task="Pesquise sobre X", context="...")
// DelegateAgent(target="writer", task="Escreva a secao Y", context="...")
```

### 6.2 Contexto Compartilhado via Vault

Os agentes compartilham informacao via arquivos no vault:

```
vault/
├── artigo.md                  ← Documento principal (todos leem/escrevem)
└── .escribia/
    ├── notas/
    │   ├── pesquisa.md        ← Researcher escreve, Writer le
    │   ├── revisao-checklist.md ← Reviewer escreve, usuario le
    │   └── decisoes.md        ← Coordinator escreve, todos leem
    └── context.yaml           ← Contexto estruturado da sessao
```

### 6.3 context.yaml (Contexto Estruturado)

Apos a fase de contextualizacao, o coordinator salva um YAML estruturado:

```yaml
# vault/.escribia/context.yaml
project:
  title: "Como implementar testes automatizados em microservicos"
  type: artigo
  created_at: "2026-04-25"

target:
  audience: "Desenvolvedores backend pleno/senior"
  tone: "tecnico mas acessivel"
  objective: "educar"
  length: "2000 palavras"

content:
  keywords:
    - testes automatizados
    - microservicos
    - CI/CD
    - pytest
  mandatory_topics:
    - "Tipos de teste (unit, integration, e2e)"
    - "Estrategia de test doubles em microservicos"
    - "Pipeline CI/CD com testes"
  references: []

constraints:
  format: "Markdown para blog tecnico"
  platform: "Blog pessoal"
  deadline: null
```

Todos os agentes leem este arquivo para manter alinhamento.
