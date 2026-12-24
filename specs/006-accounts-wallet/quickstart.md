# Quickstart: Conta, carteira e recarga

## Subir com o Google simulado

```bash
docker compose up -d db
go run ./web/e2e/fakegoogle          # emissor simulado em 127.0.0.1:8091
ACCOUNTS=true OIDC_ISSUER=http://127.0.0.1:8091 GOOGLE_CLIENT_ID=fake GOOGLE_CLIENT_SECRET=fake \
  GOOGLE_REDIRECT_URL=http://localhost:5173/api/auth/google/callback \
  PUBLIC_TABLES=true REFILL_INTERVAL=1m WALLET_ABSENCE_LIMIT=1m WALLET_RETURN_WINDOW=2m go run ./cmd/server
pnpm --dir web install && pnpm --dir web dev   # http://localhost:5173
```

A página simulada pergunta com qual pessoa entrar. Use dois navegadores, ou um normal e um anônimo.

## Com o Google de verdade

1. No Google Cloud, crie um projeto, a tela de consentimento (escopos `openid` e `email`) e uma credencial "Aplicativo da Web".
2. Endereço de volta: `http://localhost:5173/api/auth/google/callback`. Ele precisa ser idêntico ao de `GOOGLE_REDIRECT_URL`.
3. Ponha a credencial no `.env`, que não vai para o git, e suba sem `OIDC_ISSUER`.

## Roteiro 1: conta e carteira

1. **A** entra e fecha a página do apelido. Entra de novo: o apelido é pedido outra vez.
2. A escolhe o apelido. O topo mostra 15.000, e a Carteira, "Boas-vindas" e a espera da recarga.
3. **B** tenta o mesmo apelido, com outra caixa e acento: recusado.
4. Passado 1 min, A abre a Carteira em duas abas e coleta nas duas: um movimento só, 30.000 nas duas.

## Roteiro 2: mesa "Só contas"

1. A cria uma mesa 50/100, "Só contas", só com o link. Os controles de bot somem.
2. Sem conta, **C** abre o link: só vê o botão do Google.
3. A leva 5.000 e B leva 10.000. Os saldos caem na hora.
4. No meio de uma mão, A fecha a mesa: a mão termina, a mesa fecha, e os saldos sobem com as pilhas.
5. Em outra mesa, A ganha fichas, sai e volta antes de 2 min: o mínimo é a pilha com que saiu.
6. A tenta sentar em outra mesa "Só contas" estando na primeira: recusado, com o caminho.
7. A sai da conta no meio do jogo e entra de novo em outro navegador: volta ao lugar.
8. Pare o servidor no meio de uma mão e suba de novo: as pilhas são as do início da mão, e os saldos não mudaram.
9. B desconecta por 1 min: perde o lugar, e a pilha volta à carteira.

## Roteiro 3: apagar e desligar

1. Sentada, A tenta apagar a conta: recusado. Fora da mesa, apaga. No placar aparece "Conta apagada".
2. A entra de novo: começa do zero, com 15.000.
3. Com uma mesa "Só contas" aberta, suba sem `ACCOUNTS`: some tudo da conta, a mesa está fechada, e a mesa de convidado funciona.
4. Suba com `ACCOUNTS=true`: os saldos incluem as pilhas devolvidas.

## Conferir o livro

```sql
SELECT (SELECT coalesce(sum(amount), 0) FROM wallet_entries)
     + (SELECT coalesce(sum(p.stack), 0) FROM table_players p JOIN tables t ON t.id = p.table_id
        WHERE t.chip_kind = 'wallet' AND p.seat IS NOT NULL)
     = (SELECT coalesce(sum(amount), 0) FROM wallet_entries
        WHERE kind IN ('welcome', 'refill', 'account_closed')) AS conserved;
```

## Automático

```bash
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./...
pnpm --dir web test && pnpm --dir web e2e
```

## Antes de ligar em produção

> Ligado no `render.yaml` em 2026-12-24 sem cumprir esta lista, por decisão registrada em `docs/deploy.md`. Os itens abertos continuam valendo como pendência.

- [ ] Resposta do advogado sobre idade (ECA Digital) e dados pessoais (LGPD) registrada em `docs/`.
- [ ] Texto de `/privacy` conferido, com o contato do responsável preenchido.
- [ ] Com o Google ligado (opcional se a entrada com e-mail e senha estiver ligada): entrada com uma conta Google real testada, incluindo cancelar.
- [ ] Com o Google ligado: credencial do Google de produção, com o endereço `https` do site, só nas variáveis do Render.
- [ ] Backup do banco conferido: agora ele guarda saldos que duram.
