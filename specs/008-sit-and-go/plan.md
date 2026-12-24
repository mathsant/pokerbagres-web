# Plano de Implementação: Sit & Go

**Branch**: `feat/sit-and-go` | **Data**: 2026-12-23 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/008-sit-and-go/spec.md`

## Resumo

Torneios de uma mesa, pagos pela carteira, que começam quando enchem. Tudo fica desligado por padrão.

Abordagem:

- **A mesa é a mesma.** O torneio roda na goroutine de `internal/table`, com um modo a mais: blinds por nível, eliminação e fim. As regras (prêmios, posições, níveis) são funções puras em `internal/tournament`.
- **A fila é do banco.** Entrar, sair e encher são transações que mexem na carteira e nos lugares ao mesmo tempo.
- **O prêmio sai na gravação da mão.** A transação que grava a eliminação também lança o prêmio.
- **Uma conexão por página.** Um WebSocket por conta diz quem está presente na fila e avisa quando a partida começa.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, go-oidc v3.22.0, golang.org/x/oauth2 v0.38.0, golang.org/x/crypto, golang.org/x/text; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1. Nenhuma nova
**Armazenamento**: PostgreSQL 18.7, com a migration `00006_add_tournaments.sql`
**Testes**: `go test -race ./...` com Postgres e `testing/synctest` para prazos; Vitest 5.1.2; Playwright 1.66.1 com duas contas
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: N/A
**Restrições**: `SIT_AND_GO` desligada por padrão e só vale com `ACCOUNTS`; `internal/poker` e `internal/bot` intocados; mesas comuns e "Só contas" sem mudança; um processo só; textos em pt-BR
**Escala/escopo**: 1 migration, 4 rotas novas, 1 WebSocket novo, 11 valores de configuração, 2 telas novas do design e 2 alteradas

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `tournaments`, `buy_in`, `away`.
- [x] **Dúvidas com opções + texto livre.** Feitas no `/specify`. O usuário pediu que as do plano fossem decididas sem perguntas; estão em `research.md`.
- [x] **1. O servidor decide.** Fila, níveis, posições e prêmios são do servidor; o front só faz a contagem visual do tempo que recebeu.
- [x] **2. Carta escondida não trafega.** Quem assiste recebe a visão de espectador, com teste.
- [x] **3. Fichas se conservam.** Prêmios inteiros com sobra definida; uma transação por passagem de fichas; chave de idempotência por inscrição.
- [x] **4. O motor é puro.** `internal/poker` não muda.
- [x] **5. Ficha não tem valor real.** Só entrada, devolução e prêmio em fichas.
- [x] **6. O jogo vem antes da animação.** As cenas não mudam.
- [x] **Restrições adicionais.** Até 6 lugares, um processo, nenhuma dependência.
- [x] **Fluxo de desenvolvimento.** Teste antes em carteira e visão; `-race`; migration reversível.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
db/migrations/00006_add_tournaments.sql      +
db/queries/tournaments.sql                   +
db/queries/accounts.sql, wallet.sql
internal/tournament/
├── config.go                                + cardápio e estrutura, com validação
├── rules.go                                 + níveis, prêmios, posições (puro)
└── lobby/
    ├── lobby.go                             + fila, início, presença
    ├── cancel.go                            + cancelar tudo ao subir desligado
    └── result.go                            + resultado para quem jogou
internal/table/
├── tournament.go                            + modo torneio da mesa
├── table.go, commands.go, lifecycle.go, clock.go, view.go, registry.go, visitor.go
├── store.go, pgstore.go, tabletest/memstore.go
internal/wallet/ledger.go, service.go        três tipos de lançamento
internal/account/service.go                  recusa quem está num Sit & Go
internal/transport/http_tournaments.go       +
internal/transport/message.go, errors.go, router.go, ws.go, http_account.go, http_wallet.go
cmd/server/config.go, main.go; .env.example; render.yaml (comentário); tygo.yaml
web/src/features/sitgo/                      + SitAndGoPage, SitAndGoResultPage, SitAndGoWatcher, components/
web/src/features/table/components/           + TournamentBar, StandingsPanel
web/src/features/table/TablePage.tsx, tableStore.ts, components/PlayerSeat.tsx
web/src/features/wallet/                     WalletPage, EntriesTable, AccountSettings
web/src/shared/components/TopBar.tsx, Chip.tsx (+)
web/src/app/router.tsx
web/e2e/sit-and-go.spec.ts                   +
```

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/sit-and-go.md` | `/sit-and-go` | `SitAndGoPage.tsx` (criar) | TopBar, Panel, SeatDots, Button, DataTable (reusar); Chip (criar) |
| `design/screens/sit-and-go-result.md` | `/sit-and-go/:code` | `SitAndGoResultPage.tsx` (criar) | TopBar, ChipStack, Button, Panel, DataTable (reusar); Podium (criar) |
| `design/screens/table.md` | `/m/:code` | `TablePage.tsx` | TournamentBar, StandingsPanel (criar) |
| `design/screens/wallet.md` | `/wallet` | `WalletPage.tsx` | reusar |

Fonte visual: `design/tokens.css`. Nenhum token novo.

## Fase 0: Pesquisa

Feita em `research.md` (T1–T11), sem `[NEEDS CLARIFICATION]`.

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/`, `quickstart.md`.

## Fase 2: Abordagem de Planejamento de Tarefas

O `/tasks` segue esta ordem, com o teste antes do código em regras, carteira e visão:

1. Migration, consultas e regras puras.
2. Mesa em modo torneio.
3. Fila, cancelamento e resultado.
4. HTTP, WebSocket e tipos do tygo.
5. Telas.
6. Playwright, regressão e documentação.

## Rastreio de Complexidade

Sem violações.

## Progresso

- [x] Fase 0: pesquisa completa
- [x] Fase 1: design completo
- [x] Fase 1: telas mapeadas contra `design/`
- [x] Verificação da Constituição: inicial e pós-design aprovadas
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
