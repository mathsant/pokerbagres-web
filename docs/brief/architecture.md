# Arquitetura do PokerBagres

Decisões fechadas com o usuário: Go no servidor, React + Vite no front, WebSocket, PostgreSQL, um repositório só. As demais escolhas abaixo são recomendações; confirme antes de gravar.

## Stack

| Parte | Escolha |
|---|---|
| Servidor | Go estável, versão fixada em `go.mod`; `chi` para HTTP; `log/slog` |
| Tempo real | `github.com/coder/websocket`, mensagens JSON com campo `type` |
| Banco | PostgreSQL, `pgx`, consultas geradas por `sqlc`, migrations com `goose` |
| Login | Google (OpenID Connect) com sessão em cookie `HttpOnly`; convidado recebe cookie assinado próprio |
| Front | React, Vite, TypeScript estrito, React Router |
| Estado no front | Zustand para a mesa ao vivo, TanStack Query para HTTP |
| Estilo | CSS Modules com tokens em CSS custom properties |
| Animação | GSAP sobre HTML e SVG |
| Tipos do front | Gerados das structs Go com `tygo`; o CI falha se estiverem desatualizados |
| Testes | `go test -race`; Vitest; Playwright para o fluxo da mesa |
| Lint | `golangci-lint`, `gofumpt`, ESLint, Prettier |
| Pacotes do front | `pnpm` |

## Padrão

Monólito modular. Cada mesa é uma goroutine dona do próprio estado: recebe comandos por um channel e os processa um por vez. Ninguém lê nem altera o estado da mesa de fora. A saída para cada jogador é uma visão montada só para ele.

## Pastas

```
cmd/server/            entrada do servidor
internal/poker/        motor puro
internal/table/        goroutine da mesa, relógio, reconexão, visão por jogador
internal/bot/          decisão dos bots por nível
internal/tournament/   Sit & Go
internal/league/       liga e pontuação
internal/wallet/       lançamentos e recarga
internal/account/      login e sessão de convidado
internal/transport/    HTTP e WebSocket
db/migrations/         goose
db/queries/            sqlc
web/src/features/      uma pasta por área: table, lobby, sitgo, league, wallet
web/src/shared/        componentes, tokens, cliente HTTP e WebSocket
web/src/generated/     tipos vindos do Go; não editar à mão
```

## Convenções

- Go: testes ao lado do código, em tabela. Interface declarada por quem usa. Erros com contexto (`fmt.Errorf("...: %w", err)`).
- React: componente em `PascalCase.tsx`, hook em `useSomething.ts`, teste em `Name.test.tsx`.
- Fichas são sempre inteiros (`int64`), nunca ponto flutuante.
- Datas em UTC no banco; formatação em pt-BR só na tela.
- Textos da interface em pt-BR; código em inglês.

## Regras da mesa ao vivo

- Toda ação leva o número da jogada (`actionSeq`). Número antigo ou repetido é descartado.
- O estado é salvo ao fim de cada mão. Se o processo cair no meio, a mão é anulada e os stacks voltam ao início dela.
- Ao reconectar, o cliente recebe o estado completo antes de qualquer evento novo.
- Embaralhamento com Fisher–Yates e `crypto/rand`.

## A evitar

- Mutex em volta do estado da mesa: o channel já serializa.
- Regra de poker no front, mesmo que "só para mostrar": o servidor envia as ações permitidas e os limites.
- `any` em TypeScript.
- Fila, Redis ou microserviço no MVP.
