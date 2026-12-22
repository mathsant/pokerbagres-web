# Contrato: API HTTP

Base `/api`. JSON com campos em `camelCase`, fichas como inteiros. Identidade pelo cookie `pb_guest` (research R5): rotas marcadas com **cria cookie** o emitem se não vier um válido. Erros sempre como `{"error": "<code>"}`. O código é estável e o texto pt-BR é montado no front. Nenhum erro contém carta.

Handlers em `internal/transport/http_tables.go`. DTOs em `internal/transport/message.go`, de onde o `tygo` gera os tipos em `web/src/generated/`.

## `GET /api/config`

Valores que a tela de Criar mesa precisa (RF-042).

```json
{ "blindOptions": [{"small":10,"big":20},{"small":25,"big":50},{"small":50,"big":100},{"small":100,"big":200}],
  "minSeats": 2, "maxSeats": 6, "startingStackBB": 100 }
```

## `POST /api/tables` (cria cookie)

Cria a mesa e faz do cookie a criadora (RF-001 a RF-003). Quem cria **não** senta.

Pedido: `{ "name": "Mesa de terça", "smallBlind": 25, "bigBlind": 50, "seats": 6 }`

| Status | Corpo |
|---|---|
| 201 | `{ "code": "7K2QM9XA", "inviteUrl": "https://<host>/m/7K2QM9XA" }` |
| 400 | `invalid_name`, `invalid_blinds`, `invalid_seats` |

## `GET /api/tables/{code}`

Consulta o convite (RF-005, RF-010). `code` sem diferenciar maiúsculas; hífens ignorados.

| Status | Corpo |
|---|---|
| 200 | `TableSummary` (abaixo) |
| 404 | `table_not_found` |
| 410 | `table_closed`, com o placar final: `{ "error": "table_closed", "scoreboard": [ScoreRow] }` |

```json
{
  "code": "7K2QM9XA",
  "name": "Mesa de terça",
  "smallBlind": 25, "bigBlind": 50,
  "seatCount": 6, "occupied": 5,
  "startingStack": 5000,
  "hostNickname": "Matheus",
  "players": [{ "seat": 0, "nickname": "Matheus" }],
  "you": { "isHost": true, "seated": false, "removed": false }
}
```

`hostNickname` é `null` se a criadora não está sentada. O `you` diz à rota `/m/:code` se mostra Entrar ou a Mesa (research R13).

## `POST /api/tables/{code}/seat` (cria cookie)

Senta no primeiro lugar livre com 100 BB (RF-006 a RF-011, RF-014, RF-030).

Pedido: `{ "nickname": "Bia" }`

| Status | Corpo |
|---|---|
| 200 | `{ "seat": 2 }` (também quando o cookie já está sentado: devolve o lugar atual, sem novo stack) |
| 400 | `invalid_nickname` |
| 404 | `table_not_found` |
| 409 | `table_full`, `nickname_taken` |
| 403 | `removed` |
| 410 | `table_closed` |

A resposta chega depois de a goroutine da mesa aceitar o pedido e gravar o novo `buy_in`.

## Arquivos estáticos

Fora de `/api` e `/ws`: os arquivos de `web/dist` embutidos e, para qualquer outra rota, o `index.html` (research R14).

## `GET /healthz`

`200 ok` se o banco responde. Usado pelo Render.
