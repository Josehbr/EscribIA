# EscribIA

Copiloto de escrita no terminal com times de agentes de IA. Você descreve o que quer escrever; o time de agentes contextualiza, pesquisa, escreve, edita e revisa em fases coordenadas.

```
╭─ EscribIA ──────────────────────────────────╮
│                                              │
│  Selecione o time:                           │
│                                              │
│  > 📝 Artigo / Blog Post                     │
│    📊 Relatório Técnico                      │
│    🎬 Roteiro (Vídeo/Áudio)                  │
│    🎓 Texto Acadêmico                        │
│                                              │
╰──────────────────────────────────────────────╯
```

## Funcionalidades

- **Times pré-configurados** — Artigo, Relatório, Roteiro e Acadêmico, cada um com agentes especializados (coordenador, pesquisador, escritor, editor, revisor)
- **Fases de trabalho** — Contextualização → Pesquisa → Escrita → Edição → Revisão, com avanço automático ou manual
- **Ferramentas de arquivo** — Agentes leem e escrevem arquivos Markdown diretamente no seu vault/projeto
- **Multi-provider** — OpenRouter (nuvem) ou Studio LM (local/offline) com troca em tempo real via `/provider`
- **Retry inteligente** — Backoff exponencial em erros 429/5xx; falha imediata em 401/403
- **Override de configuração** — Personalize qualquer time em `~/.config/escribia/teams/` (global) ou `.escribia/teams/` (por projeto)

## Pré-requisitos

- Go 1.22+
- Uma API key de [OpenRouter](https://openrouter.ai/) **ou** [Studio LM](https://lmstudio.ai/) rodando localmente

## Instalação

```bash
git clone https://github.com/<seu-usuario>/escribia
cd escribia
go build -o bin/escribia ./cmd/escribia
```

Ou via `make`:

```bash
make build   # gera bin/escribia
make install # copia para $GOPATH/bin
```

## Configuração

Copie o arquivo de exemplo e edite com suas credenciais:

```bash
cp configs/config.example.yaml ~/.config/escribia/config.yaml
```

Defina a variável de ambiente com sua API key:

```bash
export OPENROUTER_API_KEY="sk-or-v1-..."
```

Para uso com Studio LM (sem chave):

```bash
export ESCRIBIA_PROVIDER=studiolm
```

## Uso

```bash
./bin/escribia
```

### Comandos disponíveis na sessão

| Comando | Descrição |
|---|---|
| `/provider <nome>` | Troca de provider (ex: `/provider studiolm`) |
| `/clear` | Limpa o histórico de mensagens |
| `/help` | Lista os comandos |
| `/quit` ou `/exit` | Encerra a sessão |

## Times e Agentes

Os times são definidos em YAML (veja `configs/teams/`). Cada time declara:

- **Fases** — sequência de fases com agente responsável
- **Agentes** — nome, papel, system prompt, modelo, ferramentas e número máximo de turnos

### Customizando um time

Crie um arquivo YAML com apenas os campos que quer sobrescrever:

```yaml
# ~/.config/escribia/teams/artigo.yaml
id: artigo
default_provider: studiolm
agents:
  writer:
    max_turns: 30
    system_prompt: "Escreva em português formal acadêmico."
```

Os campos omitidos herdam do time padrão.

## Estrutura do projeto

```
cmd/escribia/       — entry point
internal/
  app/              — setup, REPL, TurnRunner
  engine/           — query loop, retry, orquestração de ferramentas
  provider/         — shim OpenAI-compatible (OpenRouter + Studio LM)
  team/             — carregamento e merge de definições de times
  tools/            — FileRead, FileWrite, FileEdit, AskUser
configs/
  teams/            — definições YAML dos times embutidos
  config.example.yaml
docs/               — arquitetura, workflow, melhorias
```

## Desenvolvimento

```bash
make test      # go test ./...
make dev       # go run ./cmd/escribia (sem compilar binário)
make tidy      # go mod tidy
make build-all # cross-compile para linux/darwin/windows
```

Cobertura de testes:

```bash
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Contribuindo

1. Faça um fork do repositório
2. Crie uma branch: `git checkout -b minha-feature`
3. Faça suas alterações e adicione testes
4. Verifique: `go test -race ./...` e `go vet ./...`
5. Abra um Pull Request

## Licença

MIT — veja [LICENSE](LICENSE).
