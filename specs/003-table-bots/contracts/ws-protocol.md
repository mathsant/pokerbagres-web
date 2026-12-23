# Contrato: WebSocket da mesa (mudanças da entrega 3)

Base: `specs/002-private-table/contracts/ws-protocol.md`, que continua valendo. Aqui só o que muda.

## Conexão

Quem está esperando o lugar de um bot (`status: "waiting"`) também conecta: recebe `table_state` com `you.seat = -1` e a visão pública da mão, como um espectador. Quem não está sentado nem esperando continua recebendo `close 4403`.

## Cliente → servidor (comandos novos, só da criadora)

Todos levam `actionSeq`. Vindos de outra pessoa → `action_rejected` com `reason: "not_host"`, e nada muda (RF-003).

| `type` | Campos | Efeito | Recusa |
|---|---|---|---|
| `add_bot` | `actionSeq`, `seat`, `level: "easy"\|"medium"\|"hard"` | senta um bot no lugar vago `seat`; joga a partir da próxima mão (RF-006) | `invalid_seat` (lugar ocupado ou fora da mesa), `invalid_level` |
| `set_bot_level` | `actionSeq`, `seat`, `level` | troca o nível; na mão, vale na próxima (RF-007) | `invalid_seat` (sem bot no lugar), `invalid_level` |
| `remove_bot` | `actionSeq`, `seat` | fora de mão sai na hora; na mão, joga até o fim e sai (RF-008) | `invalid_seat`, `not_allowed_now` (já marcado) |
| `keep_bot` | `actionSeq`, `seat` | desfaz `remove_bot` enquanto a mão não acabou | `invalid_seat`, `not_allowed_now` (nada marcado) |

`reason` ganha `invalid_level`.

## Servidor → cliente

### `table_state` (campos novos)

```json
{
  "you": { "seat": -1, "status": "waiting", "isHost": false },
  "seats": [
    { "seat": 1, "nickname": "Dourado", "stack": 5000, "status": "active", "connected": false,
      "inHand": false, "allIn": false, "streetBet": 0, "lastAction": "", "holeCards": null,
      "leavingAfterHand": false, "joiningNextHand": true,
      "bot": { "level": "medium" } }
  ],
  "waitingCount": 1,
  "scoreboard": [{ "nickname": "Dourado", "buyIns": 1, "stack": 5000, "net": 0, "seated": true, "isBot": true }]
}
```

| Campo | Regra |
|---|---|
| `you.status` | ganha `"waiting"`: sem lugar, entra na próxima mão no lugar de um bot. |
| `seats[].bot` | `{ "level" }` para bot, `null` para pessoa. O nível é público, porque a placa diz "bot nível médio" (RF-011). Para bot, `level` é o da mão em andamento; a troca pendente não aparece. |
| `seats[].joiningNextHand` | sentado durante a mão em andamento e fora dela ("Entra na próxima"). Vale para bots e pessoas. |
| `seats[].leavingAfterHand` | agora também `true` para bot com `remove_bot` marcado e para bot que vai ceder o lugar (research B8). |
| `seats[].connected` | sempre `false` para bot; o front não mostra "Desconectado" quando `bot != null`. |
| `waitingCount` | quantas pessoas esperam o lugar de um bot. |
| `scoreboard[].isBot` | linha de bot, com o selo "bot" (RF-014). |

As regras de visão da entrega 2 valem para os bots: as cartas fechadas de um bot nunca aparecem para ninguém antes de o motor revelá-las.

## Teste de vazamento (obrigatório, antes do código)

`internal/transport/message_test.go` e `internal/table/view_test.go` ganham:

- uma mão de 6 lugares com bots e uma pessoa `waiting`: para cada destinatário, inclusive o `waiting`, nenhuma carta fechada de outro lugar (bots incluídos) aparece no JSON, em todas as fases;
- os erros dos comandos novos não contêm carta;
- o registro de uma mão com bots (`log_test.go`) não contém carta, inclusive nas linhas sobre a decisão do bot.
