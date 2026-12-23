# Plano de Implementação: Bots

**Branch**: `feat/table-bots` | **Data**: 2026-12-22 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/003-table-bots/spec.md`

## Resumo

Bots de três níveis completam a mesa privada para dar para jogar com poucas pessoas, sempre com o selo "bot", sem ver mais que um jogador e com níveis que de fato se distinguem.

Abordagem:

- **Decisão**: o pacote novo e puro `internal/bot` decide por equidade Monte Carlo sobre a mesma `poker.PlayerView` que monta a visão de uma pessoa, com os parâmetros por nível do protótipo.
- **Na mesa**: em `internal/table`, o bot é um `Player` com `Bot != nil`, com lugar, livro, placar e gravação de qualquer jogador. Na vez dele, a decisão roda numa goroutine à parte e volta à mesa depois de 1 a 4 s. O relógio da vez de sempre é o prazo.
- **Mudanças**: entrar, trocar o nível e remover valem na próxima mão. Quem chega com a mesa cheia espera (`waiting`) e senta, ao fim da mão, no lugar do bot que sentou por último. A mesa só começa mão com uma pessoa apta.
- **Mudança mínima no resto**: uma migration com quatro colunas, quatro comandos de WebSocket, campos novos no `table_state` e no resumo do convite, e o front com selo, diálogos e controles de "Criar mesa".
- **Testes**: uma simulação com semente fixa prova as 100 mil mãos sem ação inválida e o ranking Difícil > Médio > Fácil.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, golang.org/x/text v0.45.0; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9. Nenhuma nova: `math/rand/v2` (biblioteca padrão) para o sorteio dos bots (B4)
**Armazenamento**: PostgreSQL 18.7; migration `00002_add_table_bots.sql` em `table_players`
**Testes**: `go test -race ./...` (em tabela; `testing/synctest` para o tempo de pensar); simulação entre níveis com `BOT_SIM=full` sem `-race` no CI (B15); Vitest 5.1.2; Playwright 1.66.1
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: `Decide` < 10 ms no nível Difícil com 5 oponentes; a goroutine da mesa nunca espera a decisão; simulação padrão (`go test`) < 30 s com `-race`
**Restrições**: o bot vê só `hand.View(seat)`; `internal/bot` puro como `internal/poker`; `internal/poker` intocado; fichas `int64` conservadas com bots; toda entrada e saída de bot entre mãos; textos em pt-BR
**Escala/escopo**: 1 pacote novo, 1 migration, 4 comandos novos, 3 telas tocadas, até 5 bots por mesa

## Verificação da Constituição

*Gate obrigatório: rodado antes da Fase 0 e novamente após a Fase 1. Consulte `.specify/memory/constitution.md`.*

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `internal/bot`, `Level` (`easy`/`medium`/`hard`), `add_bot`, `bot_level`, `waiting` e `exit_after_hand` em inglês. "Fácil", "Bot" e os nomes de peixe são texto de tela em pt-BR.
- [x] **Dúvidas com opções + texto livre.** As decisões de produto saíram do `/specify` com `AskUserQuestion`. Neste plano não sobrou dúvida de produto.
- [x] **1. O servidor decide.** O bot roda no servidor, e o front só envia os quatro comandos da criadora com `actionSeq`. Nível, nome, pilha e quem cede o lugar são decididos no servidor.
- [x] **2. Carta escondida não trafega.** O bot recebe `hand.View(seat)`, a mesma de um jogador (B2), com teste de igualdade e de vazamento antes do código. O teste de vazamento de mensagens e de log cobre mesas com bots e pessoas `waiting`.
- [x] **3. Fichas se conservam.** O bot usa `buy_in`/`cash_out` no mesmo livro imutável. O teste de conservação ganha bots, novos stacks automáticos, trocas e saídas, e a simulação confere fichas a cada mão.
- [x] **4. O motor é puro.** `internal/poker` não muda. `internal/bot` segue a mesma regra (sem rede, banco, relógio nem log; sorteio por parâmetro), com `purity_test.go`.
- [x] **5. Ficha não tem valor real.** Bots só em mesas com fichas da mesa. Nada de troca ou prêmio.
- [x] **6. O jogo vem antes da animação.** Sem animação nesta entrega. O tempo de pensar do bot fica no servidor, e cada `table_state` substitui o estado.
- [x] **Restrições adicionais.** Continua em até 6 lugares, num processo só e sem dependência nova.
- [x] **Fluxo de desenvolvimento.**
  - Teste antes do código para a visão do bot, a visão por jogador e as mensagens.
  - `-race` em todos os testes, exceto o passo `BOT_SIM=full`, que roda o mesmo teste maior e só é mais lento.
  - Migration com `Down`.

**Pós-design (após a Fase 1)**: mantida.

- A goroutine que decide recebe uma cópia da visão e um gerador próprio. Ela não lê nem altera o estado da mesa, e a ação volta por `t.post`, como os timers da entrega 2.
- A gravação no meio da mão, para mudanças de bot, grava as pilhas do início da mão. Isso mantém a anulação na queda.
- O passo da simulação sem `-race` não contraria "Os testes em Go rodam com `-race`": o mesmo teste roda com `-race` no tamanho padrão, e a versão grande só repete mais mãos.

Nenhuma violação, e "Rastreio de Complexidade" fica vazio.

## Estrutura do Projeto

### Documentos desta feature (`specs/003-table-bots/`)

```
specs/003-table-bots/
├── spec.md
├── plan.md              # este arquivo
├── research.md          # B1–B16, telas e divergências design × spec
├── data-model.md        # Player/BotInfo, waiting, migration 00002, Rules
├── quickstart.md        # roteiro manual e testes
├── contracts/
│   ├── ws-protocol.md   # add_bot, set_bot_level, remove_bot, keep_bot; campos novos do table_state
│   ├── http-api.md      # bots na criação, canSit/replacesBot no resumo, seat com waiting
│   └── table-api.md     # internal/bot.Decide e mudanças de internal/table
└── tasks.md             # saída da Fase 2 (gerado pelo /tasks, não pelo /plan)
```

### Código-fonte (raiz do repositório)

Caminhos da tabela "Onde cada tipo de código novo deve ir" de `architecture.md`. Arquivos novos marcados com `+`, os outros mudam.

```
internal/bot/                    + pacote novo, puro
├── level.go                     + Level, ParseLevel, parâmetros por nível (B3)
├── decide.go                    + Decide: equidade, pot odds, tamanho da aposta, fallback legal
├── equity.go                    + Monte Carlo sobre as cartas que o bot não vê
├── decide_test.go               + ações sempre legais, fallbacks, nível muda o comportamento
├── equity_test.go               + casos conhecidos (AA x 1, mão feita no river)
├── purity_test.go               + imports permitidos, como internal/poker
└── sim_test.go                  + 100 mil mãos válidas e ranking espelhado (BOT_SIM=full) (B15)
internal/table/
├── rules.go                     BotThinkMin/Max, BotStackBB, BotNames, validação (B14)
├── table.go                     Player.Bot/SatSeq/Played/exitAfterHand, gerador de bots, snapshot
├── bots.go                      + addBot/setBotLevel/removeBot/keepBot, nomes, runBot (B5–B7, B13)
├── seating.go                   + waiting, seatWaiting, quem cede, canSit (B8, B9)
├── commands.go                  comandos novos, Sit com waiting, Connect de waiting
├── lifecycle.go                 começar só com pessoa apta (B12), Played, novo stack do bot, nextLevel
├── clock.go                     vez de bot chama runBot; bot não conta timeout
├── view.go                      SeatView.Bot/JoiningNextHand, WaitingCount, LeavingAfterHand de bot
├── ledger.go                    ScoreRow.IsBot, omitir bot que não jogou (B10)
├── registry.go                  CreateConfig.Bots/BotLevel, Summary.CanSit/ReplacesBot, BotRand
├── store.go, pgstore.go         PlayerRecord com as quatro colunas; carregar aplica saídas (B11)
├── bots_test.go                 + comandos da criadora, próxima mão, nomes, novo stack
├── seating_test.go              + mesa cheia, waiting, último bot cede, remover o escolhido
├── botturn_test.go              + synctest: 1–4 s, decisão travada cai no fim do tempo
├── view_test.go                 visão do bot = hand.View(seat); vazamento com bots e waiting
├── conservation_test.go         muitas mãos com bots, trocas, saídas e novos stacks
├── lifecycle_test.go            pausa sem pessoa apta
└── crash_test.go                queda com remoção, troca de nível e waiting pendentes
internal/transport/
├── message.go                   DTOs novos (bot, joiningNextHand, waitingCount, isBot, canSit…)
├── ws.go                        comandos add_bot/set_bot_level/remove_bot/keep_bot
├── http_tables.go               bots e botLevel na criação; seat com waiting; config
├── errors.go                    invalid_bots, invalid_level
└── *_test.go                    contratos e vazamento
cmd/server/config.go             BOT_THINK_MIN/MAX, BOT_STACK_BB, BOT_NAMES; BotRand com crypto/rand
db/migrations/00002_add_table_bots.sql   + (data-model.md)
db/queries/tables.sql            colunas novas em UpsertTablePlayer/ListTablePlayers
internal/db/                     regerado pelo sqlc
web/src/generated/messages.ts    regerado pelo tygo
web/src/shared/components/
├── BotBadge.tsx (+ .module.css, .test.tsx)   + selo "bot" (mesa, placar, entrar, prévia)
└── MiniTable.tsx                legenda "bot" já existe; sem mudança de API
web/src/features/lobby/
├── CreateTablePage.tsx          "Bots para completar" (−/+) e "Nível dos bots"
└── JoinTablePage.tsx            selo na lista; canSit/replacesBot; seat com waiting
web/src/features/table/
├── TablePage.tsx                diálogos, aviso "Adicione um bot para jogar", faixa de waiting
├── labels.ts                    níveis em pt-BR, "Entra na próxima"
└── components/
    ├── PlayerSeat.tsx           selo, rótulo acessível de bot, sem "Desconectado" para bot, toque da criadora
    ├── EmptySeat.tsx            "Adicionar bot"/"Pôr bot" para a criadora
    ├── BotDialog.tsx            + mudar nível, "Remover da mesa"/"Manter na mesa"
    ├── AddBotDialog.tsx         + escolher nível; "Ele entra na próxima mão, com N fichas."
    └── ScoreboardPanel.tsx      selo nas linhas de bot
web/e2e/table-bots.spec.ts       + criar com bots, jogar, adicionar/trocar/remover, mesa cheia
.github/workflows/ci.yml         passo BOT_SIM=full go test ./internal/bot -run Sim
.env.example, render.yaml        variáveis BOT_* (opcionais, com os padrões)
```

### Telas → rotas e componentes

Fonte visual: `design/screens/<tela>.md` e `design/tokens.css` (cópia em `web/src/shared/styles/tokens.css`). Nenhum token é redefinido aqui. As divergências estão em `research.md`.

| Tela (`design/screens/`) | Rota | Página | Componentes de `design/components.md` |
|---|---|---|---|
| `table.md` | `/m/:code`, se sentado ou `waiting` | `features/table/TablePage.tsx` | PlayerSeat (`isBot`, reusar e estender), EmptySeat (reusar e estender), Dialog (reusar), Button (reusar), DataTable no placar (reusar); **criar** BotBadge, BotDialog, AddBotDialog |
| `create-table.md` | `/new` | `features/lobby/CreateTablePage.tsx` | Button, variante quadrada 48×48 com −/+ (criar a variante `square` em `Button`); controle segmentado local (reusar o de blinds); MiniTable com legenda "bot" (reusar) |
| `join-table.md` | `/m/:code`, se não sentado | `features/lobby/JoinTablePage.tsx` | MiniTable, TextInput, Button (reusar); BotBadge na lista (criar) |

## Fase 0: Pesquisa

Feita. Nenhum `[NEEDS CLARIFICATION]` no Contexto Técnico. Decisões em `research.md`:

- **Bot puro:** B1 pacote `internal/bot`; B2 visão = `hand.View(seat)`; B3 equidade Monte Carlo com os parâmetros do protótipo; B4 `math/rand/v2` com semente injetada.
- **Bot na mesa:** B5 decisão fora da goroutine, prazo pelo relógio da vez; B6 bot é um `Player` com `Bot != nil`; B7 mudanças na próxima mão.
- **Lugares:** B8 fila `waiting` sem pareamento guardado; B9 `SatSeq` = seq do `buy_in`; B10 bot que não jogou some do placar.
- **Mesa e dados:** B11 migration e gravação do estado "pós-mão"; B12 pausa sem pessoa apta; B13 nomes de peixe; B14 configuração `BOT_*`.
- **Testes e protocolo:** B15 simulação espelhada com tamanho padrão e `BOT_SIM=full`; B16 protocolo.

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/ws-protocol.md`, `contracts/http-api.md`, `contracts/table-api.md` e `quickstart.md`. As telas estão mapeadas acima e em `research.md`, e o `CLAUDE.md` foi atualizado pelo `update-agent-context.sh`.

Cenários de integração tirados da spec (viram testes no `/tasks`):

- Cenários 1–3 (criar com bots): `internal/transport/http_tables_test.go`, `internal/table/registry_test.go`, Vitest de `CreateTablePage` e Playwright.
- Cenários 4–11 (adicionar, mudar, remover; só a criadora): `internal/table/bots_test.go`, `internal/transport/ws_test.go`, Vitest de `EmptySeat`/`BotDialog` e Playwright.
- Cenários 12–15 (bots jogando): `internal/table/botturn_test.go` (synctest), `view_test.go` (mesma visão), `internal/bot/decide_test.go` e `sim_test.go`.
- Cenários 16–18 (mesa cheia): `internal/table/seating_test.go`, `http_tables_test.go` (`canSit`, `waiting`) e Playwright.
- Cenários 19–21 (pausa): `internal/table/lifecycle_test.go` e Vitest do aviso.
- Cenários 22–23 (placar): `internal/table/ledger_test.go` e `conservation_test.go`.
- Casos de borda de queda: `internal/table/crash_test.go`.

## Fase 2: Abordagem de Planejamento de Tarefas

*Esta seção descreve o que o comando `/tasks` fará. NÃO execute isso agora, e NÃO gere `tasks.md` aqui.*

**Estratégia de geração de tarefas**:

- Base: `.specify/templates/tasks-template.md`, com os caminhos da estrutura acima.
- **Fundação**: migration 00002 + queries + `sqlc generate`; `Rules` e `config.go` com `BOT_*`; `.env.example`.
- **Bot puro**, com teste antes do código: `purity_test.go`, `equity_test.go`, `decide_test.go`, depois `level.go`/`equity.go`/`decide.go`, e por fim `sim_test.go` (validade e ranking).
- **Mesa**, com teste antes do código:
  - visão do bot e vazamento (`view_test.go`);
  - `bots.go` e os comandos;
  - `runBot` com synctest;
  - `seating.go` (mesa cheia e `waiting`);
  - pausa sem pessoa;
  - placar e conservação;
  - `pgstore`/queda;
  - `registry` (criação com bots, resumo).
- **Transporte**: DTOs + `tygo generate`, comandos no WebSocket, HTTP de criação, resumo e seat, mapa de erros, testes de contrato e vazamento.
- **Front**:
  - `BotBadge` e a variante quadrada de `Button`;
  - `CreateTablePage`;
  - `JoinTablePage`;
  - `PlayerSeat`/`EmptySeat`;
  - `AddBotDialog`/`BotDialog`;
  - `TablePage` (aviso, faixa de `waiting`);
  - `ScoreboardPanel`;
  - textos pt-BR.
- **Ponta a ponta e entrega**:
  - `web/e2e/table-bots.spec.ts`;
  - passo `BOT_SIM=full` no CI;
  - `CLAUDE.md` ("Comandos úteis" com a simulação);
  - `docs/roadmap.md` (status);
  - `design/manifest.md`.
- Um item de verificação por linha da Definição de Pronto da spec.

**Estratégia de ordenação**:

- Teste antes do código em `internal/bot`, na visão e nas mensagens.
- Dependência: migration → `Rules` → `internal/bot` → `internal/table` → `internal/transport` + tygo → front → e2e → CI.
- `[P]` para arquivos independentes. Exemplos:
  - `internal/bot` em paralelo com a migration e `Rules`;
  - `BotBadge`, `AddBotDialog` e `BotDialog` entre si;
  - `CreateTablePage` e `JoinTablePage` entre si.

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
