# Contrato: WebSocket da mesa (mudanças da entrega 6)

Base: contratos das entregas 2 a 5. Em mesa `wallet`, a conexão usa a sessão da conta; em mesa `table`, o cookie de convidado, como antes.

## Servidor → cliente

### `table_state`

- `table.chipKind`: `"table"` ou `"wallet"`.
- `table.closing`: fecha ao fim da mão. Nenhuma mão nova começa.
- `table.saving`: esperando o banco. Nenhuma mão começa.
- `scoreboard[].isDeleted`: conta apagada; `nickname` vazio.
- `seats[].leavingAfterHand`: também verdadeiro para quem foi removido e joga a mão até o fim.

O saldo da carteira não vai em nenhuma mensagem. O front busca `/api/me` depois de sentar, pegar novo stack, sair, ser removido, perder o lugar ou a mesa fechar.

### `seat_lost`

Também em mesa `wallet` privada.

### Fechamento `4401`

Sessão encerrada em "Sair da conta" ou ao apagar a conta, ou conexão em mesa `wallet` sem sessão. O cliente não reconecta: vai para "Entrar na mesa", com o botão do Google. O lugar continua da conta.

## Cliente → servidor

| `type` | Em mesa `wallet` |
|---|---|
| `rebuy` | exige `amount`, de 40 a 100 big blinds, e pilha zerada |
| `add_bot` e os outros de bot | `bots_not_allowed`, de quem for |
| `close_table` | durante a mão, espera o fim dela |
| `remove_player` | durante a mão, a pessoa joga até o fim e então sai |

Em mesa pública, `close_table` e `remove_player` continuam `not_allowed_in_public`.

`action_rejected.reason` ganha `bots_not_allowed`, `invalid_buy_in`, `insufficient_funds` e `try_again`.

## Teste de vazamento (antes do código)

`table_state` de mesa `wallet`, em cada fase e com `closing` e `saving`, não contém carta fechada de outra pessoa, saldo, e-mail nem id de conta.
