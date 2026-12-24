# Contrato WebSocket: Sit & Go

## `/ws/me`

Presença da conta e avisos. Fecha com 4401 sem conta e 4404 com o Sit & Go desligado. Só o servidor fala:

```json
{ "type": "my_sit_and_go", "sitAndGo": { "id": 7, "buyIn": 1000, "seats": 4, "occupied": 3, "code": "" } }
```

Vem ao conectar e a cada mudança. `sitAndGo` é `null` fora de fila e partida.

## `/ws/tables/{code}`

`table_state` ganha `tournament`, `null` nas outras mesas:

| Campo | O que é |
|---|---|
| `level`, `nextSmallBlind`, `nextBigBlind` | nível da mão e próximos blinds |
| `nextLevelInMs`, `clockRunning` | quanto falta; 0 = já na próxima mão |
| `startsInMs` | espera antes da próxima mão, no início ou depois de queda |
| `paused` | todos os que restam estão ausentes |
| `prizes` | prêmio por posição |
| `standings` | `{nickname, isDeleted, stack, away, position, prize, isYou}`; `position` 0 = jogando |

`table.chipKind` pode ser `tournament`. `scoreboard` vem vazio. `leave` deixa a pessoa ausente e `sit_back` a traz de volta. Comandos de anfitrião, bots e `rebuy` são recusados. No fim, todos recebem `table_closed`.
