# Tarefas: Ligas

**Entrada**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md`

`[P]` = arquivos diferentes, sem dependência entre si. Teste antes do código em cada fase.

## Fase 1: Pontuação e banco

- [x] T001 [P] Testes em tabela de pontos (2 a 6 pessoas, empates) e ranking (cada desempate, posição dividida, faltas) em `internal/league/scoring_test.go`
- [x] T002 Pontos e ranking em `internal/league/scoring.go`
- [x] T003 [P] Testes de restrições e de volta da migration em `db/migrations/migrations_test.go`
- [x] T004 Migration `db/migrations/00007_add_leagues.sql` com `Down`
- [x] T005 Consultas em `db/queries/leagues.sql` e `tournaments.sql`; regerar `internal/db`

## Fase 2: Mesa sem entrada e presença

- [x] T006 Teste de que a partida de liga não pausa e termina com todos ausentes em `internal/table/tournament_test.go`
- [x] T007 Partida de liga em `internal/table/tournament.go` e `registry.go`; `OpenTournamentTable` em `internal/table/pgtournament.go`
- [x] T008 `internal/account/presence.go`, com teste, e `internal/tournament/lobby/lobby.go` usando-a
- [x] T009 `lobby.CancelAll` por tipo em `internal/tournament/lobby/cancel.go`

## Fase 3: Serviço da liga

- [x] T010 Testes com Postgres em `internal/league/service_test.go`: criar, convidar, trocar, remover, sair, permissões, limites, temporada
- [x] T011 `internal/league/config.go` e `service.go`
- [x] T012 Testes em `internal/league/matches_test.go`: marcar, confirmar (simultâneo), cada caso de início, servidor voltando, fila do Sit & Go junto, partida até o fim sem lançamento
- [x] T013 `internal/league/matches.go`
- [x] T014 Visão da liga e resultado em `internal/league/view.go`, com teste
- [x] T015 Apagar a conta sai das ligas, em `internal/account/service.go`, com teste

## Fase 4: HTTP e configuração

- [x] T016 Testes de contrato em `internal/transport/http_leagues_test.go`: rotas, permissões, desligado, `/ws/me`, partida jogada
- [x] T017 Mensagens em `internal/transport/message.go` e `errors.go`; regerar `web/src/generated/messages.ts`
- [x] T018 Rotas em `internal/transport/http_leagues.go`, `router.go`, `http_tournaments.go`, `http_account.go` e `http_tables.go`
- [x] T019 Configuração e início em `cmd/server/config.go` e `main.go`, com testes; `.env.example` e comentário em `render.yaml`

## Fase 5: Telas

- [x] T020 Cliente e consultas em `web/src/shared/api/client.ts` e `queries.ts`; textos de erro; aba "Liga" em `TopBar.tsx` (`design/components.md#topbar`); rotas em `router.tsx`
- [x] T021 [P] `LeaguesPage.tsx` e `LeagueInvitePage.tsx` em `web/src/features/league/`, com testes
- [x] T022 `LeaguePage.tsx` conforme `design/screens/league.md`, com testes
- [x] T023 [P] `LeagueResultPage.tsx`, com base em `design/screens/sit-and-go-result.md`, com teste
- [x] T024 Mesa sem prêmios e ida ao resultado da liga em `web/src/features/table/`; aviso de partida em `SitAndGoWatcher.tsx`, com testes
- [x] T025 Aviso de privacidade em `web/src/features/account/PrivacyPage.tsx`

## Fase 6: Fechamento

- [x] T026 Playwright em `web/e2e/leagues.spec.ts`: duas contas, da criação ao ranking
- [x] T027 Go com `-race`, lint, sqlc diff, Vitest, ESLint, Prettier, tsc e Playwright completos
- [x] T028 Conferir a tela no computador e no celular contra o design
- [x] T029 `docs/roadmap.md`, `CLAUDE.md`, `.specify/memory/architecture.md` e notas em `design/screens/`

## Dependências

- T002 depende de T001; T005 de T004; T007 de T005; T008 e T009 de T007.
- A Fase 3 depende das Fases 1 e 2; T013 de T011; T014 de T013.
- A Fase 4 depende da 3; a 5, de T017; a 6, de todas.

## Exemplo de execução em paralelo

T001 e T003 tocam arquivos diferentes. T021 e T023 também, depois de T020.
