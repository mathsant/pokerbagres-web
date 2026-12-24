# Tarefas: Revelar as mãos no fim

**Entrada**: `plan.md`, `data-model.md`, `contracts/`, `quickstart.md` de `specs/011-reveal-hands/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si).

## Fase 1: O servidor revela, e só depois do fim

- [x] T001 Teste de `DealtHands` em `internal/poker/dealt_test.go`: nada durante a mão, todos no fim, nome só a partir do flop, em mãos aleatórias
- [x] T002 `DealtHand` e `DealtHands` em `internal/poker/dealt.go`
- [x] T003 [P] Teste da coluna e da regra do banco em `db/migrations/migrations_test.go`
- [x] T004 `db/migrations/00009_add_reveal_hands.sql`, `db/queries/tables.sql` e código gerado em `internal/db/`
- [x] T005 Testes em `internal/table/reveal_test.go`: vazamento em todas as fases, com e sem a opção; quem saiu no meio da mão; lugar com outra pessoa; pausa; recusa; mesa carregada do banco
- [x] T006 Opção em `internal/table/store.go`, `pgstore.go`, `registry.go`, `table.go` e `public.go`
- [x] T007 `RevealedHand` em `internal/table/view.go` e pausa em `internal/table/lifecycle.go`

## Fase 2: Mensagens

- [x] T008 Testes em `internal/transport/reveal_test.go`: criar, convite, recusa e vazamento no JSON, com e sem a opção
- [x] T009 `internal/transport/message.go`, `http_tables.go`, `errors.go` e `web/src/generated/messages.ts`

## Fase 3: Criar e entrar

- [x] T010 [P] Teste e opção em `web/src/features/lobby/CreateTablePage.tsx` (`design/screens/create-table.md`), com o erro em `errors.ts`
- [x] T011 [P] Teste e aviso em `web/src/features/lobby/JoinTablePage.tsx` (`design/screens/join-table.md`)

## Fase 4: Mesa

- [x] T012 [P] Teste e cena em `web/src/features/table/scene.ts`: as mãos que faltam abrem só com o resultado
- [x] T013 [P] Teste e resumo em `web/src/features/table/handSummary.ts`, com `components/HandsPanel.tsx`
- [x] T014 Teste e `web/src/features/table/components/RevealedLabel.tsx` (`design/screens/table.md`), com `HandCards.tsx` e `PlayerSeat.tsx`
- [x] T015 Teste, lembrete e mãos reveladas em `web/src/features/table/TablePage.tsx`

## Fase 5: Fechamento

- [x] T016 `web/e2e/reveal-hands.spec.ts`: criar, aviso, mão com desistência, cartas na mesa e em "Últimas mãos"
- [x] T017 Capturas com 6 jogadores revelados em 390 e 1280 px, e ajustes
- [ ] T018 `go test -race`, lint, tipos, Vitest, Playwright e código gerado sem diff
- [x] T019 `CLAUDE.md`, `docs/roadmap.md` e notas nos RF-015, RF-019 e RF-025 de `specs/001-poker-engine/spec.md` e RF-012 e RF-030 de `specs/004-table-experience/spec.md`

## Dependências

- T001 → T002; T003 → T004; T005 → T006 → T007 (precisam de T002 e T004)
- Fase 2 depois da 1; fases 3 e 4 depois da 2 (usam os tipos gerados)
- T012 e T014 antes de T015; fase 5 depois de todas

## Exemplo de execução em paralelo

```
T010 e T011: telas diferentes
T012 e T013: arquivos diferentes
```
