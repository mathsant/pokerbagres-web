# Contratos: Revelar as mãos no fim

Muda só o que está aqui; o resto segue `specs/002-private-table/contracts/`.

## `POST /api/tables`

Campo novo, opcional: `"revealHands": true`. Ausente vale `false`.

`400 {"error": "reveal_not_allowed"}` com `visibility: "public"` ou `chipKind: "wallet"`.

## `GET /api/tables/{code}`

Campo novo: `"revealHands": boolean`.

## `table_state`

`table.revealHands: boolean`, sempre presente.

`hand.result.revealed`, só com a opção ligada e a mão terminada. Sem isso, o campo não vem.

```json
"revealed": [
  { "seat": 0, "nickname": "Bia", "holeCards": ["7h", "7d"], "folded": true,
    "rank": { "category": "one_pair", "ranks": ["7", "K", "9", "4"], "cards": ["7h", "7d", "Ks", "9c", "4d"] } },
  { "seat": 2, "nickname": "Matheus", "holeCards": ["As", "2c"], "folded": false, "rank": null }
]
```

- Uma entrada por jogador que recebeu cartas, igual para todos na mesa.
- `rank` é nulo se a mão acabou antes do flop.
- `result.shown` não muda: continua só com as mãos do showdown.
