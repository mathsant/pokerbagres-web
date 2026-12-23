# Contrato: API HTTP (mudanças da entrega 6)

Base: contratos das entregas 2 a 5. Erros no formato `{"error": "<code>"}`. A sessão vai no cookie `pb_session`. Respostas com dados da conta têm `Cache-Control: no-store`.

Com `ACCOUNTS=false`, as rotas novas respondem `403 accounts_disabled`. `401 signed_out` quer dizer sem sessão ou com sessão vencida. Pedido de escrita vindo de outro site é recusado com `403`.

## Entrar

### `GET /api/auth/google?returnTo=<caminho>`

`302` para o Google, com `state`, `nonce` e PKCE, e o cookie `pb_login` (10 min). `returnTo` desconhecido vira `/`.

### `GET /api/auth/google/callback`

Sempre `302`, e sempre apaga `pb_login`:

| Situação | Destino |
|---|---|
| Conta existe | `returnTo`, com sessão nova |
| Primeira vez | `/signup?returnTo=…`, com o cookie `pb_signup` (30 min); nada no banco |
| Pessoa cancelou | `returnTo?login=cancelled` |
| Falha, `state` ou `nonce` errado, tentativa repetida ou vencida | `returnTo?login=failed`, ou `/?login=failed` sem cookie válido |

### `POST /api/auth/logout`

`204`. Encerra a sessão, apaga o cookie e derruba os WebSockets dela. Sem sessão, também `204`.

## Conta

### `POST /api/account` `{ "nickname": "Traíra" }`

`201` com `Me`, abre a sessão. Se o Google já tem conta, `200` com a conta existente.

| Status | Código |
|---|---|
| 400 | `invalid_nickname`, `blocked_nickname` |
| 401 | `signup_expired` |
| 409 | `nickname_in_use` |

### `PATCH /api/account` `{ "nickname": "…" }`

`200` com `Me`. Os erros acima, menos `signup_expired`, e `401 signed_out` e `409 seated`, com `table`.

### `DELETE /api/account` `{ "confirm": true }`

`204`. `400 invalid_request` sem `confirm`; `409 seated`, com `table`.

### `GET /api/me`

`200`, também para convidado, que recebe `{ "account": null }`:

```json
{ "account": { "nickname": "Traíra", "email": "a@exemplo.com" },
  "balance": 18200,
  "refill": { "amount": 15000, "availableInMs": 5400000, "intervalMs": 14400000 },
  "inPlay": { "code": "7K2QM9XA", "name": "Mesa de terça", "stack": 5000 } }
```

`inPlay` pode ser `null`; `stack` é a pilha da última gravação. `availableInMs` 0 = pode coletar.

## Carteira

### `POST /api/wallet/refill`

`200` com `Me`. `409 refill_not_ready` antes da hora: o front busca `/api/me` de novo.

### `GET /api/wallet/entries?before=<seq>`

`200`, 30 por página, dos mais novos aos mais antigos; `nextBefore` nulo no fim:

```json
{ "entries": [ { "seq": 7, "kind": "table_cash_out", "amount": 8200, "balanceAfter": 18200,
    "tableName": "Mesa de terça", "createdAt": "2026-12-23T20:15:00Z" } ], "nextBefore": null }
```

Não existe rota para comprar, vender, transferir ou sacar. Um teste compara a lista de rotas com a esperada.

## Mesas

### `GET /api/config`

Ganha `"accounts": true|false`.

### `GET /api/tables`

`OpenTable` ganha `"chipKind": "table"|"wallet"`.

### `POST /api/tables`

Ganha `"chipKind"`; ausente = `table`. `visibility` continua separado.

| Status | Código | Quando |
|---|---|---|
| 400 | `invalid_chip_kind` | outro valor |
| 400 | `bots_not_allowed` | `wallet` com bots |
| 401 | `account_required` | `wallet` sem sessão |
| 403 | `accounts_disabled` | `wallet` com contas desligadas |

### `GET /api/tables/{code}`

Ganha `"chipKind"` e, em mesa `wallet`, `buyIn`; `you` é o da conta. `buyIn` nunca leva o saldo, que vem de `/api/me`:

```json
"buyIn": { "min": 4000, "max": 10000, "returnForMs": 0 }
```

`returnForMs` maior que zero: o mínimo é a pilha com que a pessoa saiu, por esse tempo. `ScoreRow` ganha `"isDeleted"`, com `nickname` vazio.

### `POST /api/tables/{code}/seat`

Mesa `table`: `{ "nickname" }`, como antes. Mesa `wallet`: `{ "amount": 5000 }`; o apelido é o da conta. Quem já está sentado recebe o próprio lugar, sem nova cobrança.

| Status | Código | Quando |
|---|---|---|
| 400 | `invalid_buy_in` | fora de 40 a 100 big blinds |
| 401 | `account_required` | sem sessão |
| 409 | `insufficient_funds` | saldo menor que o valor |
| 409 | `return_stack` | voltou antes do prazo com menos; `{ "min": 12000, "forMs": 900000 }` |
| 409 | `seated_elsewhere` | já está em outra mesa "Só contas" ou pública; com `table` |
| 503 | `try_again` | gravação sem resposta; repetir é seguro |

## Testes de vazamento

Nenhuma resposta a outra pessoa, nem linha de log, tem e-mail, `sub`, id de conta, saldo ou token de sessão.
