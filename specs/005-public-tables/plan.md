# Plano de Implementação: Mesas públicas

**Branch**: `feat/public-tables` | **Data**: 2026-12-23 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/005-public-tables/spec.md`

## Resumo

Quem cria uma mesa pode abri-la a qualquer pessoa, e o Início lista essas mesas. Tudo fica desligado por padrão.

Abordagem:

- **A mesa continua dona do seu estado.** Troca de `host`, ausência e fechamento são regras novas na goroutine da mesa, só quando ela é pública.
- **O que envolve várias mesas fica no `Registry`**: limites de criação, uma mesa pública por pessoa e a lista, em mapas de um `publicIndex` com mutex próprio, que nunca é segurado ao chamar uma mesa.
- **A lista sai da memória.** Cada mesa entrega seu resumo quando muda, e o front consulta a cada 3 s.
- **Desligar é seguro.** O servidor fecha as mesas públicas antes de escutar.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, golang.org/x/text v0.45.0; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1. Nenhuma nova
**Armazenamento**: PostgreSQL 18.7, com a migration `00003_add_public_tables.sql`; limites e lista em memória, refeitos ao subir
**Testes**: `go test -race ./...` (`testing/synctest` para ausência e fechamento); Vitest 5.1.2; Playwright 1.66.1 com duas pessoas
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: a lista mostra mudanças em até 5 s, sem consultar o banco
**Restrições**: `PUBLIC_TABLES` desligada por padrão em todos os ambientes até a resposta do advogado; `internal/poker` e `internal/bot` intocados; mesa privada sem mudança; um processo só; textos em pt-BR
**Escala/escopo**: 1 migration, 1 rota nova, 1 mensagem nova, 7 valores de configuração, 4 telas alteradas

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `visibility`, `creator`, `Listing`, `seat_lost`. Português só na tela, na lista de termos e nestes documentos.
- [x] **Dúvidas com opções + texto livre.** As de produto foram feitas no `/specify`; o plano foi aprovado pelo usuário.
- [x] **1. O servidor decide.** Limites, `canSit`, `host`, filtro e ausência são do servidor. O front só esconde linhas pelo `canSit` recebido.
- [x] **2. Carta escondida não trafega.** Lista, erros e `seat_lost` não levam cartas, com teste antes do código.
- [x] **3. Fichas se conservam.** Ausência e fechamento usam os caminhos de saída que já existem; o teste de conservação passa a incluí-los.
- [x] **4. O motor é puro.** `internal/poker` não muda.
- [x] **5. Ficha não tem valor real.** Só fichas da mesa.
- [x] **6. O jogo vem antes da animação.** Sem efeito nas cenas.
- [x] **Restrições adicionais.** Um processo só (P1 depende disso); sem dependência nova.
- [x] **Fluxo de desenvolvimento.** Teste antes na visão do jogador; `-race`; migration reversível.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

### Documentos desta feature (`specs/005-public-tables/`)

```
├── spec.md
├── plan.md              # este arquivo
├── research.md          # P1–P10, telas e divergências design × spec
├── data-model.md
├── quickstart.md        # roteiros ligada e desligada, e o que falta para ligar
├── contracts/           # http-api.md, ws-protocol.md
└── tasks.md             # gerado pelo /tasks
```

### Código-fonte (raiz do repositório)

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
db/migrations/00003_add_public_tables.sql   +
db/queries/tables.sql                       CreateTable, UpdateTable (internal/db regerado)
internal/table/
├── wordfilter.go, blocked_terms.txt        + filtro e lista padrão
├── public.go                               + host, presença, ausência e fechamento da mesa pública
├── publicindex.go                          + limites, lugar único e lista do Registry
├── rules.go                                valores novos
├── registry.go                             Create com visibilidade, Load que fecha, Summary
├── table.go, commands.go, seating.go       campos e chamadas às regras de public.go
├── lifecycle.go                            fechamento conforme a visibilidade
├── store.go, pgstore.go, view.go
internal/transport/
├── clientip.go                             + endereço do pedido (P9)
├── http_tables.go, router.go               GET /api/tables e campos novos
├── message.go, errors.go, ws.go
cmd/server/config.go, main.go               valores novos
render.yaml                                 CLIENT_IP_HEADER; PUBLIC_TABLES não é definida
.env.example, web/playwright.config.ts
web/src/generated/messages.ts               regerado pelo tygo
web/src/shared/api/                         client.ts, queries.ts (useOpenTables)
web/src/shared/components/SeatDots.tsx      +
web/src/features/lobby/
├── components/OpenTables.tsx               + lista, filtro e estados
├── HomePage.tsx, CreateTablePage.tsx, JoinTablePage.tsx, errors.ts
web/src/features/table/                     tableStore.ts, TablePage.tsx
web/e2e/public-tables.spec.ts               +
```

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/home.md` | `/` | `HomePage.tsx` | Panel, Button (reusar); SeatDots, OpenTables (criar) |
| `design/screens/create-table.md` | `/new` | `CreateTablePage.tsx` | controle segmentado que a tela já tem (reusar) |
| `design/screens/join-table.md` | `/m/:code` | `JoinTablePage.tsx` | os atuais |
| `design/screens/table.md` | `/m/:code` | `TablePage.tsx` | PlayerDialog no lugar de RemovePlayerDialog para o `host` da pública (reusar) |

Fonte visual: `design/tokens.css` (cópia em `web/src/shared/styles/tokens.css`). Nenhum token novo.

## Fase 0: Pesquisa

Feita em `research.md` (P1–P10), sem `[NEEDS CLARIFICATION]`. O cabeçalho do endereço no Render (P9) fica para conferir no serviço, como condição para ligar, e não bloqueia a implementação.

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/`, `quickstart.md`.

**Diferença da spec**: `seated_at` e `absent_since` não viram campos salvos. O primeiro é o `SatSeq` que já existe; o segundo é um timer em memória, que recomeça depois de uma queda, como a spec permite.

## Fase 2: Abordagem de Planejamento de Tarefas

O `/tasks` segue esta ordem, com o teste antes do código em cada fase:

1. Migration, configuração e filtro → Up/Down e testes em tabela.
2. Regras da mesa pública (`host`, ausência, fechamento) → `testing/synctest` e conservação.
3. `Registry` (limites, lugar único, lista, desligar) → pedidos simultâneos com `-race`.
4. HTTP, WebSocket e tipos do tygo → contratos e vazamento.
5. Telas → Vitest; `SeatDots` e `OpenTables` em paralelo com "Criar mesa".
6. Playwright com duas pessoas, os testes das entregas 2 a 4, `CLAUDE.md` e `docs/roadmap.md`.

O contrato (Go → tygo) vem antes de qualquer tarefa de front.

## Rastreio de Complexidade

Sem violações.

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/`
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
