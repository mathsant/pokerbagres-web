# Tarefas: Experiência da mesa

**Entrada**: `plan.md`, `research.md`, `data-model.md`, `contracts/ws-protocol.md`, `quickstart.md` de `specs/004-table-experience/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si).

- **TDD**: toda tarefa "Teste" é escrita antes do código que a satisfaz.
- **Tempo no Go**: `testing/synctest`. **Motor e bots**: `internal/poker` e `internal/bot` não mudam.
- **Visual**: `design/screens/table.md`, `design/design-system.md` (Movimento) e tokens de `web/src/shared/styles/tokens.css`.

## Fase 1: Ritmo e visão no servidor

Marco: o relógio espera as cartas novas, a pausa segue o final da mão, e ninguém recebe carta de quem saiu.

- [x] T001 Teste de vazamento em `internal/table/view_test.go`: quem senta na pausa no lugar de um bot ou de uma pessoa que jogou a mão não recebe carta nem estado dela (E9).
- [x] T002 Guardar `dealtTo` e `startStacks` em `internal/table/table.go` e `internal/table/lifecycle.go`, e usar em `internal/table/view.go` (depende de T001).
- [x] T003 [P] Teste em `internal/table/rules_test.go`: valida `DealGrace`, `FoldPause`, `ShowdownPause`, `RunoutStreetPause` e `ReactionInterval`.
- [x] T004 Campos e validação em `internal/table/rules.go` (depende de T003).
- [x] T005 Teste em `internal/table/pace_test.go`: folga na primeira vez da mão e de cada rua, sem gastar reserva, aceitando ação, ausente nas outras vezes, e adiando o bot.
- [x] T006 Folga em `internal/table/clock.go` e `internal/table/bots.go` (depende de T004, T005).
- [x] T007 Teste em `internal/table/pace_test.go`: pausa de desistência, showdown, all-in antes do flop, no flop e no turn, e blinds em all-in.
- [x] T008 Pausa conforme o final em `internal/table/lifecycle.go`; ajustar os testes que dormiam 3 s (depende de T004, T007).
- [x] T009 Teste e código de `GraceRemaining`, `HandNet` e `PlayerID` em `internal/table/view_test.go` e `internal/table/view.go` (depende de T002, T006).

## Fase 2: Reações e contrato

Marco: o servidor aceita, limita e distribui reações, e os tipos do front estão gerados.

- [x] T010 Teste em `internal/table/reactions_test.go`: chega a todos, limite por pessoa, lista fechada, só sentados, `stateSeq` igual.
- [x] T011 `React` em `internal/table/reactions.go` (depende de T010).
- [x] T012 Teste em `internal/transport/ws_test.go` e `internal/transport/message_test.go`: `react`, `reaction`, recusas e campos novos (depende de T009).
- [x] T013 `internal/transport/message.go`, `ws.go`, `errors.go`, `http_tables.go` e geração de `web/src/generated/messages.ts` (depende de T011, T012).
- [x] T014 [P] Teste e código das variáveis novas em `cmd/server/config_test.go`, `cmd/server/config.go` e `.env.example` (depende de T004).

## Fase 3: Cenas

Marco: a comparação de dois estados vira quadros testados, sem navegador.

- [x] T015 Adicionar `gsap` 3.15.1 em `web/package.json`.
- [x] T016 Teste em `web/src/features/table/scene.test.ts`: mão nova, cada ação, mudança de rua, fim por desistência, showdown, all-in sem antecipar resultado, potes múltiplos, mesmo momento, e duração dentro das pausas (depende de T013).
- [x] T017 `planScene` em `web/src/features/table/scene.ts` (depende de T016).
- [x] T018 Teste em `web/src/features/table/tableStore.test.ts`: cena criada, cortada, refeita, e ausente na primeira visão, na reconexão e com a aba escondida.
- [x] T019 Cena em `web/src/features/table/tableStore.ts` (depende de T017, T018).
- [x] T020 [P] Teste e código da folga em `web/src/features/table/clock.test.ts` e `clock.ts` (depende de T013).

## Fase 4: Mesa animada

Marco: a mão inteira se move, no celular e no computador.

- [x] T021 [P] `web/src/shared/components/FlipCard.tsx` e `dim` em `PlayingCard.tsx`, com testes (`design/components.md#playingcard`).
- [x] T022 `web/src/features/table/animations/playMotions.ts`, com teste de "reduzir movimento" (`design/design-system.md`, Movimento) (depende de T015, T017).
- [x] T023 `web/src/features/table/useScenePlayer.ts`, com teste: avança, corta ao agir, ao esconder a aba e ao mudar o tamanho (depende de T019, T022).
- [x] T024 Desenhar os quadros em `web/src/features/table/TablePage.tsx`, `components/TableTop.tsx`, `PlayerSeat.tsx` e `PotDisplay.tsx`, com testes de resultado escondido e botões durante a cena (`design/screens/table.md`) (depende de T021, T023).

## Fase 5: Sons

- [x] T025 Teste em `web/src/features/table/sound.test.ts`: nada antes do primeiro toque, mudo salvo, só "sua vez" com a aba escondida.
- [x] T026 `web/src/features/table/sound.ts`, sons da cena em `useScenePlayer.ts` e botão "Som"/"Mudo" em `TablePage.tsx` (depende de T024, T025).

## Fase 6: Reações na tela

- [x] T027 [P] Teste e código de `web/src/features/table/mutedPlayers.ts`.
- [x] T028 `components/ReactionPicker.tsx`, `ReactionBubble.tsx`, `PlayerDialog.tsx`, silenciar em `HostSeatDialog.tsx` e reações na store, com testes (depende de T024, T027).

## Fase 7: Últimas mãos

- [x] T029 [P] Teste e código de `web/src/features/table/handSummary.ts`, com teste de vazamento.
- [x] T030 `components/HandsPanel.tsx` com aviso da vez, e lista na store, com testes (depende de T024, T029).

## Fase 8: Fechamento

- [x] T031 Playwright em `web/e2e/table-experience.spec.ts` e tempos em `web/playwright.config.ts` (depende das fases 1 a 7).
- [x] T032 Conferir no navegador, nas duas composições, a mão completa, o all-in e as reações (roteiro 2 do `quickstart.md`).
- [x] T033 Atualizar `CLAUDE.md` e `docs/roadmap.md`, rodar todas as checagens do CI e conferir a Definição de Pronto.

## Dependências

- Fase 1 → Fase 2 → Fase 3 → Fase 4 → Fases 5, 6 e 7 → Fase 8.
- As fases 5, 6 e 7 não dependem entre si, mas todas mudam `TablePage.tsx`, então os encaixes nele são em sequência.

## Exemplo de execução em paralelo

```
T020 (clock.ts) e T021 (FlipCard) depois de T013
T027 (mutedPlayers.ts) e T029 (handSummary.ts) depois de T013
```
