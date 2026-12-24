# Quickstart: Sit & Go

## Automático

```bash
docker compose up -d db
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./...
pnpm --dir web test
pnpm --dir web e2e
```

## À mão

Suba o Google simulado (`go run ./web/e2e/fakegoogle`) e o servidor com as variáveis de `specs/006-accounts-wallet/quickstart.md`, mais:

```bash
SIT_AND_GO=true SIT_AND_GO_LEVEL_TIME=30s SIT_AND_GO_QUEUE_GRACE=20s
```

1. Com duas contas em navegadores diferentes, abra "Sit & Go" e entre na partida de 500 com 2 lugares. O saldo cai 500 na hora.
2. Saia da fila e entre de novo. A Carteira mostra entrada, devolução e entrada.
3. Com a segunda conta em outra página, complete a fila. As duas vão para a mesa, com contagem de 10 s.
4. Veja os blinds subirem na mão seguinte.
5. Derrube o servidor no meio de uma mão e suba de novo. As fichas voltam ao início dela, e a próxima começa em 30 s.
6. Saia da mesa com as duas contas. A partida pausa; volte com uma e ela segue.
7. Jogue até o fim. O vencedor vê 1.000 fichas de prêmio, já na Carteira, e o movimento abre o resultado.
8. Entre numa fila, pare o servidor e suba sem `SIT_AND_GO`. A entrada volta.

Confira no celular em pé e no computador.

## Antes de ligar em produção

> Ligado no `render.yaml` em 2026-12-24 sem cumprir esta lista, por decisão registrada em `docs/deploy.md`. Os itens abertos continuam valendo como pendência.

- [ ] Contas ligadas, com a lista de `specs/006-accounts-wallet/quickstart.md` cumprida.
- [ ] Resposta do advogado, em `docs/`, sobre torneio com entrada e prêmio em fichas fictícias.
- [ ] Uma partida de 4 ou mais pessoas jogada até o fim no ambiente de teste.
- [ ] `SIT_AND_GO=true` no serviço.
