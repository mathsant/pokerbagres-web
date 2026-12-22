# Contrato: WebSocket da mesa

`GET /ws/tables/{code}`, com upgrade e o cookie `pb_guest` obrigatório (research R5). Quem não está sentado nessa mesa recebe `close 4403` (ou `4410` se a mesa está fechada, `4404` se não existe). Mensagens JSON com campo `type` em `snake_case` e campos em `camelCase`.

Ao conectar, a **primeira** mensagem é sempre um `table_state` completo (RF-022). Depois vem um `table_state` a cada mudança. Não há deltas (research R7).

## Cliente → servidor

Todo comando leva `actionSeq`, igual ao `stateSeq` do último `table_state` recebido. Se for diferente do atual, a resposta é `action_rejected` com `reason: "stale"` e nada muda (RF-023).

| `type` | Campos | Quem | Efeito |
|---|---|---|---|
| `player_action` | `actionSeq`, `action: "fold"\|"check"\|"call"\|"bet"\|"raise"\|"all_in"`, `amount?` (total na rodada, para `bet`/`raise`) | jogador da vez | aplica no motor |
| `sit_back` | `actionSeq` | jogador `sitting_out` | volta na próxima mão (RF-021) |
| `rebuy` | `actionSeq` | jogador `busted` | novo stack de 100 BB, `buy_in` (RF-026) |
| `leave` | `actionSeq` | qualquer sentado | sai; na mão, desiste na vez (RF-031) |
| `remove_player` | `actionSeq`, `seat` | criadora | tira e bloqueia (RF-032) |
| `close_table` | `actionSeq` | criadora | fecha a mesa (RF-033) |

## Servidor → cliente

### `table_state`

Visão montada só para quem recebe (`internal/table/view.go` → `internal/transport/message.go`).

```json
{
  "type": "table_state",
  "stateSeq": 412,
  "table": { "code": "7K2QM9XA", "name": "Mesa de terça", "smallBlind": 25, "bigBlind": 50,
             "seatCount": 6, "phase": "playing", "handSeq": 37, "dealerSeat": 3 },
  "you": { "seat": 0, "status": "active", "isHost": false, "holeCards": ["As", "Kd"],
           "bestHand": { "category": "one_pair", "ranks": ["A", "K", "Q", "9"], "cards": ["As","Ah","Kd","Qc","9s"] },
           "legal": { "types": ["fold","call","raise","all_in"], "callAmount": 100, "minTo": 250, "maxTo": 4900 } },
  "seats": [
    { "seat": 0, "nickname": "Bia", "stack": 4900, "status": "active", "connected": true,
      "inHand": true, "allIn": false, "streetBet": 50, "lastAction": "post_big_blind",
      "holeCards": null, "leavingAfterHand": false },
    null
  ],
  "hand": { "street": "preflop", "board": [], "pots": [], "potTotal": 75, "toAct": 0,
            "history": [{ "seat": 1, "street": "preflop", "type": "post_small_blind", "amount": 25 }],
            "result": null },
  "clock": { "seat": 0, "turnRemainingMs": 14200, "reserveRemainingMs": 30000, "usingReserve": false },
  "scoreboard": [{ "nickname": "Bia", "buyIns": 1, "stack": 4900, "net": -100, "seated": true }]
}
```

Regras da visão:

- `seats` tem `seatCount` posições; um lugar vago é `null`.
- `holeCards` de outro lugar só aparece depois de revelado pelo motor (all-in com mesa por abrir, ou showdown). De quem desistiu, nunca (RF-040).
- `you.holeCards`, `you.bestHand` e `you.legal` só existem para quem está na mão. `legal` só aparece na sua vez. Quem não está sentado não tem conexão, e quem está "de fora" ou `busted` recebe a visão pública da mão.
- `clock` usa durações restantes, não horários, então o relógio do celular não interfere. É `null` quando ninguém age.
- `hand` é `null` entre mãos e durante `waiting`. No `showdown_pause`, `hand.result` traz potes, vencedores (`seat`, `amount`, `rank`) e mãos mostradas.
- O `scoreboard` vem em todo `table_state`, porque é pequeno e o botão "Placar" só o mostra (RF-027, RF-029).
- Cartas no formato curto do motor (`"As"`, `"Td"`), e o front desenha. `category` e `ranks` viram texto pt-BR no front (research R13).

### `action_rejected`

```json
{ "type": "action_rejected", "actionSeq": 411, "reason": "stale" }
```

`reason`: `stale`, `not_your_turn`, `action_not_allowed`, `amount_too_low`, `amount_too_high`, `not_host`, `invalid_seat`, `not_allowed_now`. Só o remetente recebe, e o estado não muda. Nunca contém carta.

### `table_closed`

```json
{ "type": "table_closed", "scoreboard": [ScoreRow] }
```

Enviado a todos ao fechar (RF-035), seguido de `close 4410`.

### `removed`

`{ "type": "removed" }`, só para quem foi removido, ao fim da mão, seguido de `close 4403`.

## Conexão

- **Ping**: o servidor manda um ping a cada 20 s. Sem pong em 10 s, a conexão é fechada.
- **Reconexão** (cliente): espera crescente de 0,5 s, 1 s, 2 s até 5 s. Mostra "Reconectando…" enquanto isso. O primeiro `table_state` substitui tudo.
- **Fila de saída cheia**: o servidor fecha com `1008`, e o cliente reconecta (research R8).
- **Várias abas**: cada uma é uma conexão do mesmo jogador. As duas recebem o mesmo estado, e o `actionSeq` recusa a ação repetida.

## Teste de vazamento (obrigatório, antes do código)

`internal/transport/message_test.go`: para cada `type` acima e para cada resposta de erro HTTP, monta a mensagem em todas as fases de uma mão de 6 lugares e confere, para cada destinatário, que nenhuma carta fechada de outro jogador aparece no JSON serializado (procura pelo formato curto de todas as 52 cartas que o destinatário não pode ver).
