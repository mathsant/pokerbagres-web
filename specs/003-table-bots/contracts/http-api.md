# Contrato: API HTTP (mudanças da entrega 3)

Base: `specs/002-private-table/contracts/http-api.md`, que continua valendo. Aqui só o que muda.

## `GET /api/config`

Ganha os níveis, para a tela de Criar mesa não ter a lista fixa no código:

```json
{ "blindOptions": [...], "minSeats": 2, "maxSeats": 6, "startingStackBB": 100,
  "botLevels": ["easy", "medium", "hard"], "botStackBB": 100 }
```

Os rótulos "Fácil", "Médio" e "Difícil" ficam no front (pt-BR).

## `POST /api/tables` (cria cookie)

Pedido ganha `bots` (0 até `seats − 1`) e `botLevel` (obrigatório quando `bots > 0`):

```json
{ "name": "Mesa de terça", "smallBlind": 25, "bigBlind": 50, "seats": 6, "bots": 4, "botLevel": "medium" }
```

Os bots sentam nos primeiros lugares, já com `buy_in` (RF-001, RF-002). Sem pessoa apta, a mesa fica em `waiting` (RF-024).

| Status | Corpo |
|---|---|
| 201 | igual à entrega 2 |
| 400 | os da entrega 2, mais `invalid_bots` (fora de 0 a `seats − 1`) e `invalid_level` |

## `GET /api/tables/{code}`

`TableSummary` ganha:

```json
{
  "occupied": 6,
  "canSit": true,
  "replacesBot": true,
  "players": [{ "seat": 1, "nickname": "Dourado", "isBot": true }],
  "you": { "isHost": false, "seated": false, "waiting": false, "removed": false }
}
```

| Campo | Regra |
|---|---|
| `canSit` | dá para sentar agora: há lugar vago ou bot que pode ceder (research B8). Com `false`, a tela mostra "Mesa cheia". |
| `replacesBot` | `canSit` sem lugar vago: a pessoa entra na próxima mão no lugar de um bot (RF-021). |
| `players[].isBot` | selo "bot" na lista (RF-009). |
| `you.waiting` | já está esperando o lugar de um bot. A rota `/m/:code` mostra a mesa quando `seated \|\| waiting`. |

O front deixa de calcular "Mesa cheia" por `occupied >= seatCount` e passa a usar `canSit`.

## `POST /api/tables/{code}/seat` (cria cookie)

| Status | Corpo |
|---|---|
| 200 | `{ "seat": 2, "waiting": false }`, ou `{ "seat": -1, "waiting": true }` quando entra na fila de um bot |
| 409 | `table_full` só quando não há lugar vago nem bot que possa ceder (RF-023); `nickname_taken` agora também compara com bots e com quem espera |

Os outros status não mudam.
