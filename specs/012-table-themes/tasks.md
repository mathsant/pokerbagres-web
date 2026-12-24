# Tarefas: Temas da mesa

**Entrada**: `plan.md`, `data-model.md`, `contracts/`, `quickstart.md` de `specs/012-table-themes/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si).

## Fase 1: Artes e catálogo

- [x] T001 Copiar as artes de `design/assets/themes/` para `web/src/features/table/themes/art/{scenes,tables,card-backs}/`
- [x] T002 `web/scripts/portrait-tables.js` e as sete artes geradas em `web/src/features/table/themes/art/tables-portrait/`
- [x] T003 Teste do catálogo contra `design/assets/themes/themes.json`, e da presença das artes, em `web/src/features/table/themes/catalog.test.ts`
- [x] T004 `web/src/features/table/themes/catalog.ts`
- [x] T005 Teste de leitura, escrita, valor inválido por parte e armazenamento bloqueado em `web/src/features/table/themes/themeStore.test.ts`
- [x] T006 `web/src/features/table/themes/themeStore.ts`

## Fase 2: A mesa com tema

- [x] T007 Teste de contraste de cada mesa e de cada cenário, com as cores de `tokens.css`, em `web/src/features/table/themes/look.test.ts`
- [x] T008 `web/src/features/table/themes/look.ts`: fundo da página e cores de reforço
- [x] T009 [P] Teste e verso por contexto em `web/src/shared/components/PlayingCard.tsx` e `cardBack.ts` (`design/components.md#cardback`)
- [x] T010 [P] Teste e borda, feltro e lateral do tema em `web/src/features/table/components/TableTop.tsx` (`design/components.md#tablesurface`)
- [x] T011 Reforço atrás dos textos em `TablePage.module.css`, `PotDisplay.module.css`, `RevealedLabel.module.css`, `TournamentBar.module.css` e `seat.module.css`, em `web/src/features/table/`

## Fase 3: Personalizar mesa

- [x] T012 [P] `web/src/features/table/components/ThemePreview.tsx` com dados de exemplo (`design/components.md#themepreview`)
- [x] T013 [P] `web/src/features/table/components/ThemeOption.tsx` (`design/components.md#themeoption`) e anéis em `web/src/shared/styles/tokens.css`
- [x] T014 Testes da tela em `web/src/features/table/components/CustomizeTable.test.tsx`: escolher, combinação, sortear, padrão, aplicar, fechar, vez, reconexão
- [x] T015 `web/src/features/table/components/CustomizeTable.tsx` e `.module.css` (`design/screens/customize-table.md`)
- [x] T016 Teste e botão "Personalizar", foco, `inert` e tema em `web/src/features/table/TablePage.tsx` (`design/screens/table.md`)

## Fase 4: Fechamento

- [x] T017 `web/e2e/table-themes.spec.ts`: fluxo em 390 e 1440 px, a outra pessoa sem mudança, vez com a tela aberta, artes baixadas e reforço presente
- [x] T018 Capturas do padrão antes e depois, de cada cenário, mesa e combinação, em 390 e 1440 px, e ajustes
- [x] T019 `go test -race`, `golangci-lint`, Vitest, lint, tipos, Prettier e Playwright
- [x] T020 `CLAUDE.md`, `docs/roadmap.md` e `design/manifest.md`
- [ ] T021 Medir a fluidez num celular real e registrar em `specs/012-table-themes/quickstart.md`

## Dependências

- T001 → T002 → T003 → T004 → T005 → T006
- Fase 2 depois de T004; T007 → T008 → T011
- T012 precisa de T009 e T010; T014 → T015 precisam de T006, T012 e T013; T016 por último na fase 3
- Fase 4 depois das outras. T021 depende de um aparelho físico

## Exemplo de execução em paralelo

```
T009 e T010: arquivos diferentes, os dois só leem o catálogo
T012 e T013: componentes diferentes
```
