# Contrato: WebSocket da mesa (mudanças da entrega 4)

Base: contratos das entregas 2 e 3, que continuam valendo.

## Cliente → servidor

| `type` | Campos | Efeito | Recusa |
|---|---|---|---|
| `react` | `reaction: "clap"\|"laugh"\|"surprise"\|"cry"\|"fire"\|"fish"` | manda `reaction` a todas as conexões da mesa; não muda `stateSeq`; `actionSeq` é ignorado | `invalid_reaction`; `reaction_limit` (menos de `REACTION_INTERVAL` desde a última); `not_allowed_now` (sem lugar) |

## Servidor → cliente

### `reaction` (nova)

```json
{ "type": "reaction", "seat": 2, "reaction": "fish" }
```

Vai a todos os conectados, inclusive quem mandou e quem espera lugar. Não é guardada nem repetida na reconexão.

### `table_state` (campos novos)

| Campo | Regra |
|---|---|
| `clock.graceRemainingMs` | quanto falta da folga; 0 fora dela. Durante a folga, `turnRemainingMs` fica cheio. |
| `seats[].playerId` | identificador público da pessoa nesta mesa; não muda com lugar ou apelido. |
| `you.handNet` | ganho ou perda na mão, só com `hand.result` e para quem jogou a mão. |

Correção: durante a pausa, quem ocupa o lugar de alguém que jogou a mão não recebe as cartas nem o estado da mão dessa pessoa.

### `action_rejected`

`reason` ganha `invalid_reaction` e `reaction_limit`.

## HTTP

`GET /api/config` ganha `reactionIntervalMs`.

## Teste de vazamento (antes do código)

Pessoa que senta, na pausa, no lugar de um bot e no de uma pessoa que jogaram a mão: nenhuma carta fechada deles aparece na visão dela.
