# Contrato: WebSocket da mesa (mudanças da entrega 5)

Base: contratos das entregas 2 a 4, que continuam valendo.

## Servidor → cliente

### `table_state`

- `table.visibility`: `"private"` ou `"public"`.
- `you.isHost`: em mesa pública, pode mudar durante a mesa. De falso para verdadeiro, a tela avisa "Agora você cuida dos bots".

### `seat_lost` (nova)

```json
{ "type": "seat_lost", "reason": "absent" }
```

Enviada a cada conexão de quem perdeu o lugar por ausência. Depois dela o servidor fecha com `4403`, e o cliente não reconecta: vai para "Entrar na mesa" com o motivo.

## Cliente → servidor

| `type` | Em mesa pública |
|---|---|
| `add_bot`, `set_bot_level`, `remove_bot`, `keep_bot` | só o `host` atual; dos outros, `not_host` |
| `remove_player`, `close_table` | sempre `not_allowed_in_public`, até para o `host` |

`action_rejected.reason` ganha `not_allowed_in_public`. Nada muda em mesa privada.

## Teste de vazamento (antes do código)

`table_state` de mesa pública, `seat_lost`, a lista e os erros novos não contêm carta fechada de outra pessoa, nem o endereço do criador, nem id de convidado.
