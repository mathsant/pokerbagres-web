# Contrato HTTP: Sit & Go

Com ele desligado, todas respondem 403 `sit_and_go_disabled`. `GET /api/config` ganha `sitAndGo`.

| Rota | Quem | Resposta |
|---|---|---|
| `GET /api/sit-and-go` | qualquer pessoa | `SitAndGoList`: partidas abertas, fichas iniciais, níveis e duração |
| `POST /api/sit-and-go/{id}/entry` | conta | `Me`. Repetir não cobra de novo |
| `DELETE /api/sit-and-go/{id}/entry` | conta | `Me`. Repetir não devolve de novo |
| `GET /api/sit-and-go/results/{code}` | quem jogou | `SitAndGoResult` |

Erros:

| Código | HTTP | Quando |
|---|---|---|
| `signed_out` | 401 | sem conta |
| `insufficient_funds` | 409 | saldo menor que a entrada |
| `tournament_full` | 409 | encheu, ou não existe mais |
| `tournament_started` | 409 | sair depois de encher |
| `in_tournament` | 409 | já está em outro; também ao mudar apelido ou apagar a conta. O link da partida vem em `sitAndGo` de `GET /api/me` |
| `result_not_found` | 404 | não existe ou a pessoa não jogou |
| `tournament_table` | 409 | sentar por `/api/tables/{code}/seat` |
| `tournament_over` | 410 | `GET /api/tables/{code}` de partida terminada |

`Me` ganha `sitAndGo`: `{id, buyIn, seats, occupied, code}` ou `null`; `code` vazio enquanto está na fila.
`WalletEntry` ganha `resultCode`, quando o movimento é de uma partida que a pessoa jogou.
