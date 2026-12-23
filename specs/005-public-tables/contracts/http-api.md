# Contrato: API HTTP (mudanças da entrega 5)

Base: contratos das entregas 2 a 4, que continuam valendo. Erros no formato `{"error": "<code>"}`.

## `GET /api/config`

Ganha `"publicTables": true|false`. O front usa só isso para mostrar "Mesas abertas" e "Qualquer pessoa".

## `GET /api/tables` (nova)

Não exige nem cria cookie. `Cache-Control: no-store`.

| Status | Corpo |
|---|---|
| 200 | `{ "tables": [OpenTable] }`, na ordem de RF-013; lista vazia é `[]` |
| 403 | `public_tables_disabled` |

```json
{ "code": "7K2QM9XA", "name": "Sexta sem lei", "smallBlind": 25, "bigBlind": 50,
  "seatCount": 6, "people": 2, "bots": 4, "canSit": true }
```

Sem apelidos, cartas, criador ou endereço. O filtro "Só com lugar vago" é aplicado no front, por `canSit`.

## `POST /api/tables`

Pedido ganha `"visibility": "private"|"public"`. Ausente = `private`.

| Status | Código | Quando |
|---|---|---|
| 400 | `invalid_visibility` | outro valor |
| 400 | `blocked_name` | nome bloqueado, só em pública |
| 403 | `public_tables_disabled` | pública com a configuração desligada |
| 409 | `guest_table_limit` | já tem o máximo de mesas públicas abertas |
| 429 | `address_table_limit` | o endereço já tem o máximo |

Os dados inválidos são recusados antes dos limites. Mesa privada não conta nem é recusada por eles.

## `GET /api/tables/{code}`

`TableSummary` ganha `"visibility"` e `you.lostSeat` (perdeu o lugar por ausência e não sentou de novo). Em mesa pública, `hostNickname` é sempre `null`.

## `POST /api/tables/{code}/seat`

| Status | Código | Quando |
|---|---|---|
| 400 | `blocked_nickname` | apelido bloqueado, só em pública |
| 409 | `seated_elsewhere` | já está em outra mesa pública |

```json
{ "error": "seated_elsewhere", "table": { "code": "7K2QM9XA", "name": "Sexta sem lei" } }
```

Quem já está nesta mesa recebe o próprio lugar, como antes. A resposta de `blocked_*` não repete a palavra.
