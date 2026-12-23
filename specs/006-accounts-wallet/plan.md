# Plano de Implementação: Conta, carteira e recarga

**Branch**: `feat/accounts-wallet` | **Data**: 2026-12-23 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/006-accounts-wallet/spec.md`

## Resumo

Quem quiser entra com o Google e ganha uma carteira de fichas que dura, com recarga a cada 4 horas e mesas "Só contas" pagas por ela. Tudo fica desligado por padrão.

Abordagem:

- **Uma transação só.** A gravação da mesa, que já existe, passa a lançar na carteira. Ficha nunca fica "no meio do caminho".
- **Repetir é inofensivo.** Todo lançamento tem chave única, e o saldo é o do último lançamento.
- **Na dúvida, a mesa espera.** Se o banco não responde, a mesa "Só contas" repete a gravação e não começa outra mão.
- **A mesa quase não muda.** A conta entra nela como mais um tipo de id, como os bots.
- **O Google só identifica.** Nada é gravado antes de a pessoa confirmar o apelido.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, golang.org/x/text v0.45.0; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1. Novas: coreos/go-oidc v3.22.0, golang.org/x/oauth2 v0.38.0
**Armazenamento**: PostgreSQL 18.7, com a migration `00004_add_accounts_wallet.sql`; livro da carteira só com `INSERT`
**Testes**: `go test -race ./...` (`testing/synctest` para prazos; Postgres para o livro, com falhas injetadas); Vitest 5.1.2; Playwright 1.66.1 com duas contas e Google simulado
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: N/A
**Restrições**: `ACCOUNTS` desligada por padrão em todos os ambientes até a resposta do advogado; `internal/poker` e `internal/bot` intocados; mesa comum sem mudança; um processo só; e-mail e identificador do Google fora de logs e de mensagens; textos em pt-BR
**Escala/escopo**: 1 migration, 9 rotas novas, 0 mensagens novas, 13 valores de configuração, 5 telas alteradas ou novas do design e 2 sem design

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `chip_kind`, `wallet_entries`, `closing`. Português só na tela e nestes documentos.
- [x] **Dúvidas com opções + texto livre.** Feitas no `/specify`; nenhuma nova no plano.
- [x] **1. O servidor decide.** Saldo, recarga, limites da entrada e identidade são do servidor.
- [x] **2. Carta escondida não trafega.** Os campos novos têm teste de vazamento antes do código, que também cobre saldo e e-mail.
- [x] **3. Fichas se conservam.** Livro imutável com chave de idempotência (W2), uma transação (W3), e teste com quedas em cada passo.
- [x] **4. O motor é puro.** `internal/poker` não muda.
- [x] **5. Ficha não tem valor real.** Nenhuma rota de compra, venda, transferência ou saque, com teste da lista de rotas.
- [x] **6. O jogo vem antes da animação.** Sem efeito nas cenas.
- [x] **Restrições adicionais.** Um processo só; as duas dependências estão justificadas em `research.md`.
- [x] **Fluxo de desenvolvimento.** Teste antes em `internal/wallet` e na visão; `-race`; migration reversível.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

### Documentos desta feature (`specs/006-accounts-wallet/`)

```
├── spec.md
├── plan.md              # este arquivo
├── research.md          # W1–W15, telas e divergências design × spec
├── data-model.md
├── quickstart.md        # três roteiros, e o que falta para ligar
├── contracts/           # http-api.md, ws-protocol.md
└── tasks.md             # gerado pelo /tasks
```

### Código-fonte (raiz do repositório)

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
db/migrations/00004_add_accounts_wallet.sql  +
db/queries/accounts.sql, wallet.sql          +
db/queries/tables.sql                        colunas novas (internal/db regerado)
internal/wallet/
├── ledger.go                                + Post: única escrita no livro
├── service.go                               + saldo, movimentos, recarga
internal/account/
├── google.go                                + início e volta do OIDC
├── session.go                               + sessão
├── service.go                               + criar, renomear, apagar
├── signed.go                                + cookies assinados de vida curta
├── googletest/googletest.go                 + emissor simulado
internal/table/
├── wallet.go                                + entrada, volta em 30 min, repetição da gravação, fechar ao fim da mão
├── visitor.go                               + identidades de um pedido
├── rules.go, table.go, commands.go, lifecycle.go, public.go, publicindex.go
├── registry.go, ledger.go, view.go, store.go, pgstore.go, tabletest/memstore.go
internal/transport/
├── http_auth.go, http_account.go, http_wallet.go  +
├── sessions.go                              + sessão do pedido e WebSockets por sessão
├── http_tables.go, ws.go, message.go, errors.go, router.go
cmd/server/config.go, main.go
.env.example, render.yaml (só comentário), tygo.yaml
web/vite.config.ts                           proxy mantém o Host
web/src/generated/messages.ts                regerado pelo tygo
web/src/shared/api/                          client.ts, queries.ts, socket.ts
web/src/shared/components/TopBar.tsx         variante conta
web/src/shared/components/GoogleButton.tsx   +
web/src/features/account/                    + SignupPage.tsx, PrivacyPage.tsx, LoginNotice.tsx
web/src/features/wallet/                     + WalletPage.tsx, components/RefillPanel, EntriesTable, AccountSettings
web/src/features/lobby/                      CreateTablePage, JoinTablePage, components/BuyInField (+), OpenTables, errors.ts
web/src/features/table/                      tableStore.ts, TablePage.tsx, components/RebuyPanel, ScoreboardPanel
web/src/app/router.tsx                       /wallet, /signup, /privacy
web/e2e/fakegoogle/main.go                   +
web/e2e/accounts-wallet.spec.ts              +
```

`features/account/` é uma área nova do front, ao lado das previstas em `architecture.md`.

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/wallet.md` | `/wallet` | `WalletPage.tsx` (criar) | ChipStack, Panel, Button, DataTable, TextInput (reusar); RefillPanel, EntriesTable, AccountSettings (criar) |
| `design/screens/create-table.md` | `/new` | `CreateTablePage.tsx` | controle segmentado da tela (reusar) |
| `design/screens/join-table.md` | `/m/:code` | `JoinTablePage.tsx` | GoogleButton, BuyInField (criar) |
| `design/screens/home.md` | `/` | `HomePage.tsx` | TopBar `conta` (criar a variante), OpenTables (reusar) |
| `design/screens/table.md` | `/m/:code` | `TablePage.tsx` | RebuyPanel com BuyInField |
| sem design | `/signup`, `/privacy` | `SignupPage.tsx`, `PrivacyPage.tsx` (criar) | Panel, TextInput, Button (reusar) |

Fonte visual: `design/tokens.css` (cópia em `web/src/shared/styles/tokens.css`) e `design/components.md#topbar`. Nenhum token novo.

## Fase 0: Pesquisa

Feita em `research.md` (W1–W15), sem `[NEEDS CLARIFICATION]`. Um ponto é confirmado na primeira tarefa que depende dele: o go-oidc aceitar emissor `http` em teste, com alternativa já descrita (W14).

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/`, `quickstart.md`.

**Diferença da spec**: `Refill` não é entidade guardada, e sim calculada do livro, como a spec já dizia. "Conta apagada" vale para o placar das mesas "Só contas"; na mesa comum o apelido foi digitado ali e não tem ligação com a conta.

## Fase 2: Abordagem de Planejamento de Tarefas

O `/tasks` segue esta ordem, com o teste antes do código em cada fase:

1. Banco e livro da carteira → idempotência, simultâneos e saldo nunca negativo no Postgres.
2. Conta e sessão → Google simulado, tentativas forjadas, apagar.
3. Mesa "Só contas" → transação única, falhas injetadas, prazos com `synctest`, conservação.
4. HTTP, WebSocket e tipos do tygo → contratos e vazamento.
5. Telas da conta e da carteira → Vitest.
6. Telas da mesa "Só contas" → Vitest.
7. Playwright com duas contas, regressão, documentação.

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
