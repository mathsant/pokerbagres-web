# Tarefas: Bots

**Entrada**: `plan.md`, `research.md`, `data-model.md`, `contracts/ws-protocol.md`, `contracts/http-api.md`, `contracts/table-api.md`, `quickstart.md` de `specs/003-table-bots/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si). Sem `[P]` = sequencial (mesmo arquivo ou depende de outra tarefa).

Caminhos conforme `.specify/memory/architecture.md`.

- **Testes Go**: em tabela, ao lado do código, com `-race`.
- **TDD**: toda tarefa "Teste" é escrita e roda **falhando** antes da implementação que a satisfaz. Isso é obrigatório para `internal/bot`, para a visão por jogador e para as mensagens (constituição, "Fluxo de Desenvolvimento").
- **Tempo**: testes de tempo usam `testing/synctest`.
- **Banco**: testes com banco usam `TEST_DATABASE_URL` e pulam sem ela.
- **Motor**: `internal/poker` não é tocado.

## Fase 1: Fundação (banco e configuração)

Marco: a migration 00002 vai e volta, o sqlc gera as colunas novas, e o servidor lê os valores `BOT_*`.

- [x] T001 Criar `db/migrations/00002_add_table_bots.sql` com as colunas `bot_level`, `sat_seq`, `exit_after_hand` e `played`, o status `waiting` e um `-- +goose Down` que funciona (`data-model.md`, "Migration"). Antes, conferir com `\d table_players` o nome real da restrição de status.
- [x] T002 Estender `db/migrations/migrations_test.go`: Up → Down até 0 → Up passa com 00002; o check recusa `bot_level = 'expert'` e aceita `status = 'waiting'`; o Down apaga as linhas `waiting` (depende de T001).
- [x] T003 Incluir as quatro colunas novas em `UpsertTablePlayer` e `ListTablePlayers` (`db/queries/tables.sql`) e regenerar `internal/db/` com `sqlc generate` (depende de T001).
- [x] T004 [P] Teste `internal/table/rules_test.go`: `Validate` aceita os padrões novos e recusa `BotThinkMin <= 0`, mínimo > máximo, máximo ≥ `TurnTime`, `BotStackBB <= 0`, `len(BotNames) < MaxSeats`, nome de bot que não é um apelido válido e dois nomes com a mesma chave (research B13, B14).
- [x] T005 Implementar em `internal/table/rules.go` os campos `BotThinkMin`, `BotThinkMax`, `BotStackBB` e `BotNames`, com os padrões de `data-model.md` e a validação (depende de T004).
- [x] T006 Ler `BOT_THINK_MIN`, `BOT_THINK_MAX`, `BOT_STACK_BB` e `BOT_NAMES` (separados por vírgula) em `cmd/server/config.go`, com casos novos em `cmd/server/config_test.go` (depende de T005).
- [x] T007 [P] Acrescentar as variáveis `BOT_*`, comentadas e com os padrões, em `.env.example` e `render.yaml` (depende de T006).

## Fase 2: Bot puro (`internal/bot`)

Marco: `bot.Decide` escolhe sempre uma ação válida a partir só da visão do jogador, e a simulação prova que Difícil > Médio > Fácil. Não depende da Fase 1.

- [x] T008 [P] Teste `internal/bot/purity_test.go`, no molde de `internal/poker/purity_test.go`. Arquivos que não são de teste só importam `internal/poker`, `internal/poker/card`, `internal/poker/eval`, `math/rand/v2` e a biblioteca padrão. Ficam proibidos `net`, `time`, `log`, `crypto/rand`, `os` e `database/` (research B1).
- [x] T009 [P] Teste `internal/bot/level_test.go`: `ParseLevel` aceita `easy`, `medium` e `hard` e recusa o resto com `ErrInvalidLevel`.
- [x] T010 Implementar `internal/bot/level.go`: `Level`, as constantes, `ParseLevel`, `ErrInvalidLevel` e a tabela `params` por nível (research B3) (depende de T009).
- [x] T011 [P] Teste `internal/bot/equity_test.go`, com semente fixa:
  - AA contra 1 oponente no pré-flop dá ~0,85 (±0,05);
  - a melhor mão possível no river dá 1,0;
  - a função nunca recebe nem usa carta fora de `HoleCards` próprios e `Board`.
- [x] T012 Implementar `internal/bot/equity.go`: Monte Carlo sobre as cartas que o bot não vê (o baralho sem as próprias e as da mesa), com `eval`, N simulações e `*rand.Rand` (depende de T010, T011).
- [x] T013 Teste `internal/bot/decide_test.go` (depende de T010):
  - para visões de exemplo em todas as ruas, a ação está em `Legal.Types`, e `Bet`/`Raise` ficam dentro de `[MinTo, MaxTo]`;
  - fallbacks: `raise` sem `Raise` permitido vira `call`/`check`, e `call` sem `Call` vira `check`;
  - mão muito fraca diante de aposta grande desiste em `hard`;
  - em 1.000 decisões com a mesma visão e sementes diferentes, `hard` aposta com mão forte mais vezes que `easy`.
- [x] T014 Implementar `internal/bot/decide.go`: `Decide(view, level, rng)`, com oponentes vindos de `InHand`, aumentos da rua vindos de `History`, pot odds, medo, blefe e tamanho arredondado ao small blind (research B3; `contracts/table-api.md`) (depende de T012, T013).
- [x] T015 Teste `internal/bot/sim_test.go` (depende de T014):
  - `TestSimValidity`: os três níveis misturados em mesas de 2 a 6 lugares, com baralho e sorteio de semente fixa e só `poker.NewHand` + `Decide`. Toda ação passa em `hand.Apply`, e as fichas se conservam a cada mão.
  - `TestSimRanking`: mãos espelhadas heads-up, Difícil × Médio e Médio × Fácil; o mais forte termina com saldo positivo.
  - Tamanho padrão de 2.000 mãos/pares; com `BOT_SIM=full`, 100.000 mãos e 20.000 pares (research B15).
- [x] T016 Rodar `BOT_SIM=full go test ./internal/bot -run Sim -v` e, se o ranking falhar, ajustar só a tabela `params` de `internal/bot/level.go`, registrando o ajuste em `research.md` (B3) (depende de T015).

## Fase 3: Bot na mesa (adicionar, jogar, mudar e remover)

Marco: na `Table`, a criadora adiciona, troca o nível e remove bots, as mudanças valem na próxima mão, e o bot joga sozinho em 1 a 4 s com a mesma visão de um jogador.

- [x] T017 Acrescentar `Bot *BotInfo`, `SatSeq`, `Played` e `exitAfterHand` a `Player` em `internal/table/table.go`, e um gerador de bots (`botRand *rand.Rand`) a `Table`. Acrescentar os campos novos a `PlayerRecord` em `internal/table/store.go`. Incluir as quatro colunas em `snapshot()`/`newTable`, gravando `bot_level` já com `nextLevel` aplicado (`data-model.md`; research B6, B11) (depende de T003, T005, T010).
- [x] T018 Ligar as colunas novas em `internal/table/pgstore.go` e em `internal/table/tabletest/memstore.go`, com um caso em `internal/table/pgstore_test.go`: um bot e uma pessoa `waiting` vão e voltam do banco iguais (depende de T017).
- [x] T019 Teste `internal/table/view_test.go` (**antes do código**):
  - mesa de 6 lugares com 3 bots, para cada vez de bot, a entrada de `Decide` capturada por um decisor falso é `reflect.DeepEqual` a `hand.View(seat)` e não contém carta fechada de outro lugar (research B2; garantia 5);
  - `SeatView.Bot`, `JoiningNextHand` e `LeavingAfterHand` de bot, `WaitingCount`, e `you.status = waiting` com visão pública;
  - nenhuma carta fechada de bot aparece para pessoa alguma antes de o motor revelar.

  (depende de T017)
- [x] T020 Implementar em `internal/table/view.go` os campos `SeatView.Bot` (`BotSeatView{Level}`), `SeatView.JoiningNextHand`, `TableView.WaitingCount` e `LeavingAfterHand` para bots com `exitAfterHand`. Por ora, "vai ceder" fica falso e é completado no T033 (depende de T019).
- [x] T021 Teste `internal/table/bots_test.go`, parte comandos (cenários 4–11; garantias 1–4):
  - `AddBot` num lugar vago senta o bot com `buy_in` de `BotStackBB` e `SatSeq` = seq do lançamento;
  - lugar ocupado ou fora da mesa → `ErrInvalidSeat`, e nível inválido → `bot.ErrInvalidLevel`;
  - de quem não é a criadora → `ErrNotHost`, e o estado não muda;
  - bot adicionado na mão não recebe cartas nela;
  - `SetBotLevel` na mão só vale na próxima, e duas trocas deixam a última;
  - `RemoveBot` na mão marca a saída, o bot joga até o fim sem desistir de propósito e sai com `cash_out`;
  - `KeepBot` desfaz a saída; fora de mão, `RemoveBot` sai na hora;
  - toda mudança chama `SaveBetweenHands`.

  (depende de T017)
- [x] T022 Implementar `internal/table/bots.go` (`addBot`, `setBotLevel`, `removeBot`, `keepBot`, id sintético `bot:` e sorteio do nome entre `BotNames` livres) e os comandos `AddBot`, `SetBotLevel`, `RemoveBot` e `KeepBot` em `internal/table/commands.go`, como comandos da criadora no `do`. Em `internal/table/lifecycle.go`, aplicar `nextLevel` e `exitAfterHand` em `endHand` (research B6, B7, B13) (depende de T020, T021).
- [x] T023 Teste `internal/table/bots_test.go`, parte nomes e novo stack (cenário 15; garantia 8; casos de borda):
  - nomes sorteados nunca repetem a chave de alguém sentado;
  - uma pessoa com apelido "dourado" é recusada com `ErrNicknameTaken` enquanto o bot Dourado está sentado;
  - um bot com pilha 0 no fim da mão recebe outro `buy_in` de `BotStackBB`, joga a próxima e mantém o `SatSeq`.

  (depende de T022)
- [x] T024 Implementar em `internal/table/lifecycle.go` o novo stack automático do bot em `endHand`, garantir que bots nunca viram `busted` nem `sitting_out`, e marcar `Played = true` ao dar as cartas (depende de T023).
- [x] T025 Teste `internal/table/botturn_test.go` (com `synctest` e decisor injetável; cenários 12–14; garantias 6 e 7):
  - a ação do bot é aplicada entre `BotThinkMin` e `BotThinkMax` depois do início da vez;
  - um decisor que nunca responde deixa o relógio esgotar (passa ou desiste), e a mesa segue;
  - uma resposta que chega depois da vez (`turnSeq` antigo) é descartada;
  - o bot não acumula `TimeoutsInARow`;
  - uma mão inteira só com bots e uma pessoa que age termina sem travar.
- [x] T026 Implementar `runBot` em `internal/table/bots.go` e chamá-lo de `startTurn` em `internal/table/clock.go`. Ele copia a visão e o nível, sorteia o tempo e o gerador filho, decide numa goroutine, espera o que falta e manda a ação com `t.post`, checando `t.clock == c && c.turnSeq == seq`. Ação recusada pelo motor cai em `autoAct` (passa ou desiste). O decisor é um campo `decide func(poker.PlayerView, bot.Level, *rand.Rand) poker.Action` de `Table`, com `bot.Decide` como padrão (research B4, B5) (depende de T024, T025, T014).
- [x] T027 Teste `internal/table/lifecycle_test.go`, parte pausa (cenários 19–21; RF-024; garantia 10):
  - com 3 bots e nenhuma pessoa apta (só `sitting_out` ou `busted`), nenhuma mão começa e a fase fica `waiting`;
  - quando a pessoa volta ao jogo ou pega outro stack, a mão começa;
  - pessoa e bot heads-up jogam.

  (depende de T026)
- [x] T028 Implementar em `maybeStartHand` (`internal/table/lifecycle.go`) a exigência de pelo menos 1 pessoa apta (research B12) (depende de T027).
- [x] T029 [P] Teste `internal/table/ledger_test.go` (cenários 22 e 23; RF-014; research B10):
  - `ScoreRow.IsBot` vem preenchido;
  - um bot adicionado e removido antes de jogar não aparece;
  - um bot que jogou e saiu aparece com a pilha final;
  - uma pessoa `waiting` sem `buy_in` não aparece;
  - `Σ net = 0` com tudo isso.

  (depende de T017)
- [x] T030 Implementar `ScoreRow.IsBot` e as omissões em `buildScoreboard` (`internal/table/ledger.go`) (depende de T029).

## Fase 4: Mesa cheia, um bot cede o lugar

Marco: quem chega com a mesa cheia espera (`waiting`) e senta no lugar do último bot que entrou, ao fim da mão.

- [x] T031 Teste `internal/table/seating_test.go` (cenários 16–18; RF-021 a RF-023; garantia 9; casos de borda):
  - com a mesa cheia e k bots, as k primeiras pessoas recebem `waiting = true` e a k+1-ésima, `ErrTableFull`;
  - entre mãos, a pessoa senta na hora, no lugar do bot com maior `SatSeq`;
  - na mão, o bot escolhido mostra `LeavingAfterHand` e sai em `endHand`, com `cash_out` do bot e `buy_in` da pessoa;
  - a criadora remove o bot escolhido: a pessoa fica com aquele lugar e nenhum outro bot sai;
  - a pessoa que espera sai antes do fim: o bot fica;
  - `Connect` de quem espera recebe a visão pública com `you.seat = -1`;
  - apelido igual ao de quem espera é recusado.
  
  (depende de T030)
- [x] T032 Implementar `internal/table/seating.go`: `canSit`, a fila `waiting` em ordem de chegada, `seatWaiting()` (aplica as saídas e senta cada `waiting` em lugar vago ou no do bot de maior `SatSeq`) e `yieldingBots()` para a visão (research B8, B9; `data-model.md`, "Pessoa esperando lugar") (depende de T031).
- [x] T033 Ligar `seating.go` em `internal/table/commands.go` e `internal/table/lifecycle.go`:
  - `Sit` passa a devolver `(seat, waiting, err)`;
  - `Connect` aceita quem espera;
  - `Leave` de quem espera só tira da fila;
  - `seatWaiting()` roda em `endHand`, em `sit`, em `doLeave` e nos comandos de bot entre mãos;
  - `view.go` marca `LeavingAfterHand` nos bots de `yieldingBots()`.
  
  (depende de T032)

## Fase 5: Criar mesa com bots, persistência e queda

Marco: a mesa nasce com bots, e uma queda no meio da mão não perde nenhuma mudança pendente.

- [x] T034 Teste `internal/table/registry_test.go` (cenários 1–3; RF-001, RF-002):
  - `Create` com `Bots: 4, BotLevel: medium` deixa 4 bots sentados nos primeiros lugares, com `buy_in`, e a mesa em `waiting`;
  - `Bots` fora de 0 a `Seats − 1` → `ErrInvalidBots`, e nível inválido → `bot.ErrInvalidLevel`;
  - `Summary` traz `CanSit`, `ReplacesBot`, `Players[].IsBot` e `You.Waiting`, para mesa com vaga, cheia com bot e cheia sem bot.
  
  (depende de T033)
- [x] T035 Implementar em `internal/table/registry.go`: `CreateConfig.Bots`/`BotLevel`, `ErrInvalidBots`, criação dos bots pela goroutine da mesa logo depois de `run`, `Summary` com os campos novos (`contracts/table-api.md`, `contracts/http-api.md`) (depende de T034).
- [x] T036 Teste `internal/table/crash_test.go` (Postgres; caso de borda de queda; RF-027; garantia 12). Matar a goroutine no meio da mão com:
  - um bot marcado para sair;
  - outro com nível trocado;
  - uma pessoa `waiting`.

  Depois do `Registry.Load`: as pilhas voltam ao início da mão, o bot marcado saiu, o nível novo vale e a pessoa está sentada no lugar certo.
  
  (depende de T035, T018)
- [x] T037 Implementar em `newTable`/`run` (`internal/table/table.go`): ao carregar, aplicar `exit_after_hand` e rodar `seatWaiting()` antes de `maybeStartHand` (research B11) (depende de T036).
- [x] T038 Estender `internal/table/conservation_test.go`: milhares de mãos aleatórias com bots. No meio delas: adicionar, trocar, remover e manter bots, pessoas esperando, novos stacks automáticos, saídas e tempos esgotados. `Σ stack + pote = Σ buy_in − Σ cash_out` depois de todo comando e `Σ net = 0` entre mãos (RF-015; garantia 11) (depende de T037).
- [x] T039 [P] Estender `internal/table/log_test.go`: o registro de uma mão com bots, incluindo as decisões deles, não contém nenhuma carta (RF-028) (depende de T026).
- [x] T040 Estender `internal/table/lifecycle_test.go`: uma mesa só com bots e nenhuma pessoa conectada fecha depois de `IdleClose` (com `synctest`; garantia 13) (depende de T028).

## Fase 6: Transporte (HTTP, WebSocket e tipos)

Marco: os contratos de `contracts/ws-protocol.md` e `contracts/http-api.md` funcionam ponta a ponta no servidor, e o front recebe os tipos novos.

- [x] T041 Teste `internal/transport/message_test.go` (**antes do código**; `contracts/ws-protocol.md`, "Teste de vazamento"):
  - para uma mesa de 6 lugares com bots e uma pessoa `waiting`, em todas as fases, nenhum JSON de `table_state` para qualquer destinatário contém carta fechada de outro lugar;
  - o JSON traz `bot`, `joiningNextHand`, `waitingCount` e `isBot`;
  - os erros dos comandos novos não têm carta.
  
  (depende de T035)
- [x] T042 Implementar em `internal/transport/message.go` os DTOs `Seat.Bot` (`BotSeat{Level}`), `Seat.JoiningNextHand`, `TableStateMessage.WaitingCount` e `ScoreRow.IsBot`. Também: `ClientMessage` com `add_bot`/`set_bot_level`/`remove_bot`/`keep_bot` e `level`; `CreateTableRequest.Bots`/`BotLevel`; `TableSummary.CanSit`/`ReplacesBot`; `SummarySeat.IsBot`; `SummaryYou.Waiting`; `SeatResponse.Waiting`; `ConfigResponse.BotLevels`/`BotStackBB`; o status `waiting` em `PlayerStatus`. Regenerar `web/src/generated/messages.ts` com `tygo generate` (depende de T041).
- [x] T043 [P] Acrescentar `invalid_bots` e `invalid_level` (de `ErrInvalidBots` e `bot.ErrInvalidLevel`) em `internal/transport/errors.go`, com caso em `internal/transport/errors_test.go` se existir, senão em `http_tables_test.go` (depende de T042).
- [x] T044 Teste `internal/transport/ws_test.go`:
  - `add_bot`, `set_bot_level`, `remove_bot` e `keep_bot` da criadora mudam o estado;
  - os mesmos comandos vindos de outra pessoa recebem `action_rejected` com `not_host`;
  - `level` inválido → `invalid_level`;
  - quem espera conecta e recebe `you.status = "waiting"`.
  
  (depende de T042)
- [x] T045 Implementar os comandos novos em `internal/transport/ws.go` e o aceite de conexão para `waiting` (depende de T044).
- [x] T046 Teste `internal/transport/http_tables_test.go`:
  - `POST /api/tables` com `bots`/`botLevel` e os erros `invalid_bots`/`invalid_level`;
  - `GET /api/config` com `botLevels` e `botStackBB`;
  - `GET /api/tables/{code}` com `canSit`, `replacesBot`, `players[].isBot` e `you.waiting`;
  - `POST /seat` respondendo `{seat: -1, waiting: true}`, e `table_full` só sem bot que possa ceder.
  
  (depende de T043)
- [x] T047 Implementar em `internal/transport/http_tables.go` os campos e respostas do T046 (depende de T046).
- [x] T048 ~~Ligar em `cmd/server/main.go` o `BotRand`~~. Sem mudança em `main.go`: cada mesa cria o próprio gerador `math/rand/v2` PCG com semente de `crypto/rand` (`newBotRand`, research B4), e `NewRegistry` não ganhou parâmetro (decidido no `/implement`; ver `contracts/table-api.md`) (depende de T035, T006).

## Fase 7: Front

Marco: a criadora cria a mesa com bots e mexe neles pela mesa, todos veem o selo "bot", e quem chega com a mesa cheia espera a próxima mão.

- [x] T049 [P] Componente `web/src/shared/components/BotBadge.tsx` + `.module.css`: selo "bot" com as cores e o tamanho de `design/screens/table.md` ("Bot"), tamanho menor no celular e tokens de `web/src/shared/styles/tokens.css`. Inclui `BotBadge.test.tsx` (depende de T042).
- [x] T050 [P] Variante `square` (48×48, "−"/"+") em `web/src/shared/components/Button.tsx` + `Button.module.css`, com caso em `Button.test.tsx` (`design/components.md#button`, "Observações de implementação").
- [x] T051 [P] Em `web/src/features/table/labels.ts`, acrescentar os níveis em pt-BR ("Fácil", "Médio", "Difícil"), "Entra na próxima" e os textos dos `reason` novos (`invalid_level`), com casos em `labels.test.ts` (depende de T042).
- [x] T052 Tela `web/src/features/lobby/CreateTablePage.tsx` (`design/screens/create-table.md`; RF-001):
  - "Bots para completar" com `Button` `square` −/+, de 0 a lugares − 1, recalculado quando os lugares mudam;
  - "Nível dos bots" no controle segmentado só com 1 bot ou mais;
  - prévia `MiniTable` com os bots legendados "bot";
  - envio de `bots`/`botLevel`.

  Atualizar `CreateTablePage.test.tsx` e remover a asserção antiga de "sem bot" (depende de T050, T051).
- [x] T053 Tela `web/src/features/lobby/JoinTablePage.tsx` (`design/screens/join-table.md`; RF-009, RF-021):
  - selo `BotBadge` nos jogadores bot;
  - "Mesa cheia" por `canSit`;
  - com `replacesBot`, o aviso de que entra na próxima mão no lugar de um bot e o botão "Sentar na próxima mão";
  - depois de `seat` com `waiting`, vai para a mesa.

  Em `web/src/app/router.tsx`, mostrar a mesa com `seated || waiting`. Atualizar `JoinTablePage.test.tsx` e `router.test.tsx` (depende de T049, T051).
- [x] T054 Componente `web/src/features/table/components/PlayerSeat.tsx`, `design/components.md#playerseat`, estado `isBot` (RF-009, RF-011):
  - selo sempre visível, inclusive no celular (research, divergência 6);
  - rótulo acessível "<nome>, bot nível <nível>, <pilha> fichas. Mudar ou remover" para a criadora (sem "Mudar ou remover" para os outros);
  - sem "Desconectado" para bot;
  - "Entra na próxima" por `joiningNextHand`;
  - toque abre o diálogo de bot só para a criadora.

  Inclui casos em `PlayerSeat.test.tsx` (depende de T049, T051).
- [x] T055 [P] Componente `web/src/features/table/components/AddBotDialog.tsx`, `design/screens/table.md` ("Lugar vazio"):
  - título "Adicionar bot", três níveis e "Cancelar";
  - texto "Ele entra na próxima mão, com N fichas.", com N = `botStackBB × bigBlind` (research, divergência 2);
  - envia `add_bot` com `seat`.

  Inclui `AddBotDialog.test.tsx` (depende de T051).
- [x] T056 [P] Componente `web/src/features/table/components/BotDialog.tsx`, `design/screens/table.md` ("Bot"):
  - nome do bot e "Nível atual: …";
  - texto "A mudança vale a partir da próxima mão." (research, divergência 1);
  - botões para os outros dois níveis (`set_bot_level`), "Remover da mesa" (`remove_bot`) ou "Manter na mesa" (`keep_bot`) quando `leavingAfterHand`, e "Cancelar".

  Inclui `BotDialog.test.tsx` (depende de T051).
- [x] T057 [P] Componente `web/src/features/table/components/EmptySeat.tsx`: para a criadora, "Adicionar bot" (computador) ou "Pôr bot" (celular), abrindo `AddBotDialog`; para os outros, segue "Lugar vago", que copia o convite (`design/screens/table.md`, "Lugar vazio"; RF-004). Inclui `EmptySeat.test.tsx` (depende de T051).
- [x] T058 [P] Mostrar `BotBadge` nas linhas com `isBot` em `web/src/features/table/components/ScoreboardPanel.tsx` (RF-014). Inclui caso em `panels.test.tsx` (depende de T049).
- [x] T059 Tela `web/src/features/table/TablePage.tsx` (`design/screens/table.md`):
  - liga `EmptySeat`, `AddBotDialog` e `BotDialog` aos comandos com `actionSeq`;
  - na fase `waiting`, o aviso central "Adicione um bot para jogar" para a criadora e "Esperando jogadores…" para os outros (RF-025);
  - faixa "Você entra na próxima mão, no lugar de um bot" para `you.status = waiting` (research, divergência 4).

  Atualizar `TablePage.test.tsx` com esses estados (depende de T054 a T058).

## Fase 8: Ponta a ponta, CI e entrega

Marco: o Playwright joga contra bots, o CI roda a simulação completa e a Definição de Pronto está conferida.

- [x] T060 Em `web/playwright.config.ts`, passar `BOT_THINK_MIN=100ms` e `BOT_THINK_MAX=200ms` ao servidor do e2e (depende de T006).
- [x] T061 Teste `web/e2e/table-bots.spec.ts` (cenários 1, 4–11, 16–18; DoD), com uma criadora e dois convidados:
  - criar a mesa com 4 bots "Médio" e conferir a prévia;
  - a criadora senta e joga mãos contra bots;
  - o selo "bot" aparece na mesa, no placar e em "Entrar na mesa";
  - o convidado não vê "Adicionar bot" nem abre o diálogo de bot;
  - a criadora troca o nível no meio da mão (a placa só muda na seguinte), remove e mantém um bot, e adiciona outro com "Entra na próxima";
  - com a mesa cheia, o segundo convidado senta e ocupa o lugar do último bot ao fim da mão.

  (depende de T059, T060, T047, T045, T048)
- [x] T062 Acrescentar ao job `go` de `.github/workflows/ci.yml` o passo `BOT_SIM=full go test ./internal/bot -run Sim` (sem `-race`), depois de `go test -race ./...` (research B15) (depende de T016).
- [x] T063 [P] Atualizar a seção "Comandos úteis" de `CLAUDE.md` com `BOT_SIM=full go test ./internal/bot -run Sim -v` e a dica `BOT_THINK_MIN`/`BOT_THINK_MAX` para testes manuais, e o texto de "Situação" (depende de T062).
- [ ] T064 Rodar o roteiro de `specs/003-table-bots/quickstart.md` à mão, passos 1 a 12, e anotar o que divergir (depende de T061).
- [ ] T065 [P] Atualizar o status da entrega 3 em `docs/roadmap.md` e a coluna "Status" de `table`, `create-table` e `join-table` em `design/manifest.md` (depende de T064).
- [ ] T066 Conferir cada item da "Definição de Pronto" de `specs/003-table-bots/spec.md` e marcá-lo com a evidência: o teste (T015, T019, T021, T023, T025, T029, T031, T038, T061) ou o passo do quickstart. O CI precisa estar verde (depende de T062 a T065).

## Dependências

- **Fase 1**: T001 → T002 e T003. T004 → T005 → T006 → T007.
- **Fase 2** não depende da Fase 1 e pode andar junto com ela.
  - Ordem: T009 → T010 → T011 → T012; T013 → T014 → T015 → T016.
  - T008 é independente.
- **Fase 3** precisa de T003, T005 e T010 (via T017), e de T014 para o decisor padrão (T026).
  - Ordem: T017 → T018 | T019 → T020 → T021 → T022 → T023 → T024 → T025 → T026 → T027 → T028.
  - T029 → T030 pode andar junto, depois do T017.
- **Fase 4** depende da Fase 3: T030 → T031 → T032 → T033.
- **Fase 5** depende da Fase 4: T034 → T035 → T036 (com T018) → T037 → T038.
  - T039 só precisa do T026, e T040 do T028.
- **Fase 6**: T041 depende do T035. Depois: T041 → T042 → (T043, T044) → (T045, T046 → T047). T048 depende de T035 e T006.
- **Fase 7**: todas as tarefas precisam dos tipos gerados (T042).
  - T050 é independente.
  - T049/T051 → T052 a T058 → T059.
- **Fase 8**: T061 precisa do servidor e do front completos. T062 precisa do T016. T066 fecha tudo.

**Arquivos com várias tarefas (sempre sequenciais):**

| Arquivo | Tarefas |
|---|---|
| `internal/table/commands.go` | T022, T033 |
| `internal/table/lifecycle.go` | T022, T024, T028, T033 |
| `internal/table/bots.go` | T022, T026 |
| `internal/table/view.go` | T020, T033 |
| `internal/table/table.go` | T017, T037 |
| `internal/table/lifecycle_test.go` | T027, T040 |
| `internal/table/bots_test.go` | T021, T023 |

## Exemplo de execução em paralelo

```
# Início: fundação e bot puro andam juntos (arquivos independentes):
Tarefa: "T001 db/migrations/00002_add_table_bots.sql"
Tarefa: "T004 Teste internal/table/rules_test.go"
Tarefa: "T008 Teste internal/bot/purity_test.go"
Tarefa: "T009 Teste internal/bot/level_test.go"

# Depois de T010: equidade e decisão em arquivos diferentes:
Tarefa: "T011 Teste internal/bot/equity_test.go"
Tarefa: "T013 Teste internal/bot/decide_test.go"

# Fase 3, depois do T017: visão e placar não se tocam:
Tarefa: "T019 Teste internal/table/view_test.go"
Tarefa: "T029 Teste internal/table/ledger_test.go"

# Fase 7, depois do T042 e T051:
Tarefa: "T049 BotBadge.tsx"      Tarefa: "T050 Button square"
Tarefa: "T055 AddBotDialog.tsx"  Tarefa: "T056 BotDialog.tsx"
Tarefa: "T057 EmptySeat.tsx"     Tarefa: "T058 ScoreboardPanel.tsx"
```

## Notas

- `[P]` = arquivos diferentes, sem dependências entre as tarefas marcadas. As tarefas que mexem num mesmo arquivo de `internal/table` são sequenciais (tabela acima).
- Caminhos de arquivo/pasta e identificadores nas tarefas sempre em **inglês**; a descrição fica em português.
- Verificar que cada teste falha antes de implementar o código correspondente.
- Commitar após cada tarefa concluída, pelo `/commit`.
- Tarefa de UI: valores visuais só de `design/tokens.css` (copiado em `web/src/shared/styles/tokens.css`); o arquivo de design que governa a tarefa está citado nela.
- Nenhuma tarefa ficou bloqueada por falta de informação no `plan.md` ou no `data-model.md`.
