# Tarefas: Mesa privada por link

**Entrada**: `plan.md`, `research.md`, `data-model.md`, `contracts/http-api.md`, `contracts/ws-protocol.md`, `contracts/table-api.md`, `quickstart.md` de `specs/002-private-table/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si). Sem `[P]` = sequencial (mesmo arquivo ou depende de outra tarefa).

Caminhos conforme `.specify/memory/architecture.md`. Testes Go em tabela, ao lado do código, rodando com `-race`. **TDD**: toda tarefa "Teste" é escrita e roda **falhando** antes da implementação que a satisfaz. Isso é obrigatório para a visão por jogador e para as mensagens (constituição, "Fluxo de Desenvolvimento"). Testes de tempo usam `testing/synctest` (R2). Testes com banco usam `TEST_DATABASE_URL` e pulam sem ela (R15). `internal/poker` não é tocado.

## Fase 1: Fundação do servidor e do banco

Marco: o Postgres sobe local, a migration vai e volta, o sqlc gera o acesso ao banco, e o servidor sobe com `/healthz`.

- [x] T001 Criar `compose.yaml` (serviço `db`: `postgres:18.7`, porta 5432, volume nomeado) e `.env.example` (`DATABASE_URL`, `TEST_DATABASE_URL`, `GUEST_COOKIE_SECRET`, `ADDR=:8080` e as variáveis de `Rules`) (R15)
- [x] T002 [P] Criar `db/migrations/00001_create_private_tables.sql` com `tables`, `table_players` e `table_ledger_entries`, os checks, os índices parciais e o `-- +goose Down` que derruba tudo na ordem inversa (`data-model.md`, "No banco"). Criar também `db/migrations/embed.go` (`//go:embed *.sql`)
- [x] T003 Criar `db/queries/tables.sql`: `CreateTable`, `GetTableByCode`, `ListOpenTables`, `UpsertTable` (dealer, `hand_seq`, status, `closed_at`), `UpsertTablePlayer`, `ListTablePlayers`, `InsertLedgerEntry` (`ON CONFLICT DO NOTHING`) e `ListLedgerEntries`, sem `UPDATE`/`DELETE` em `table_ledger_entries` (depende de T002)
- [x] T004 Criar `sqlc.yaml` (engine postgresql, driver `pgx/v5`, saída `internal/db`) e gerar `internal/db/` com sqlc v1.31.1 (depende de T003)
- [x] T005 [P] Adicionar ao `go.mod` chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, goose v3.30.2 e `golang.org/x/text` v0.45.0 (R10)
- [x] T006 Teste `db/migrations/migrations_test.go` (com `TEST_DATABASE_URL`): `goose` Up → Down até 0 → Up sem erro, e os checks recusam `seat_count = 1`, `stack < 0` e `kind` inválido (depende de T002, T005)
- [x] T007 Criar `cmd/server/config.go`: lê `ADDR`, `DATABASE_URL`, `GUEST_COOKIE_SECRET` e os campos de `table.Rules` (`TURN_TIME`, `RESERVE_TIME`, `SHOWDOWN_PAUSE`, `STARTING_STACK_BB`, `BLIND_OPTIONS`, `MIN_SEATS`, `MAX_SEATS`, `TIMEOUTS_TO_SIT_OUT`, `IDLE_CLOSE`) com os padrões de R12, e falha a subida com uma mensagem clara se algum valor for inválido. Incluir `cmd/server/config_test.go` (depende de T012)
- [x] T008 Criar `cmd/server/main.go` mínimo: config, pool pgx, `goose.Up` com as migrations embutidas, `GET /healthz` (`200 ok` se o banco responde) e shutdown gracioso com `signal.NotifyContext` (depende de T004, T007)

## Fase 2: Peças da mesa sem goroutine

Marco: regras, apelido, código, baralho, placar e cookie de convidado existem e são testados isoladamente. São arquivos independentes, quase todos em paralelo.

- [x] T009 [P] Teste `internal/account/guest_test.go`: `NewGuestID` gera ids distintos de 16 bytes; `Sign`/`Verify` fazem ida e volta; assinatura alterada, outro segredo ou formato inválido são recusados (R5)
- [x] T010 [P] Implementar `internal/account/guest.go`: `GuestID`, `NewGuestID` (`crypto/rand`, base64url), `CookieName = "pb_guest"`, `Sign`, `Verify` (HMAC-SHA256), `Cookie(id, secure)` (`HttpOnly`, `SameSite=Lax`, `Path=/`, 400 dias) e `FromRequest` (depende de T009)
- [x] T011 [P] Teste `internal/table/rules_test.go`: `Rules.Validate` aceita os padrões e recusa tempo ≤ 0, `MinSeats < 2`, `MaxSeats > 9`, `MinSeats > MaxSeats`, lista de blinds vazia e small > big
- [x] T012 [P] Implementar `internal/table/rules.go`: `Rules`, `BlindLevel`, `DefaultRules()`, `Validate()` e `StartingStack(bigBlind)` (depende de T011)
- [x] T013 [P] Teste `internal/table/nickname_test.go`: aceita 1 a 12 runas depois do `TrimSpace`; recusa vazio e 13 runas (`ErrInvalidNickname`); a chave de "Ana", "ANA", " ána " e "Ana" decomposto (NFD) é a mesma; "Ana" e "Anna" são chaves diferentes (RF-006, R10)
- [x] T014 [P] Implementar `internal/table/nickname.go`: `NormalizeNickname(s) (nickname, key string, err error)` com `golang.org/x/text` (NFD, remover `unicode.Mn`, minúsculas, NFC) (depende de T013, T005)
- [x] T015 [P] Teste `internal/table/code_test.go`: `NewCode` tem 8 caracteres do alfabeto Crockford (sem I, L, O e U) e não repete em 10 mil gerações; `ParseCode` aceita minúsculas e hífens e recusa tamanho ou caractere inválido (R6)
- [x] T016 [P] Implementar `internal/table/code.go`: `NewCode()` com `crypto/rand` e `ParseCode(s)` (depende de T015)
- [x] T017 [P] Teste `internal/table/shuffle_test.go`: `CryptoShuffle()` devolve 52 cartas distintas e duas chamadas dão ordens diferentes (R11)
- [x] T018 [P] Implementar `internal/table/shuffle.go`: `type Shuffler func() card.Deck` e `CryptoShuffle`, com Fisher–Yates sobre `card.NewOrderedDeck()` usando `crypto/rand` (depende de T017)
- [x] T019 [P] Teste `internal/table/ledger_test.go`: `Scoreboard` calcula `buyIns`, `stack` (0 para `left`/`removed`) e `net = stack + Σcash_out − Σbuy_in`; ordena por `net` desc e apelido; `Σ net = 0` em sequências de buy-in, rebuy e saída; `checkConservation(stacks, pot, ledger)` detecta uma ficha a mais ou a menos (RF-027, RF-028, RF-041; cenários 20 e 21)
- [x] T020 [P] Implementar `internal/table/ledger.go`: `EntryKind` (`buy_in`, `cash_out`), `LedgerEntry`, `ScoreRow`, `buildScoreboard` e `checkConservation` (depende de T019)

## Fase 3: Mesa ao vivo, sentar e mãos seguidas

Marco: uma `Table` com goroutine própria aceita jogadores, começa mãos sozinha, gira o dealer, aplica ações com `actionSeq` e manda a cada um só a sua visão. Ainda sem tempo e sem banco real.

- [x] T021 Criar `internal/table/store.go`: interface `Store` (`CreateTable`, `SaveBetweenHands`, `LoadOpenTables`, `LoadTable`), `NewTable` e `Snapshot` (tabela, jogadores, lançamentos pendentes) (`data-model.md`, "Gravação") (depende de T020)
- [x] T022 [P] Criar `internal/table/memstore_test.go`: `memStore` em memória que implementa `Store`, registra cada `Snapshot` gravado e pode simular falha (depende de T021)
- [x] T023 Criar `internal/table/table.go` com os tipos de `data-model.md` (`Table`, `Player`, `PlayerStatus`, `Phase`, `TableStatus`), o construtor `newTable(snapshot, rules, shuffler, store, log)` e o laço `run` com `select` sobre `cmds` e `ctx.Done()`, sem lógica de jogo ainda (depende de T012, T014, T016, T018, T020, T021)
- [x] T024 Teste `internal/table/view_test.go` (**antes do código**): mesa com 6 jogadores e baralho fixo, percorrendo pré-flop, flop, turn, river, showdown, "todos desistiram" e all-in com a mesa por abrir. Para cada jogador, `buildView` não contém cartas fechadas de outro, nem nunca as de quem desistiu; jogador `sitting_out`/`busted` recebe a visão pública; `you.legal` só aparece na vez; `seats` tem `seatCount` posições com `nil` no vago; `clock` traz durações restantes (RF-040, cenários 16 e 26; `contracts/ws-protocol.md`) (depende de T023)
- [x] T025 Implementar `internal/table/view.go`: `TableView`, `SeatView`, `YouView` e `buildView(guest)` sobre `poker.Hand.View(seat)` (ou `poker.Spectator`), mais apelidos, status, `connected`, `leavingAfterHand`, relógio e placar (depende de T024)
- [x] T026 Teste `internal/table/commands_test.go`, parte sentar: `Sit` coloca no primeiro lugar livre com 100 BB e lança um `buy_in`; com a mesa cheia devolve `ErrTableFull`; apelido igual por chave devolve `ErrNicknameTaken`; o mesmo guest já sentado recebe o lugar atual sem novo stack; quem senta durante a mão não entra nela; um guest `removed` recebe `ErrRemoved` (cenários 4 a 7, RF-008 a RF-011, RF-014) (depende de T023)
- [x] T027 Teste `internal/table/commands_test.go`, parte conexão e ações: a primeira mensagem de `Connect` é o `TableView` completo; `PlayerAction` com `ActionSeq` diferente devolve `ErrStale`; fora da vez devolve `poker.ErrNotYourTurn`; comando com erro não muda `stateSeq`, não manda visão e não grava; duas conexões do mesmo guest recebem o mesmo estado (cenário 17, RF-023; `contracts/table-api.md`, garantias 1 e 2) (depende de T026)
- [x] T028 Implementar `internal/table/commands.go`: erros sentinela de `contracts/table-api.md`, as structs de comando (`PlayerAction`, `SitBack`, `Rebuy`, `Leave`, `RemovePlayer`, `CloseTable`), `Outbound` (`TableView`, `Rejected`, `Closed`, `Removed`), `Sit`, `Connect` (fila de saída com buffer de 16; fila cheia fecha a conexão, R8), `Do` e o despacho em `run`, com `stateSeq` e envio da visão a cada conexão (depende de T025, T027)
- [x] T029 Teste `internal/table/lifecycle_test.go`, parte mãos seguidas: com 2 aptos a mão começa sozinha; o dealer avança ao próximo apto à esquerda e pula vagos, `sitting_out` e `busted`; com menos de 2 aptos a fase é `waiting`; depois do fim da mão vem `showdown_pause` e a próxima começa (com `synctest`, `ShowdownPause` = 3 s); `SaveBetweenHands` é chamado ao fim de cada mão com pilhas finais e lançamentos; quem termina com pilha 0 vira `busted` (cenários 9 a 11 e 19, parte 1; RF-012, RF-013, RF-015 a RF-017, RF-024) (depende de T028, T022)
- [x] T030 Implementar `internal/table/lifecycle.go`: aptos, `startHand` (`Shuffler`, `poker.NewHand`, `handSeq++`), fim da mão (pilhas, `busted`, aplicar `leaveAfterHand`/`removeAfterHand`, gravar), pausa do showdown com timer que manda comando à goroutine e descarta timers antigos pelo `handSeq` (depende de T029)
- [x] T031 Teste `internal/table/commands_test.go`, parte novo stack: `Rebuy` só funciona se `busted` (senão `ErrNotAllowedNow`), lança `buy_in` de 100 BB, volta a `active` e entra na próxima mão, sem limite de vezes (cenário 19, RF-026) (depende de T030)
- [x] T032 Implementar `Rebuy` em `internal/table/commands.go` e `internal/table/lifecycle.go` (depende de T031)

## Fase 4: Tempo da vez e ausência

Marco: o relógio de 20 s + 30 s age sozinho, e quem some fica "de fora" sem travar a mesa.

- [x] T033 Teste `internal/table/clock_test.go` (com `synctest`): a vez dura `TurnTime` e depois consome a reserva (`usingReserve = true`); a reserva enche de novo a cada mão; ao esgotar, o jogador passa se puder, senão desiste; agir a tempo cancela o timer, e um timer de vez antiga (`turnSeq`) é ignorado; `clock` na visão traz o tempo restante certo depois de uma reconexão no meio da vez (cenários 12, 13 e 16; RF-018, RF-019, RF-022) (depende de T030)
- [x] T034 Implementar `internal/table/clock.go`: `ActionClock`, `startTurn`, `onTurnTimer`, `onReserveTimer` e a ação automática via `Legal()`, ligados a `lifecycle.go` a cada mudança de vez (depende de T033)
- [x] T035 Teste em `internal/table/clock_test.go`: 2 mãos seguidas com tempo esgotado → `sitting_out` na terceira, sem cartas e sem blinds; agir a tempo zera a contagem; `SitBack` só se `sitting_out` (senão `ErrNotAllowedNow`) e entra na próxima mão; com todos desconectados, a mão termina sozinha pelas ações automáticas (cenários 14 e 15; RF-020, RF-021; caso de borda "todos desconectam") (depende de T034)
- [x] T036 Implementar `timeoutsInARow`, a passagem para `sitting_out` e o comando `SitBack` em `internal/table/clock.go`, `internal/table/lifecycle.go` e `internal/table/commands.go` (depende de T035)

## Fase 5: Sair, remover, fechar e conservação

Marco: a mesa tem começo, meio e fim, e nenhuma sequência de comandos cria ou some com ficha.

- [x] T037 Teste `internal/table/commands_test.go`, parte sair e remover: `Leave` durante a mão desiste na vez do jogador sem esperar o relógio, vaga o lugar ao fim da mão e lança `cash_out` da pilha final; `Leave` entre mãos é imediato; o mesmo guest volta com `Sit`, recebe novo `buy_in` e continua na mesma linha do placar; `RemovePlayer` de quem não é a criadora devolve `ErrNotHost`; o removido recebe `Removed`, vira `removed` e `Sit` devolve `ErrRemoved`; a criadora que saiu continua podendo remover e fechar (cenários 22 e 23; RF-030 a RF-032; casos de borda da criadora) (depende de T036)
- [x] T038 Implementar `Leave` e `RemovePlayer` em `internal/table/commands.go` e `internal/table/lifecycle.go` (depende de T037)
- [x] T039 Teste `internal/table/lifecycle_test.go`, parte fechar: `CloseTable` da criadora anula a mão em andamento (pilhas do início), lança `cash_out` de todos os sentados, manda `Closed` com o placar final a todos e grava `status = closed`; depois disso, todo comando devolve `ErrClosed`; com `synctest`, sem nenhuma conexão por `IdleClose` (30 min) a mesa fecha igual, e uma conexão que chega antes cancela o timer (cenários 24 e 25; RF-033 a RF-035) (depende de T038)
- [x] T040 Implementar o fechamento e o `idleTimer` em `internal/table/lifecycle.go` e `internal/table/commands.go` (depende de T039)
- [x] T041 Teste `internal/table/conservation_test.go`: 2 mil mãos (200 em `-short`) com 2 a 6 jogadores e ações aleatórias válidas, entremeadas com sentar, sair, rebuy, remover, tempo esgotado e `SitBack`. Depois de cada comando, `Σ stack + pote = Σ buy_in − Σ cash_out`; entre mãos, `Σ net = 0`; nenhuma pilha negativa; a mesa nunca trava (RF-028, RF-041; DoD "novo stack e placar com teste de conservação") (depende de T040)
- [x] T042 Teste `internal/table/log_test.go`: captura o `slog` (handler JSON num buffer) durante uma mão inteira até o showdown, com ação recusada e falha simulada do `memStore`, e falha se aparecer qualquer carta fechada no formato curto (RF-040, R9) (depende de T040)
- [x] T043 Ajustar os logs de `internal/table/*.go` para só `table_code`, `seat`, `action_type`, `hand_seq` e o erro, até o T042 passar (depende de T042)

## Fase 6: Registro, Postgres e queda do servidor

Marco: as mesas sobrevivem a um restart, e a mão em curso é anulada.

- [x] T044 Teste `internal/table/pgstore_test.go` (com `TEST_DATABASE_URL`): `CreateTable` + `SaveBetweenHands` + `LoadTable` fazem ida e volta do `Snapshot` inteiro; gravar o mesmo `Snapshot` duas vezes não duplica lançamentos; `LoadOpenTables` ignora mesas fechadas (R3, R4) (depende de T004, T021)
- [x] T045 Implementar `internal/table/pgstore.go`: `Store` sobre `internal/db`, com `SaveBetweenHands` numa transação `pgx` e `context.WithTimeout` de 5 s aplicado por quem chama (depende de T044)
- [x] T046 Teste `internal/table/registry_test.go`: `Create` gera código único (tenta de novo na colisão) e faz o guest criador ser `host` sem sentar; `Get` devolve `ErrNotFound`/`ErrClosed`; `Summary` traz `hostNickname` (`nil` se a criadora não está sentada), `occupied`, `startingStack`, `you` e o placar final para mesa fechada; `Load` sobe uma goroutine por mesa aberta; `Shutdown` para todas (`contracts/table-api.md`) (depende de T040, T022)
- [x] T047 Implementar `internal/table/registry.go`: `Registry` com `sync.Mutex` só no mapa, `NewRegistry`, `Load`, `Create`, `Get`, `Summary` e `Shutdown`, e a remoção da mesa do mapa quando ela fecha (depende de T046)
- [x] T048 Criar `internal/table/export_test.go` com `(*Table).Kill()`, que para a goroutine sem gravar (R17) (depende de T047)
- [x] T049 Teste `internal/table/crash_test.go` (com `TEST_DATABASE_URL`): cria uma mesa no `pgstore`, senta 3, joga 3 mãos, começa a quarta e age até o flop. Depois `Kill()`, um novo `Registry.Load` traz pilhas iguais às do início da quarta mão, os mesmos lugares e o mesmo placar, e uma nova mão começa sozinha (cenário 18; RF-025; DoD "derrubar o servidor no meio da mão") (depende de T045, T048)
- [x] T050 Ajustar `internal/table/lifecycle.go` se o T049 falhar, sem gravar nada no meio da mão (depende de T049)

## Fase 7: HTTP, WebSocket e mensagens

Marco: o servidor fala os contratos, e nenhuma mensagem nem erro vaza carta.

- [x] T051 Criar `internal/transport/message.go`: DTOs com tags JSON `camelCase` de `contracts/ws-protocol.md` e `contracts/http-api.md` (`TableStateMessage`, `ActionRejectedMessage`, `TableClosedMessage`, `RemovedMessage`, `ClientMessage`, `TableSummary`, `ScoreRow`, `ConfigResponse`, `ErrorResponse`), cartas como string curta, e `toTableState(table.TableView)`. Sem lógica de poker (depende de T025)
- [x] T052 Teste `internal/transport/message_test.go` (**antes de completar o T051**): para cada `type` (`table_state`, `action_rejected`, `table_closed`, `removed`) e para cada `ErrorResponse`, serializa em todas as fases de uma mão de 6 lugares e confere, por destinatário, que o JSON não contém nenhuma carta que ele não pode ver (`contracts/ws-protocol.md`, "Teste de vazamento"; DoD "teste de vazamento para cada tipo de mensagem") (depende de T051)
- [x] T053 Criar `tygo.yaml` (pacote `internal/transport` → `web/src/generated/messages.ts`, `int64` → `number`) e gerar o arquivo (depende de T051, T060)
- [x] T054 Criar `internal/transport/errors.go`: mapa de erros de `table` e `poker` para o status HTTP + `error` e para o `reason` do WebSocket, conforme os contratos (depende de T028)
- [x] T055 Teste `internal/transport/http_tables_test.go` (`httptest`, com `memStore`): um caso por linha de `contracts/http-api.md`. `GET /api/config`; `POST /api/tables` (201 e os 3 erros 400, cookie criado); `GET /api/tables/{code}` (200 com `you`, código em minúsculas e com hífen, 404 e 410 com placar); `POST /api/tables/{code}/seat` (200, idempotente, 400, 403, 404, 409 `table_full`/`nickname_taken`, 410) (cenários 1 a 8) (depende de T047, T054, T010)
- [x] T056 Implementar `internal/transport/http_tables.go` e `internal/transport/router.go` (chi: `/api`, `/ws`, `/healthz`, SPA com fallback para `index.html`) (depende de T055)
- [x] T057 Teste `internal/transport/ws_test.go` (`httptest` + cliente `coder/websocket`): sem cookie ou sem estar sentado → `close 4403`, mesa fechada → `4410`, inexistente → `4404`; o primeiro frame é `table_state`; `player_action` válido gera `table_state` para todos; `actionSeq` antigo → `action_rejected` `stale` só para quem mandou; reconectar devolve o estado completo; fechar a mesa manda `table_closed` e `close 4410`; fila de saída cheia fecha com 1008 (cenários 16, 17 e 24; R8) (depende de T056)
- [x] T058 Implementar `internal/transport/ws.go`: upgrade com verificação de origem padrão, goroutine de leitura (decodifica `ClientMessage` → `table.Do`), goroutine de escrita (lê o canal de `Connect`), ping a cada 20 s com timeout de 10 s, e códigos de fechamento do contrato (depende de T057)
- [x] T059 Ligar tudo em `cmd/server/main.go`: `account` com o segredo, `table.NewRegistry(pgstore, rules, CryptoShuffle, slog)`, `Registry.Load` na subida, `transport.Router` e `Registry.Shutdown` no encerramento (depende de T045, T047, T056, T058, T008)

## Fase 8: Front, base e lobby (Início, Criar mesa, Entrar na mesa)

Marco: no navegador, a pessoa cria uma mesa, copia o link e senta com um apelido.

- [x] T060 Criar o scaffold de `web/`: `package.json` (`packageManager` pnpm 12.30.1; React 19.3.1, React Router 8.5.5, Zustand 5.1.1, TanStack Query 5.108.9, Vite 8.4.5, `@vitejs/plugin-react` 6.4.0, TypeScript 6.0.3, Vitest 5.1.2, `@playwright/test` 1.66.1, ESLint 10.17.0, `typescript-eslint` 8.77.0, Prettier 3.10.3), `vite.config.ts` (proxy de `/api` e `/ws` para `:8080`), `tsconfig.json` estrito, `eslint.config.js` (sem `any`, sem promessa solta), `.prettierrc` e `index.html` (`lang="pt-BR"`)
- [x] T061 [P] Copiar `design/tokens.css` para `web/src/shared/styles/tokens.css` sem alterar valores, e criar `web/src/shared/styles/global.css` (fontes e base de `design/design-system.md`, "Tipografia" e "Cores") (depende de T060)
- [x] T062 [P] Criar `web/src/shared/api/client.ts` (fetch tipado com os tipos de `web/src/generated/`, erro `{error}` vira `ApiError` com `code`) e `web/src/shared/api/queries.ts` (`useConfig`, `useCreateTable`, `useTableSummary`, `useSeat` com TanStack Query) (depende de T053)
- [x] T063 Criar `web/src/app/main.tsx`, `web/src/app/providers.tsx` (`QueryClientProvider`) e `web/src/app/router.tsx` (`/` → `HomePage`, `/new` → `CreateTablePage`, `/m/:code` → `TableRoute`, que mostra `JoinTablePage` ou `TablePage` conforme `you.seated`) (R13) (depende de T060)
- [x] T064 [P] Componente `web/src/shared/components/Button.tsx` + `.module.css`, variantes `primary`, `light`, `secondary` e quadrado (`design/components.md#button`), com `Button.test.tsx` (depende de T061)
- [x] T065 [P] Componente `web/src/shared/components/TextInput.tsx` + `.module.css`, tamanhos `md` e `lg`, com rótulo, `maxLength` e mensagem de erro (`design/components.md#textinput`) (depende de T061)
- [x] T066 [P] Componente `web/src/shared/components/Panel.tsx` + `.module.css`, variantes `surface` e `felt` (`design/components.md#panel`) (depende de T061)
- [x] T067 [P] Componente `web/src/shared/components/TopBar.tsx` + `.module.css`, variante `guest` sem saldo e navegação em segunda linha no celular; só "Mesas" ativa nesta entrega (`design/components.md#topbar`) (depende de T061)
- [x] T068 [P] Componente `web/src/shared/components/MiniTable.tsx` + `.module.css`, com lugares legendados, lugar livre "+" e prévia "você" em âmbar (`design/components.md#minitable`), com `MiniTable.test.tsx` (depende de T061)
- [x] T069 [P] Componente `web/src/shared/components/DataTable.tsx` + `.module.css`, com ou sem linha destacada (`design/components.md#datatable`) (depende de T061)
- [x] T070 [P] Componente `web/src/shared/components/PlayingCard.tsx` + `.module.css`, frente e verso nos tamanhos de `design/screens/table.md` ("Componentes usados"), recebendo a carta curta (`"As"`) (`design/components.md#playingcard`), com `PlayingCard.test.tsx` (depende de T061)
- [x] T071 [P] Componente `web/src/shared/components/ChipStack.tsx` + `.module.css`, decompondo qualquer valor inteiro nas fichas de `design/design-system.md`, "Fichas" (`design/components.md#chipstack`), com `ChipStack.test.tsx` (depende de T061)
- [x] T072 Tela `web/src/features/lobby/HomePage.tsx` + `.module.css`: só a abertura, com "Criar mesa" e "Recebeu um convite?", e o campo que aceita link ou código e navega a `/m/:code`; sem "Mesas abertas" (`design/screens/home.md`) (depende de T063, T064, T065, T067, T068)
- [x] T073 Tela `web/src/features/lobby/CreateTablePage.tsx` + `.module.css`: nome (24), blinds pelo `useConfig` com "Cada um começa com X fichas.", slider de lugares, "Só com o link" fixo como texto, prévia `MiniTable`, painel "Mesa pronta. Chame o pessoal" com "Copiar link" → "Copiado" e "Ir para a mesa"; mudar uma opção volta ao rascunho; sem bots, "Qualquer pessoa" e "Só contas" (`design/screens/create-table.md`; RF-001, RF-002), com `CreateTablePage.test.tsx` (depende de T062, T063, T064, T065, T066, T068)
- [x] T074 Tela `web/src/features/lobby/JoinTablePage.tsx` + `.module.css`: "Tem um lugar para você", texto com `hostNickname` ou "Você foi chamado para…", apelido `lg` (12) com prévia na `MiniTable`, "Sentar na mesa" e a nota de fichas; estados "Mesa cheia", "Convite inválido ou mesa fechada" (com o placar final se houver e o link ao Início), "Já tem alguém com esse apelido" e "Você foi removido desta mesa"; sem o botão do Google (`design/screens/join-table.md`; RF-005 a RF-011; research, divergências), com `JoinTablePage.test.tsx` (depende de T062, T063, T064, T065, T067, T068, T069)

## Fase 9: Front, a mesa

Marco: a mesa joga de verdade no celular (em pé) e no computador (deitada), sem animação.

- [x] T075 Criar `web/src/shared/api/socket.ts`: abre `/ws/tables/{code}`, reconecta com espera de 0,5 s a 5 s, expõe o estado `connecting`/`open`/`reconnecting`/`closed` e o código de fechamento (`contracts/ws-protocol.md`, "Conexão") (depende de T053)
- [x] T076 Teste `web/src/features/table/tableStore.test.ts`: um `table_state` **substitui** o estado inteiro; `action_rejected` guarda o motivo sem mudar o estado; `table_closed` e `removed` mudam a fase; `actionSeq` enviado é sempre o `stateSeq` atual (R13, princípio 6) (depende de T053)
- [x] T077 Implementar `web/src/features/table/tableStore.ts` (Zustand) e `web/src/features/table/useTableSocket.ts` (liga `socket.ts` ao store e expõe `send(command)`) (depende de T075, T076)
- [x] T078 [P] Teste + implementação `web/src/features/table/handName.ts` / `handName.test.ts`: texto pt-BR de `category` + `ranks` ("dois pares, reis e setes", "um par de reis", "sequência até o 5") e frases de vitória ("Você venceu 3.375 com …", "Duda leva …", juntadas com ". ") (`design/screens/table.md`, "Showdown"; R13) (depende de T053)
- [x] T079 [P] Criar `web/src/features/table/labels.ts`: textos pt-BR das ações ("Pagou 200", "Passou", "Desistiu", "All-in"), dos `reason` de `action_rejected` e dos status ("De fora") (depende de T053)
- [x] T080 Componente `web/src/features/table/components/TableTop.tsx` + `.module.css`: perspectiva, rail, feltro, cinco lugares de carta comunitária, botão do dealer e cadeiras decorativas, nas medidas de computador e celular e com a troca de composição de `design/screens/table.md` ("Perspectiva"; tokens de `design/tokens.css`) (depende de T061)
- [x] T081 [P] Componente `web/src/features/table/components/PlayerSeat.tsx` + `.module.css`: variantes `desktop`, `mobile` e a barra do próprio jogador; pilha, "All-in", desistiu, etiqueta da última ação, "De fora", "Sai após a mão", desconectado e anel `--ring-turn` em quem tem a vez (`design/components.md#playerseat`; `design/screens/table.md`, "Estados"), com `PlayerSeat.test.tsx` (depende de T061, T070, T079)
- [x] T082 [P] Componente `web/src/features/table/components/EmptySeat.tsx` + `.module.css`: pílula "Lugar vago" com `--ring-ghost`, que copia o convite ao tocar (RF-037; research, divergências; `design/screens/table.md`, "Lugar vazio") (depende de T061)
- [x] T083 [P] Componente `web/src/features/table/components/PotDisplay.tsx` + `.module.css` (desktop e mobile), com o total e os potes laterais (`design/components.md#potdisplay`) (depende de T071)
- [x] T084 [P] Componente `web/src/features/table/components/TurnClock.tsx` + `.module.css`: barra que esvazia a partir de `turnRemainingMs`, muda para `#FF7A5C` na reserva e é recalculada a cada `table_state` (RF-018; `design/design-system.md`, "Movimento") (depende de T061)
- [x] T085 Componente `web/src/features/table/components/ActionBar.tsx` + `.module.css` (desktop e mobile): botões só de `you.legal.types`; "Pagar X" / "All-in X"; slider de `minTo` a `maxTo` com atalhos "Meio pote" e "Pote" limitados ao intervalo do servidor; envia `player_action` com `actionSeq` (`design/components.md#actionbar`; RF-038). Teste `ActionBar.test.tsx` confere que nenhum botão aparece fora de `legal` (depende de T064, T077, T079)
- [x] T086 [P] Componente `web/src/features/table/components/ScoreboardPanel.tsx` + `.module.css`: `DataTable` com apelido, stacks, pilha e saldo +/−, linha do próprio jogador destacada, aberto pelo botão "Placar" (RF-027, RF-029) (depende de T069)
- [x] T087 [P] Componente `web/src/features/table/components/HostSeatDialog.tsx` + `.module.css`: diálogo "Tirar da mesa" ao tocar na placa de outro jogador, só para a criadora, que envia `remove_player`; e confirmação "Fechar mesa", que envia `close_table` (RF-032, RF-033; research, divergências) (depende de T064, T077)
- [x] T088 [P] Componentes `web/src/features/table/components/RebuyPanel.tsx`, `SitOutBanner.tsx` e `ClosedNotice.tsx` (+ `.module.css`): novo stack de 100 BB para `busted` (`rebuy`), "Voltar ao jogo" para `sitting_out` (`sit_back`), e "Mesa fechada" com o placar final, mais o aviso de removido (RF-021, RF-026, RF-035) (depende de T064, T069, T077)
- [x] T089 Tela `web/src/features/table/TablePage.tsx` + `.module.css`: topo (nome, blinds, "Copiar convite" → "Link copiado", "Placar", "Sair da mesa", e no celular "Convidar" com menu para "Placar", "Sair" e, para a criadora, "Fechar mesa"); lugares girados para o próprio jogador ficar no lugar 0 da tela; cartas, apostas, pote e aviso central ("Esperando jogadores", resultado da mão); "Reconectando…"; desenho direto do estado sem animação (`design/screens/table.md`; RF-036, RF-039) (depende de T077, T078, T080 a T088)
- [x] T090 Teste `web/src/features/table/TablePage.test.tsx`: com `table_state` de exemplo (pré-flop na vez, showdown, `waiting`, `busted`, `sitting_out`, fechada), cada estado mostra os elementos esperados e nenhuma carta além das recebidas (depende de T089)

## Fase 10: Ponta a ponta, binário, CI e deploy

Marco: o mesmo binário roda localmente, no CI e no Render, e os amigos jogam no ambiente de teste.

- [x] T091 Criar `web/embed.go` (`package web`, `//go:embed all:dist`) e servir o SPA embutido em `internal/transport/router.go`, com fallback para `index.html` (R14) (depende de T056, T060)
- [x] T092 Criar `web/playwright.config.ts` (sobe `go run ./cmd/server` com o build do front e o Postgres de `TEST_DATABASE_URL`, e tempos curtos via variáveis de `Rules`) (depende de T059, T091)
- [x] T093 Teste `web/e2e/private-table.spec.ts`, com dois contextos de navegador e um viewport de celular (390×844): criar, a criadora senta, o convidado entra pelo link, apelido repetido é recusado, mão jogada até o fim, a próxima começa sozinha, ação de uma aba antiga é recusada, `context.setOffline(true/false)` no meio da vez devolve o mesmo lugar e estado, fechar a aba e voltar, tempo esgotado passa ou desiste, placar soma zero, a criadora fecha a mesa (cenários 1 a 4, 7, 9, 10, 12, 13, 16, 17, 20, 24; DoD) (depende de T092)
- [x] T094 [P] Criar `Dockerfile` multi-stage (Node 26.15.1 + pnpm → `web/dist`; Go 1.27.5 → binário `CGO_ENABLED=0`; `gcr.io/distroless/static` final) e `.dockerignore` (R14) (depende de T091)
- [x] T095 Atualizar `.github/workflows/ci.yml`: job `go` com service `postgres:18.7` e `TEST_DATABASE_URL`, `go test -race ./...`, `golangci-lint`, `sqlc diff` e `tygo generate` + `git diff --exit-code`; job `web` com `pnpm install --frozen-lockfile`, lint, `tsc --noEmit`, Vitest e `vite build`; job `e2e` com Postgres e Playwright; job `build` com `docker build` (R15; roadmap, "CI e deploy") (depende de T006, T053, T093, T094)
- [x] T096 Criar `render.yaml` (Blueprint): `pokerbagres-staging` (web service Docker, `autoDeployTrigger: checksPass` na `main`, Postgres 18 de teste) e `pokerbagres` (deploy manual, Postgres 18 em plano pago com backup); `GUEST_COOKIE_SECRET` com `generateValue`, `DATABASE_URL` com `fromDatabase`, `healthCheckPath: /healthz`, 1 instância sem autoscaling (R16) (depende de T094)
- [ ] T097 Registrar em `specs/002-private-table/research.md` (R16) os nomes dos serviços criados, as URLs `*.onrender.com`, os planos escolhidos e a política de backup, conferidos no painel no dia do deploy (depende de T096)
- [ ] T098 Deploy no ambiente de teste e roteiro de `specs/002-private-table/quickstart.md` jogado por pelo menos duas pessoas em aparelhos diferentes, com pelo menos 50 mãos seguidas sem erro (DoD) (depende de T095, T096)
- [ ] T099 Deploy em produção do mesmo commit testado e partida curta de conferência (DoD) (depende de T098)
- [x] T100 [P] Atualizar `CLAUDE.md`, seção "Comandos úteis" (`docker compose up -d db`, `go run ./cmd/server`, `pnpm --dir web dev`, testes com `TEST_DATABASE_URL`, Playwright, `sqlc generate`, `tygo generate`), e o texto de "Situação" (depende de T059, T093)
- [ ] T101 [P] Atualizar o status da entrega 2 em `docs/roadmap.md` e a coluna "Status" das 4 telas em `design/manifest.md` (depende de T099)
- [ ] T102 Conferir cada item da "Definição de Pronto" de `specs/002-private-table/spec.md`, marcando com a evidência (teste ou passo do quickstart) (depende de T041, T049, T052, T093, T099, T100)

## Dependências

- **Fase 1 → todas**: T002–T004 (banco e sqlc) antes do T044 (pgstore); T005 antes do T014 (x/text). O T007 depende do T012 (Fase 2): faça o T011/T012 cedo.
- **Fase 2 → Fase 3**: o T023 (`Table`) precisa de `rules`, `nickname`, `code`, `shuffle` e `ledger` (T012, T014, T016, T018, T020). O T010 (cookie) só é preciso no T055.
- **Fase 3**: T021 → T022/T023 → T024 → T025 → T026 → T027 → T028 → T029 → T030 → T031 → T032. O `view_test.go` (T024) é escrito antes do `view.go` (T025).
- **Fase 4** depende do T030; **Fase 5** depende da Fase 4 (sair desiste "na vez" usa o relógio, e a conservação mistura tempo esgotado).
- **Fase 6**: T044/T045 só precisam das Fases 1 e 3 (T004, T021) e podem andar junto com as Fases 4 e 5; T046–T050 dependem da Fase 5.
- **Fase 7**: T051/T052 só precisam do T025; T053 precisa também do scaffold do front (T060). T055–T059 dependem do Registry (T047).
- **Fase 8**: o T060 pode começar logo depois da Fase 1. Os componentes compartilhados (T064–T071) dependem só dos tokens (T061). As páginas dependem dos tipos gerados (T053, pela T062).
- **Fase 9** depende do T053 e dos componentes compartilhados. O T089 junta T077–T088.
- **Fase 10**: o e2e (T093) precisa do servidor completo (T059) e da mesa no front (T089, via T092). O deploy (T098/T099) precisa do CI verde (T095).

## Exemplo de execução em paralelo

```
# Fase 2: oito arquivos independentes (testes primeiro, depois implementação, em pares):
Tarefa: "T009 Teste internal/account/guest_test.go"
Tarefa: "T011 Teste internal/table/rules_test.go"
Tarefa: "T013 Teste internal/table/nickname_test.go"
Tarefa: "T015 Teste internal/table/code_test.go"
Tarefa: "T017 Teste internal/table/shuffle_test.go"
Tarefa: "T019 Teste internal/table/ledger_test.go"

# Fase 8: componentes compartilhados, cada um no seu arquivo, depois do T061:
Tarefa: "T064 Button.tsx"   Tarefa: "T065 TextInput.tsx"  Tarefa: "T066 Panel.tsx"
Tarefa: "T067 TopBar.tsx"   Tarefa: "T068 MiniTable.tsx"  Tarefa: "T069 DataTable.tsx"
Tarefa: "T070 PlayingCard.tsx"  Tarefa: "T071 ChipStack.tsx"

# Fase 9: peças da mesa que não dependem umas das outras:
Tarefa: "T078 handName.ts"  Tarefa: "T079 labels.ts"  Tarefa: "T082 EmptySeat.tsx"
Tarefa: "T083 PotDisplay.tsx"  Tarefa: "T084 TurnClock.tsx"  Tarefa: "T086 ScoreboardPanel.tsx"
```

## Notas

- `[P]` = arquivos diferentes, sem dependências entre as tarefas marcadas. As tarefas que mexem em `commands.go`, `lifecycle.go` ou `clock.go` são sequenciais.
- Caminhos de arquivo/pasta e identificadores nas tarefas sempre em **inglês**; a descrição fica em português.
- Verificar que cada teste falha antes de implementar o código correspondente.
- Commitar após cada tarefa concluída, pelo `/commit`.
- Tarefa de UI: valores visuais só de `design/tokens.css` (copiado em `web/src/shared/styles/tokens.css`); o arquivo de design que governa a tarefa está citado nela.
- `SeatDots` e `Chip` (avulsa) não são usados nesta entrega e não têm tarefa.
