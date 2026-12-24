# Tarefas: Sit & Go

**Entrada**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md`

`[P]` = arquivos diferentes, sem dependência entre si. Teste antes do código em cada fase.

## Fase 1: Regras e banco

- [x] T001 [P] Testes em tabela de níveis, prêmios de 2 a 6 jogadores, sobras, empates e configuração em `internal/tournament/rules_test.go` e `config_test.go`
- [x] T002 Regras puras em `internal/tournament/rules.go` e cardápio/estrutura com validação em `internal/tournament/config.go`
- [x] T003 Testes de restrições e de volta da migration em `db/migrations/migrations_test.go`
- [x] T004 Migration `db/migrations/00006_add_tournaments.sql` com `Down`
- [x] T005 Consultas em `db/queries/tournaments.sql`, `accounts.sql` e `wallet.sql`; regerar `internal/db`
- [x] T006 Tipos de lançamento e link do resultado em `internal/wallet/ledger.go` e `service.go`

## Fase 2: Mesa em modo torneio

- [x] T007 Testes em `internal/table/tournament_test.go`: contagem de início, níveis na mão seguinte, relógio parado, ausente, sair, voltar, pausa, eliminação com e sem empate, fim, comandos recusados
- [x] T008 Teste de visão de quem assiste sem carta alheia em `internal/table/tournament_test.go`
- [x] T009 Modo torneio em `internal/table/tournament.go`, com os ganchos em `table.go`, `commands.go`, `lifecycle.go`, `clock.go`, `view.go`, `visitor.go` e `registry.go`
- [x] T010 Gravação com prêmios na mesma transação em `internal/table/store.go`, `pgstore.go` e `tabletest/memstore.go`

## Fase 3: Fila, cancelamento e resultado

- [x] T011 Testes com Postgres em `internal/tournament/lobby/lobby_test.go`: cobrança única, saída, última vaga simultânea, um por conta, 2 min sem conexão, nova partida aberta, conta sentada em outra mesa
- [x] T012 Fila e presença em `internal/tournament/lobby/lobby.go`
- [x] T013 Cancelar ao subir desligado, com teste depois de prêmio pago, em `internal/tournament/lobby/cancel.go`
- [x] T014 Resultado só para quem jogou em `internal/tournament/lobby/result.go`
- [x] T015 Teste de conservação e de quedas com muitas partidas em `internal/tournament/lobby/lobby_test.go`
- [x] T016 Recusar mudar apelido e apagar a conta em `internal/account/service.go`, com teste

## Fase 4: HTTP, WebSocket e configuração

- [x] T017 Testes de contrato em `internal/transport/http_tournaments_test.go`: rotas, erros, desligado, `/ws/me`, log sem dados pessoais
- [x] T018 Mensagens em `internal/transport/message.go` e `errors.go`; `tygo.yaml`; regerar `web/src/generated/messages.ts`
- [x] T019 Rotas em `internal/transport/http_tournaments.go`, `router.go`, `ws.go`, `http_account.go` e `http_wallet.go`
- [x] T020 Configuração e início em `cmd/server/config.go` e `main.go`, com testes; `.env.example` e comentário em `render.yaml`

## Fase 5: Telas

- [x] T021 Cliente, consultas e socket da conta em `web/src/shared/api/client.ts`, `queries.ts` e `socket.ts`
- [x] T022 [P] `Chip` em `web/src/shared/components/Chip.tsx` (`design/components.md#chip`)
- [x] T023 Aba em `web/src/shared/components/TopBar.tsx` (`design/components.md#topbar`)
- [x] T024 `web/src/features/sitgo/SitAndGoPage.tsx` com testes (`design/screens/sit-and-go.md`)
- [x] T025 `web/src/features/sitgo/SitAndGoResultPage.tsx` e `components/Podium.tsx` com testes (`design/screens/sit-and-go-result.md`)
- [x] T026 Ida automática e aviso em `web/src/features/sitgo/SitAndGoWatcher.tsx` com testes; rotas em `web/src/app/router.tsx`
- [x] T027 Mesa do torneio: `TournamentBar.tsx` e `StandingsPanel.tsx` em `web/src/features/table/components/`, `TablePage.tsx` e `PlayerSeat.tsx`, com testes (`design/screens/table.md`)
- [x] T028 Carteira: movimentos com link, entrada em jogo e recusas em `web/src/features/wallet/` (`design/screens/wallet.md`)

## Fase 6: Fechamento

- [x] T029 Ponta a ponta com duas contas em `web/e2e/sit-and-go.spec.ts` e variáveis em `web/playwright.config.ts`
- [x] T030 Regressão: Go com `-race` e Postgres, lint, sqlc, tygo, Vitest, build e Playwright
- [x] T031 Atualizar `CLAUDE.md`, `docs/roadmap.md`, `.specify/memory/architecture.md`, `design/manifest.md` e a Definição de Pronto da spec

## Dependências

- T001 → T002; T003 → T004 → T005 → T006.
- Fase 2 depende da 1; Fase 3 da 2; Fase 4 da 3.
- T018 vem antes de toda a Fase 5; T021 antes de T023 a T028.
- Fase 6 depende de todas.

## Exemplo de execução em paralelo

```
T001 (internal/tournament) com T003 (db/migrations)
T022 (Chip) com T021 (cliente)
```
