# Plano de Implementação: Ligas

**Branch**: `feat/leagues` | **Data**: 2026-12-24 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/009-leagues/spec.md`

## Resumo

Ligas com convite, temporada, partidas marcadas e ranking. Tudo fica desligado por padrão.

Abordagem:

- **A partida é um torneio sem entrada.** Usa a mesma mesa e as mesmas tabelas da entrega 7, com `buy_in = 0`. Com prêmio zero, o código que paga prêmios não lança nada.
- **O ranking não é guardado.** É calculado, por uma função pura, a partir das posições gravadas. Não há como ele divergir dos resultados.
- **Um agendador só.** Uma goroutine olha as partidas que chegaram na hora e decide, com o banco e a lista de quem está conectado, se começam, esperam ou não acontecem.
- **A presença deixa de ser só da fila.** A lista de quem tem página aberta sai de `lobby` e passa a servir às duas áreas.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, go-oidc v3.22.0, golang.org/x/oauth2 v0.38.0, golang.org/x/crypto, golang.org/x/text; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1. Nenhuma nova
**Armazenamento**: PostgreSQL 18.7, com a migration `00007_add_leagues.sql`
**Testes**: `go test -race ./...` com Postgres; Vitest 5.1.2; Playwright 1.66.1 com duas contas
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: N/A
**Restrições**: `LEAGUES` desligada por padrão e só vale com `ACCOUNTS`, sem depender de `SIT_AND_GO`; nenhum lançamento na carteira; `internal/poker` e `internal/bot` intocados; um processo só; textos em pt-BR
**Escala/escopo**: 1 migration, 14 rotas novas, 6 valores de configuração, 1 tela do design e 4 sem design (lista, convite, resultado, administração)

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `leagues`, `starts_at`, `win_bonus`.
- [x] **Dúvidas com opções + texto livre.** O usuário delegou as decisões; estão na spec e em `research.md`, marcadas para revisão.
- [x] **1. O servidor decide.** Início, posições, pontos e permissões são do servidor.
- [x] **2. Carta escondida não trafega.** Só quem joga abre a mesa, com a visão que já existe.
- [x] **3. Fichas se conservam.** Fichas de torneio como na entrega 7; nada na carteira, com teste.
- [x] **4. O motor é puro.** `internal/poker` não muda. A pontuação também é pura.
- [x] **5. Ficha não tem valor real.** Não há entrada nem prêmio.
- [x] **6. O jogo vem antes da animação.** As cenas não mudam.
- [x] **Restrições adicionais.** Até 6 lugares, um processo, nenhuma dependência.
- [x] **Fluxo de desenvolvimento.** `-race`; migration reversível.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
db/migrations/00007_add_leagues.sql          +
db/queries/leagues.sql                       +
db/queries/tournaments.sql
internal/league/
├── config.go                                + valores e validação
├── scoring.go                               + pontos e ranking (puro)
├── service.go                               + liga, membros, convite, temporada
├── matches.go                               + marcar, confirmar, agendador, início
└── view.go                                  + o que um membro vê, e o resultado
internal/account/presence.go                 + quem tem página aberta (saiu de lobby)
internal/account/service.go                  sair das ligas ao apagar a conta
internal/tournament/lobby/lobby.go, cancel.go
internal/table/pgtournament.go               criar a mesa de um torneio, para as duas áreas
internal/table/tournament.go, registry.go
internal/transport/http_leagues.go           +
internal/transport/message.go, errors.go, router.go, http_tournaments.go, http_account.go, http_tables.go
cmd/server/config.go, main.go; .env.example; render.yaml (comentário)
web/src/features/league/                     + LeaguesPage, LeaguePage, LeagueInvitePage, LeagueResultPage, components/
web/src/features/sitgo/SitAndGoWatcher.tsx   segue também a partida da liga
web/src/features/table/                      TablePage, TournamentBar, StandingsPanel
web/src/features/account/PrivacyPage.tsx
web/src/shared/components/TopBar.tsx, DataTable.tsx
web/src/app/router.tsx
web/e2e/leagues.spec.ts                      +
```

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| sem design | `/league` | `LeaguesPage.tsx` (criar): lista e criar liga | TopBar, Panel, TextInput, Button (reusar) |
| `design/screens/league.md` | `/league/:id` | `LeaguePage.tsx` (criar) | TopBar, Panel, DataTable, Button (reusar) |
| sem design | `/league/invite/:code` | `LeagueInvitePage.tsx` (criar) | TopBar, Button, SignInButtons (reusar) |
| `design/screens/sit-and-go-result.md` (base) | `/league/result/:code` | `LeagueResultPage.tsx` (criar) | TopBar, Panel, DataTable, Button (reusar) |
| `design/screens/table.md` | `/m/:code` | `TablePage.tsx` | reusar |

Fonte visual: `design/tokens.css`. Nenhum token novo.

## Fase 0: Pesquisa

Feita em `research.md` (L1–L10), sem `[NEEDS CLARIFICATION]`.

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/`, `quickstart.md`.

## Fase 2: Abordagem de Planejamento de Tarefas

1. Pontuação pura, migration e consultas.
2. Mesa sem entrada e presença compartilhada.
3. Serviço da liga: membros, partidas, agendador, resultado.
4. HTTP, configuração e tipos do tygo.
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
