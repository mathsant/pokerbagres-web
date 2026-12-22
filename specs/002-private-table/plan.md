# Plano de Implementação: Mesa privada por link

**Branch**: `feat/private-table` | **Data**: 2026-12-22 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/002-private-table/spec.md`

## Resumo

Um grupo de amigos cria uma mesa, compartilha o link e joga mão atrás de mão sem conta, com tempo por jogada, ausência, reconexão, novo stack, placar, fechamento e o primeiro deploy. Abordagem: `internal/table` envolve o motor da entrega 1 numa goroutine por mesa (comandos por channel, timers testados com `testing/synctest`). O estado só é salvo entre mãos, no PostgreSQL, e a mão em curso é anulada numa queda sem código extra. O placar é um livro de lançamentos imutável. O HTTP cuida de criar, consultar e sentar. O WebSocket manda a cada jogador a visão completa dele a cada mudança, com `stateSeq`/`actionSeq` contra ações repetidas. O front é a SPA React das quatro telas do design, sem animação, embutida no binário e publicada no Render em dois ambientes.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, golang.org/x/text v0.45.0 (nova, R10); React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.1, TanStack Query 5.108.9
**Armazenamento**: PostgreSQL 18.7 (local via `compose.yaml`; Render Postgres em teste e produção)
**Testes**: `go test -race ./...` (em tabela; `testing/synctest` para tempo; banco atrás de `TEST_DATABASE_URL`); Vitest 5.1.2; Playwright 1.66.1
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: `table_state` entregue a todos em < 200 ms após a ação no mesmo processo; gravação entre mãos < 50 ms; 6 jogadores por mesa, dezenas de mesas por processo
**Restrições**: um processo, uma instância; nenhuma carta alheia em mensagem, log ou erro; fichas `int64` conservadas; `internal/poker` intocado e puro; textos de interface em pt-BR
**Escala/escopo**: 4 telas, 3 tabelas, 2 contratos de rede, ~20 componentes de front, 2 ambientes de deploy

## Verificação da Constituição

*Gate obrigatório: rodado antes da Fase 0 e novamente após a Fase 1. Consulte `.specify/memory/constitution.md`.*

**Inicial (antes da Fase 0)**

- [x] Idioma do código: inglês. Pacotes, tabelas, mensagens (`table_state`), campos e rotas em inglês; textos de tela em pt-BR.
- [x] Dúvidas com opções + texto livre. Provedor, domínio e banco local foram perguntados com `AskUserQuestion`.
- [x] 1. O servidor decide. Ações permitidas, limites, tempo, potes e placar vêm do servidor, e o front só envia pedidos com `actionSeq`.
- [x] 2. Carta escondida não trafega. Visão por jogador, testes de vazamento por mensagem, erro HTTP e log, feitos antes do código.
- [x] 3. Fichas se conservam. Livro de lançamentos só com inserção e idempotência por `(table_id, seq)`; invariante testado com muitas mãos, novos stacks e saídas.
- [x] 4. O motor é puro. `internal/poker` não muda; embaralhamento com `crypto/rand` fica em `internal/table`.
- [x] 5. Ficha não tem valor real. Fichas da mesa somem ao fechar, sem nenhuma troca.
- [x] 6. O jogo vem antes da animação. Sem animação; cada `table_state` substitui o estado.
- [x] Restrições adicionais. 2 a 6 lugares por configuração; um processo e uma instância; a única dependência nova (`x/text`) tem justificativa em R10.
- [x] Fluxo de desenvolvimento. A visão por jogador é feita com teste antes do código; testes com `-race`; migration com `Down`.

**Pós-design (após a Fase 1)**: mantida. O `sync.Mutex` do `Registry` protege só o mapa de mesas, não o estado de uma mesa (R1), então não contraria "sem mutex em volta do estado". Gravar dentro da goroutine (R3) não lê nem muda o estado de fora. Nenhuma violação, e "Rastreio de Complexidade" fica vazio.

## Estrutura do Projeto

### Documentos desta feature (`specs/002-private-table/`)

```
specs/002-private-table/
├── spec.md
├── plan.md              # este arquivo
├── research.md          # R1–R17, telas e divergências design × spec
├── data-model.md        # memória, banco, Store
├── quickstart.md        # subir, roteiro manual, testes, antes da noite
├── contracts/
│   ├── http-api.md      # /api/config, /api/tables, /seat, /healthz
│   ├── ws-protocol.md   # /ws/tables/{code}, table_state, comandos, vazamento
│   └── table-api.md     # API Go de internal/table
└── tasks.md             # saída da Fase 2 (gerado pelo /tasks, não pelo /plan)
```

### Código-fonte (raiz do repositório)

```
cmd/server/
├── main.go                     # wiring: config, pgx pool, goose up, Registry.Load, chi, shutdown
└── config.go                   # env → table.Rules + ADDR, DATABASE_URL, GUEST_COOKIE_SECRET (R12)
internal/account/
├── guest.go                    # GuestID, cookie assinado HMAC (R5)
└── guest_test.go
internal/table/
├── rules.go                    # Rules, validação
├── registry.go                 # Registry: mapa de mesas, Load, Create, Get, Summary
├── table.go                    # Table, goroutine run, despacho de comandos
├── commands.go                 # Sit, Connect, Do, comandos e erros sentinela
├── lifecycle.go                # começar mão, dealer, fim da mão, pausa, aptos, fechar, inatividade
├── clock.go                    # ActionClock: vez, reserva, esgotar, sitting_out
├── ledger.go                   # LedgerEntry, Scoreboard, invariantes
├── nickname.go                 # validação e chave normalizada (R10)
├── code.go                     # código de convite base32 Crockford (R6)
├── shuffle.go                  # Fisher–Yates com crypto/rand (R11)
├── view.go                     # TableView por jogador (sobre poker.Hand.View)
├── store.go                    # interface Store, Snapshot
├── pgstore.go                  # Store sobre internal/db
├── export_test.go              # Kill() só em teste (R17)
├── memstore_test.go
├── view_test.go                # vazamento, antes do código
├── clock_test.go               # synctest
├── lifecycle_test.go, commands_test.go, ledger_test.go, nickname_test.go, code_test.go
├── conservation_test.go        # muitas mãos, novos stacks, saídas, remoções
├── crash_test.go               # Postgres: queda no meio da mão (R17)
└── log_test.go                 # slog de uma mão inteira sem cartas
internal/transport/
├── router.go                   # chi: /api, /ws, /healthz, SPA
├── http_tables.go              # handlers HTTP (contracts/http-api.md)
├── ws.go                       # upgrade, leitura, escrita, ping (contracts/ws-protocol.md)
├── message.go                  # DTOs com tags JSON (fonte do tygo)
├── errors.go                   # erro → código/reason
├── http_tables_test.go, ws_test.go
└── message_test.go             # vazamento por tipo de mensagem e erro, antes do código
internal/db/                    # gerado pelo sqlc
db/migrations/
├── 00001_create_private_tables.sql
└── embed.go                    # //go:embed *.sql
db/queries/tables.sql
web/                            # package.json (pnpm), vite.config.ts (proxy), tsconfig, eslint, prettier
├── embed.go                    # package web, //go:embed all:dist (R14)
├── src/app/                    # main.tsx, router.tsx (/, /new, /m/:code), providers
├── src/shared/api/             # client.ts, socket.ts, queries.ts
├── src/shared/styles/          # tokens.css (cópia de design/tokens.css), global.css
├── src/shared/components/      # TopBar, Button, TextInput, Panel, DataTable, MiniTable, PlayingCard, ChipStack
├── src/features/lobby/         # HomePage, CreateTablePage, JoinTablePage, components/
├── src/features/table/         # TablePage, tableStore.ts, useTableSocket.ts, handName.ts, labels.ts
│   └── components/             # PlayerSeat, EmptySeat, PotDisplay, ActionBar, TurnClock, Board,
│                               # TableTop, ScoreboardPanel, HostSeatDialog, RebuyPanel, SitOutBanner, ClosedNotice
├── src/generated/              # tygo
└── e2e/private-table.spec.ts   # duas abas, queda de conexão
sqlc.yaml, tygo.yaml, compose.yaml, .env.example, Dockerfile, .dockerignore, render.yaml
.github/workflows/ci.yml        # jobs go (com postgres), web, e2e, build (R15)
```

### Telas → rotas e componentes

Fonte visual: `design/screens/<tela>.md` e `design/tokens.css`. Nenhum token é redefinido no plano. Nenhum componente existe no código ainda, então todos serão criados. As divergências estão em `research.md`.

| Tela (`design/screens/`) | Rota | Página | Componentes de `design/components.md` |
|---|---|---|---|
| `home.md` (só a abertura) | `/` | `features/lobby/HomePage.tsx` | TopBar (`guest`), Button, TextInput, MiniTable |
| `create-table.md` | `/new` | `features/lobby/CreateTablePage.tsx` | TopBar, TextInput, Button, MiniTable, Panel; controle segmentado local |
| `join-table.md` | `/m/:code`, se não sentado | `features/lobby/JoinTablePage.tsx` | TopBar (`guest`), MiniTable, TextInput (`lg`), Button |
| `table.md` | `/m/:code`, se sentado | `features/table/TablePage.tsx` | PlayerSeat, PlayingCard, ChipStack, PotDisplay, ActionBar; DataTable no Placar |

`SeatDots` e `Chip` (a ficha avulsa) não entram nesta entrega.

## Fase 0: Pesquisa

Feita. Nenhum `[NEEDS CLARIFICATION]` no Contexto Técnico. Decisões em `research.md`:

- R1 goroutine por mesa + `Registry`; R2 `testing/synctest`; R3 gravação só entre mãos, a anulação vem de graça.
- R4 placar como livro `buy_in`/`cash_out`; R5 cookie de convidado assinado; R6 código de 8 caracteres base32 Crockford.
- R7 `table_state` completo + `stateSeq`/`actionSeq`; R8 fila de saída que não bloqueia a mesa; R9 visão e testes de vazamento.
- R10 `golang.org/x/text` para normalizar o apelido; R11 embaralhamento; R12 `Rules` por variável de ambiente.
- R13 rotas e stores do front; R14 front embutido e Dockerfile; R15 Compose local e CI; R16 Render (teste automático, produção manual), subdomínio `onrender.com`, backup do plano pago; R17 teste de queda.

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/http-api.md`, `contracts/ws-protocol.md`, `contracts/table-api.md`, `quickstart.md`, telas mapeadas acima e em `research.md`, e `CLAUDE.md` atualizado pelo `update-agent-context.sh`.

Cenários de integração tirados da spec (viram testes no `/tasks`):

- Cenários 1 a 8 (criar e entrar): `internal/transport/http_tables_test.go` + Playwright.
- Cenários 9 a 11 (mãos seguidas): `internal/table/lifecycle_test.go`.
- Cenários 12 a 15 (tempo e ausência): `internal/table/clock_test.go` com `synctest`.
- Cenários 16 a 18 (conexão e falhas): `internal/transport/ws_test.go`, `internal/table/crash_test.go` e Playwright (aba fechada, rede derrubada).
- Cenários 19 a 21 (novo stack e placar): `internal/table/ledger_test.go`, `conservation_test.go`.
- Cenários 22 a 25 (sair, remover, fechar, inatividade): `internal/table/commands_test.go`, `lifecycle_test.go`.
- Cenário 26 e o layout: Vitest dos componentes e o roteiro manual.

## Fase 2: Abordagem de Planejamento de Tarefas

*Esta seção descreve o que o comando `/tasks` fará. NÃO execute isso agora, e NÃO gere `tasks.md` aqui.*

**Estratégia de geração de tarefas**:

- Base: `.specify/templates/tasks-template.md`, com caminhos da tabela de `architecture.md`.
- **Fundação**: `compose.yaml`, `.env.example`, migration + queries + `sqlc.yaml`, `tygo.yaml`, scaffold do `web/` (pnpm, Vite, TS, ESLint, Prettier, Vitest, Playwright), `tokens.css` e o esqueleto do `cmd/server`.
- **Mesa (servidor)**, com testes antes do código, em especial `view_test.go` e `message_test.go`. Ordem: `rules`, `nickname`, `code`, `shuffle`, `ledger`, `store`/`memstore`, depois `table`/`commands`, `lifecycle`, `clock`, `view`, `registry`, `pgstore` e por fim o teste de queda.
- **Transporte**: `guest.go`, `message.go` + tygo, HTTP, WebSocket e o mapa de erros, cada um seguindo o seu contrato.
- **Front**: componentes compartilhados, Início, Criar, Entrar, depois a Mesa (store, socket, placas, ActionBar, relógio, placar, diálogos da criadora, novo stack, "de fora", fechada), `handName.ts` e os textos pt-BR.
- **Ponta a ponta e entrega**: Playwright (duas abas, queda de conexão), `Dockerfile`, `web/embed.go`, CI (4 jobs), `render.yaml`, deploy em teste e em produção, e a atualização de "Comandos úteis" no `CLAUDE.md`, de `docs/roadmap.md` (status) e de `design/manifest.md` (status das telas).
- Um item de verificação por linha da Definição de Pronto da spec.

**Estratégia de ordenação**:

- Teste antes do código em `internal/table` (a visão, a conservação e o tempo) e nas mensagens.
- Dependência: migration/queries → `Store` → `Table` → `Registry` → transporte → front → e2e → deploy.
- `[P]` para arquivos independentes. Exemplos: `nickname.go`/`code.go`/`shuffle.go`; os componentes compartilhados entre si; as páginas do lobby entre si.

## Rastreio de Complexidade

*Nenhuma violação da constituição. Seção vazia.*

| Violação | Por que é necessária | Alternativa mais simples rejeitada e por quê |
|---|---|---|

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/` (ou N/A)
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
