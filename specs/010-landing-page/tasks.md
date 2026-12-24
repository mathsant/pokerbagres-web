# Tarefas: Landing page, marca e ícones

**Entrada**: `plan.md`, `data-model.md`, `contracts/`, `quickstart.md` de `specs/010-landing-page/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si).

## Fase 1: Ícones e prévia do link

- [x] T001 [P] Teste de `PUBLIC_URL` (vazia, válida, barra final, inválidas) em `cmd/server/config_test.go`
- [x] T002 [P] Teste da página (com e sem endereço, `Host` falso, "/" igual a "/m/:code", sem o código) e do tipo de cada arquivo em `internal/transport/static_test.go`
- [x] T003 `PublicURL` em `cmd/server/config.go` e `cmd/server/main.go`
- [x] T004 Página com `og:image` e tipo do manifesto em `internal/transport/router.go`
- [x] T005 Gerar os ícones e o `og.jpg` em `web/public/`, das folhas de `design/components.md#folhas-de-referência-ícones-e-imagem-de-compartilhamento`
- [x] T006 `web/public/manifest.webmanifest` e o `<head>` de `web/index.html`

## Fase 2: Marca

- [x] T007 [P] `web/src/shared/components/Brand.tsx` e teste (`design/components.md#brand`)
- [x] T008 Marca em `web/src/shared/components/TopBar.tsx` e `web/src/features/table/TablePage.tsx`, com os `.module.css`

## Fase 3: Landing

- [x] T009 Testes em `web/src/features/lobby/HomePage.test.tsx`: ordem das seções, convite, topo e "Mesas abertas" conforme a configuração, aviso de entrada, peças fora do teclado, link de exemplo, nenhum WebSocket
- [x] T010 [P] Tokens novos em `web/src/shared/styles/tokens.css`
- [x] T011 [P] `web/src/features/landing/HeroTable.tsx` (`design/components.md#herotable`)
- [x] T012 [P] `web/src/features/landing/PhoneTable.tsx` (`design/screens/table.md`, celular)
- [x] T013 `web/src/features/landing/Sample.tsx` e `LandingSections.tsx` (`design/screens/landing.md`)
- [x] T014 Topo e abertura em `web/src/features/lobby/HomePage.tsx`

## Fase 4: Fechamento

- [x] T015 Limitar à abertura os testes que buscam "Criar mesa" em `web/e2e/*.spec.ts`
- [x] T016 `web/e2e/landing.spec.ts`: dobra em 1280x720 e 390x844, 320 px sem rolagem lateral, percurso por teclado, arquivos e prévia do servidor real
- [x] T017 [P] `.env.example`, `render.yaml` e `docs/deploy.md`
- [x] T018 Comparar com o design em 1280 e 390 px e listar as diferenças em `quickstart.md`
- [x] T019 `go test -race`, lint, tipos, Vitest e Playwright
- [x] T020 Situação em `CLAUDE.md`, `docs/roadmap.md` e `design/manifest.md`

## Dependências

- T001 antes de T003; T002 antes de T004; T005 antes de T006
- T007 antes de T008 e T014; T009 antes de T014; T010 a T013 antes de T014
- Fase 4 depois das outras

## Exemplo de execução em paralelo

```
T001 e T002: testes em pacotes diferentes
T010, T011 e T012: arquivos diferentes
```
