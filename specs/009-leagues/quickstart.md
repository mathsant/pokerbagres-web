# Quickstart: Ligas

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
LEAGUES=true LEAGUE_START_GRACE=1m SIT_AND_GO_LEVEL_TIME=30s
```

1. Crie uma liga com 2 partidas e copie o convite. Abra-o com outra conta, em outro navegador, e aceite.
2. Marque uma partida para daqui a 2 minutos. Confirme com as duas contas.
3. Deixe as duas em páginas diferentes do site. Na hora, as duas vão para a mesa.
4. Jogue até o fim. O resultado mostra os pontos (4 e 0), e a liga, o ranking e o vencedor. O saldo não muda.
5. Marque outra, confirme com as duas e feche um dos navegadores. Depois de 1 min, a partida não acontece, e a liga avisa.
6. Marque de novo e jogue: a temporada termina e mostra o campeão.
7. Troque o convite: o link antigo é recusado.
8. Pare o servidor no meio de uma partida e suba sem `LEAGUES`: a aba some. Suba com ela: a partida não conta.

Confira no celular em pé e no computador.

## Antes de ligar em produção

> Ligado no `render.yaml` em 2026-12-24 sem cumprir esta lista, por decisão registrada em `docs/deploy.md`. Os itens abertos continuam valendo como pendência.

- [ ] Contas ligadas, com a lista de `specs/006-accounts-wallet/quickstart.md` cumprida.
- [ ] Uma partida de 4 ou mais pessoas jogada até o fim no ambiente de teste.
- [ ] `LEAGUES=true` no serviço.
