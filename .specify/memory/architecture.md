# Arquitetura de PokerBagres

**Origem**: definida interativamente com o usuário (projeto novo, sem código), a partir de `docs/brief/architecture.md`
**Última atualização**: 2026-12-22 (subpacotes `card` e `eval` do motor, na entrega 1)

<!--
Este arquivo é a fonte da verdade sobre COMO o projeto é estruturado.
/plan e /tasks leem este arquivo e devem seguir o que está aqui em vez de
reinventar convenções a cada feature. Se o projeto mudar de arquitetura,
rode /architecture de novo para atualizar este arquivo.
-->

## Stack

Versões estáveis conferidas em 2026-12-22 nos registros oficiais (proxy.golang.org, npm, nodejs.org, postgresql.org) e fixadas. Atualização de versão é decisão explícita, não efeito colateral de outra tarefa.

| Parte | Escolha | Versão fixada |
|---|---|---|
| Linguagem do servidor | Go; `go.mod` com `go 1.27` e `toolchain go1.27.5` | 1.27.5 |
| HTTP | `github.com/go-chi/chi/v5` | v5.5.0 |
| Log | `log/slog` (biblioteca padrão) | — |
| Tempo real | `github.com/coder/websocket`, mensagens JSON com campo `type` | v1.8.17 |
| Banco | PostgreSQL | 18.7 |
| Driver | `github.com/jackc/pgx/v5` | v5.13.0 |
| Consultas | `sqlc` (gera Go a partir de SQL) | v1.31.1 |
| Migrations | `github.com/pressly/goose/v3`, numeração sequencial | v3.30.2 |
| Login | Google (OpenID Connect): `github.com/coreos/go-oidc/v3` + `golang.org/x/oauth2`; e-mail e senha: Argon2id de `golang.org/x/crypto`, códigos por `net/smtp`; sessão em cookie `HttpOnly`; convidado recebe cookie assinado próprio | v3.22.0 / v0.38.0 / v0.62.0 |
| Tipos do front | `tygo`, gerados das structs Go; o CI falha se estiverem desatualizados | v0.2.21 |
| Lint/format Go | `golangci-lint` v2 + `gofumpt` | v2.16.0 / v0.12.0 |
| Runtime do front | Node LTS | 26.15.1 |
| Pacotes do front | `pnpm` (via `packageManager` no `package.json`) | 12.30.1 |
| Front | React + React DOM | 19.3.1 |
| Build | Vite + `@vitejs/plugin-react` | 8.4.5 / 6.3.1 |
| Linguagem do front | TypeScript estrito | 6.0.3 |
| Rotas | React Router em modo biblioteca (SPA, `createBrowserRouter`) | 8.5.5 |
| Estado da mesa ao vivo | Zustand | 5.1.0 |
| Estado HTTP | TanStack Query (`@tanstack/react-query`) | 5.108.9 |
| Estilo | CSS Modules com tokens em CSS custom properties | — |
| Animação | GSAP sobre HTML e SVG | 3.15.1 |
| Testes | `go test -race`; Vitest; Playwright (`@playwright/test`) para o fluxo da mesa | — / 5.1.2 / 1.66.1 |
| Lint/format front | ESLint + `typescript-eslint` + Prettier | 10.17.0 / 8.77.0 / 3.10.3 |

**Por que TypeScript 6.0.3 e não 7.x**: o estável mais novo é o 7.1.2, mas o `typescript-eslint` 8.77 só aceita TypeScript `<6.1.0`, e sem ele não há lint com tipos (proibir `any`, promessa solta). Subir para o 7 quando o `typescript-eslint` suportar.

**Por que PostgreSQL 18.7 e não 19.0**: o 19.0 saiu em 2026-11-19 e ainda não teve nenhuma versão de correção. O 18 tem suporte até 2030, e o projeto não depende de nada novo do 19.

## Tipo de projeto e padrão arquitetural

Monólito modular em um repositório só: um binário Go (`cmd/server`) serve a API HTTP, o WebSocket e, em produção, os arquivos estáticos do front. O front é uma SPA React em `web/`.

- **Uma goroutine por mesa** é dona do estado da mesa. Ela recebe comandos por um channel e os processa um por vez. Ninguém lê nem altera o estado da mesa de fora.
- A saída para cada jogador é uma **visão montada só para ele** (`internal/table/view.go`). Os bots recebem a mesma visão.
- `internal/poker` é **puro**: não importa rede, banco, relógio nem log, e o baralho entra por parâmetro. Os subpacotes `internal/poker/card` e `internal/poker/eval` seguem a mesma regra. `internal/table` é quem envolve o motor com relógio, reconexão e persistência.
- Os módulos de `internal/` se comunicam por funções e tipos exportados. A interface é declarada por quem usa.
- O MVP roda em **um único processo**, sem Redis, fila ou microserviço.

## Estrutura de diretórios

```
cmd/server/              entrada do servidor (main.go: config, wiring, start)
internal/poker/          motor puro de Texas Hold'em No-Limit
internal/table/          goroutine da mesa, relógio, reconexão, visão por jogador
internal/bot/            decisão dos bots por nível
internal/tournament/     Sit & Go
internal/league/         liga: pontuação pura (scoring.go), temporada, convite e a goroutine que começa as partidas
internal/tournament/     regras puras do Sit & Go: níveis, prêmios, posições e cardápio
internal/tournament/lobby/  filas, cancelamento e resultado do Sit & Go; a presença fica em `internal/account/presence.go` e serve também às ligas
internal/wallet/         livro de lançamentos imutáveis e recarga
internal/account/        login com Google ou e-mail e senha, e sessão de convidado
internal/mail/           envio de e-mail por SMTP
internal/transport/      handlers HTTP, WebSocket e envelope das mensagens
internal/db/             código gerado pelo sqlc (não editar à mão)
db/migrations/           migrations goose (Up e Down)
db/queries/              SQL de entrada do sqlc
web/                     SPA (package.json, vite.config.ts, tsconfig.json)
web/src/app/             rotas, providers e entrada (main.tsx, router.tsx)
web/src/features/        uma pasta por área: table, lobby, sitgo, league, wallet
web/src/shared/          componentes, tokens, cliente HTTP e WebSocket
web/src/generated/       tipos vindos do Go pelo tygo (não editar à mão)
web/e2e/                 testes Playwright
sqlc.yaml                configuração do sqlc (raiz)
tygo.yaml                configuração do tygo (raiz)
.golangci.yml            configuração do golangci-lint (raiz)
```

Módulo Go: `github.com/mathsant/pokerbagres-web`.

## Convenções de nomenclatura

- **Idioma (regra fixa do kit — não editável)**: todo nome de arquivo, pasta, identificador de código, branch, tabela/coluna, chave de config e recurso de infra é em **inglês**. Ver o princípio "Idioma do código: inglês" em `.specify/memory/constitution.md`. Português só em texto voltado ao usuário final.
- **Go**: pacotes em minúsculas, uma palavra (`poker`, `table`, `wallet`). Arquivos em `snake_case.go`. Os handlers HTTP ficam em `http_<recurso>.go` e o WebSocket em `ws*.go`.
- **Testes Go**: `name_test.go` ao lado do código, em tabela (`tests := []struct{...}`).
- **React**: componente em `PascalCase.tsx`, um por arquivo, com o CSS ao lado em `PascalCase.module.css`. Hook em `useSomething.ts`. Store Zustand em `somethingStore.ts`. Tela em `SomethingPage.tsx`.
- **Testes do front**: `Name.test.tsx` / `name.test.ts` ao lado do arquivo. Os testes Playwright ficam em `web/e2e/<fluxo>.spec.ts`.
- **Banco**: tabelas e colunas em `snake_case`, tabelas no plural (`wallet_entries`). Migrations em `NNNNN_<descricao>.sql`, com numeração sequencial do goose (`goose create -s`).
- **Mensagens WebSocket**: campo `type` em `snake_case` (`table_state`, `player_action`). Campos JSON em `camelCase` (`actionSeq`).

## Onde cada tipo de código novo deve ir

*Esta seção é a referência direta que `/tasks` usa para decidir o caminho de arquivo de cada tarefa.*

| Tipo de código | Caminho | Exemplo |
|---|---|---|
| Motor de poker (regras, apostas, potes, visão) | `internal/poker/` | `internal/poker/hand.go`, `internal/poker/pot.go` |
| Cartas e baralho do motor | `internal/poker/card/` | `internal/poker/card/card.go` |
| Avaliação de mãos (só depende de `card`) | `internal/poker/eval/` | `internal/poker/eval/eval.go` |
| Mesa (goroutine, comandos, relógio, reconexão) | `internal/table/` | `internal/table/table.go` |
| Visão por jogador | `internal/table/` | `internal/table/view.go` |
| Bots | `internal/bot/` | `internal/bot/basic.go` |
| Sit & Go | `internal/tournament/` | `internal/tournament/sitgo.go` |
| Liga | `internal/league/` | `internal/league/scoring.go`, `internal/league/matches.go` |
| Regras, fila e resultado do Sit & Go | `internal/tournament/` | `internal/tournament/rules.go`, `internal/tournament/lobby/lobby.go`; a mesa em modo torneio fica em `internal/table/tournament.go` |
| Carteira e recarga | `internal/wallet/` | `internal/wallet/ledger.go` |
| Conta, login (Google, e-mail e senha) e sessão de convidado | `internal/account/` | `internal/account/google.go`, `internal/account/email_login.go`, `internal/account/guest.go` |
| Envio de e-mail | `internal/mail/` | `internal/mail/smtp.go` |
| Handlers HTTP | `internal/transport/` | `internal/transport/http_tables.go` |
| WebSocket | `internal/transport/` | `internal/transport/ws.go` |
| Envelope e tipos das mensagens WebSocket | `internal/transport/` | `internal/transport/message.go` |
| Entrada e wiring do servidor | `cmd/server/` | `cmd/server/main.go` |
| Migrations | `db/migrations/` | `db/migrations/00001_create_wallet_entries.sql` |
| Queries SQL (entrada do sqlc) | `db/queries/` | `db/queries/wallet.sql` |
| Código gerado pelo sqlc (não editar) | `internal/db/` | `internal/db/wallet.sql.go` |
| Testes Go (unidade, em tabela) | ao lado do código | `internal/poker/betting_test.go` |
| Teste de conservação de fichas (mãos aleatórias) | `internal/poker/` | `internal/poker/conservation_test.go` |
| Teste de vazamento de carta | ao lado da visão/mensagem | `internal/table/view_test.go`, `internal/transport/message_test.go` |
| Telas | `web/src/features/<área>/` | `web/src/features/table/TablePage.tsx` |
| Componentes de uma área | `web/src/features/<área>/components/` | `web/src/features/table/components/Seat.tsx` |
| Componentes compartilhados | `web/src/shared/components/` | `web/src/shared/components/PlayingCard.tsx` |
| Estilos de componente | ao lado do componente | `web/src/features/table/components/Seat.module.css` |
| Tokens de estilo | `web/src/shared/styles/` | `web/src/shared/styles/tokens.css` |
| Store Zustand da mesa | `web/src/features/<área>/` | `web/src/features/table/tableStore.ts` |
| Hooks | `web/src/features/<área>/` ou `web/src/shared/hooks/` | `web/src/features/table/useTableSocket.ts` |
| Animações GSAP | `web/src/features/<área>/animations/` | `web/src/features/table/animations/dealCards.ts` |
| Cliente HTTP | `web/src/shared/api/` | `web/src/shared/api/client.ts` |
| Cliente WebSocket | `web/src/shared/api/` | `web/src/shared/api/socket.ts` |
| Rotas e providers | `web/src/app/` | `web/src/app/router.tsx` |
| Tipos gerados do Go (tygo, não editar) | `web/src/generated/` | `web/src/generated/table.ts` |
| Testes do front (Vitest) | ao lado do arquivo | `web/src/features/table/components/Seat.test.tsx` |
| Testes ponta a ponta (Playwright) | `web/e2e/` | `web/e2e/private-table.spec.ts` |

## Padrões a seguir

- **Código, arquivos e pastas sempre em inglês** (regra fixa do kit — inegociável).
- **O servidor decide**: o front só envia pedidos de ação e mostra o que recebe. As ações permitidas e os limites de aposta vêm prontos do servidor.
- **Visão por jogador**: toda mensagem com estado da mesa é montada para um jogador específico e tem teste que prova que não vaza carta alheia. Isso vale também para logs e respostas de erro.
- **Fichas são `int64`** no Go e `number` inteiro no front, nunca ponto flutuante.
- **Erros em Go** são devolvidos com contexto (`fmt.Errorf("join table: %w", err)`). Erros sentinela com `errors.New` ficam no pacote dono, e a checagem é com `errors.Is`/`errors.As`.
- **Interfaces** são declaradas por quem usa, pequenas, no pacote consumidor.
- **Mesa ao vivo**:
  - Toda ação leva o número da jogada (`actionSeq`). Número antigo ou repetido é descartado.
  - O estado é salvo ao fim de cada mão. Se o processo cair no meio, a mão é anulada e os stacks voltam ao início dela.
  - Ao reconectar, o cliente recebe o estado completo antes de qualquer evento novo.
  - Embaralhamento com Fisher–Yates e `crypto/rand`, feito fora de `internal/poker`. O baralho entra no motor por parâmetro.
- **Carteira**: o livro de lançamentos é imutável (só `INSERT`), e toda escrita tem chave de idempotência.
- **Animação**: a tela sempre termina no estado enviado pelo servidor, mesmo com a animação interrompida, a aba escondida ou `prefers-reduced-motion` ativo (`gsap.matchMedia`).
- **Datas**: em UTC no banco (`timestamptz`). A formatação em pt-BR é feita só na tela.
- **Textos da interface** em pt-BR.
- **Tipos compartilhados**: toda struct que vai ao front é gerada pelo `tygo` em `web/src/generated/`. O CI roda a geração e falha se houver diff.
- **Código gerado** (`internal/db/`, `web/src/generated/`) nunca é editado à mão: muda-se a fonte (SQL ou struct) e gera-se de novo.
- **Testes**:
  - `go test -race ./...`.
  - `internal/poker`, `internal/wallet` e a visão enviada ao jogador são feitos com teste antes do código.
  - Toda migration tem `-- +goose Down` funcional.
- **Dependência nova** só com justificativa no `research.md` da feature.
- **Chamadas HTTP do front** passam por `web/src/shared/api/client.ts` via TanStack Query, nunca `fetch` direto no componente.

## Padrões a evitar

- Mutex em volta do estado da mesa: o channel já serializa.
- Ler ou alterar o estado da mesa fora da goroutine dela.
- Regra de poker no front, mesmo que "só para mostrar".
- Rede, banco, relógio (`time.Now`), log ou `math/rand` dentro de `internal/poker`.
- `any` em TypeScript; `float32`/`float64` para fichas.
- Fila, Redis, várias instâncias ou microserviço no MVP. Mudar isso exige decisão registrada.
- ORM: o acesso ao banco é SQL escrito em `db/queries/` e gerado pelo sqlc.
- Portar `docs/brief/reference/engine.js` linha a linha: ele serve só para conferir resultados.

## Evidências usadas na detecção

Não se aplica: projeto novo, sem código. A arquitetura foi definida a partir de `docs/brief/architecture.md` e das confirmações do usuário em 2026-12-22. `docs/brief/reference/` (protótipo) não foi usado para detectar a arquitetura.
