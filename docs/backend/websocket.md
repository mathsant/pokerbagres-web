# WebSocket

Duas conexões, com mensagens JSON que têm sempre um `type`:

| Caminho | Para quê |
|---|---|
| `/ws/tables/{code}` | O jogo, para quem tem lugar na mesa ou espera um |
| `/ws/me` | O Sit & Go e a partida de liga da conta |

## Como a mesa funciona

```mermaid
sequenceDiagram
  participant P as Página
  participant S as Servidor
  P->>S: conecta
  S-->>P: table_state (stateSeq 41)
  P->>S: player_action (actionSeq 41)
  S-->>P: table_state (stateSeq 42)
  P->>S: player_action (actionSeq 41)
  S-->>P: action_rejected (stale)
```

- **O estado vem inteiro.** Cada `table_state` substitui o anterior; não há diferenças para somar.
- **Cada pessoa recebe o seu**, sem as cartas dos outros.
- **`actionSeq`** é o `stateSeq` do último estado visto. Se a mesa já mudou, o comando é recusado como `stale`. Assim, um clique atrasado nunca vira uma jogada em outra situação.
- **Uma recusa** vai só para quem mandou, e nada muda na mesa.
- **Várias abas** da mesma pessoa funcionam ao mesmo tempo.

## Do servidor para a mesa

| `type` | Conteúdo | Quando |
|---|---|---|
| `table_state` | `TableStateMessage` | Ao conectar e a cada mudança |
| `action_rejected` | `actionSeq`, `reason` | Um comando foi recusado |
| `reaction` | `seat`, `reaction` | Alguém reagiu |
| `table_closed` | `scoreboard`, `recap` opcional | A mesa fechou; a conexão termina |
| `removed` | | A pessoa foi removida; a conexão termina |
| `seat_lost` | `reason: "absent"` | Perdeu o lugar por ausência; a conexão termina |

### `table_state`

| Campo | O que tem |
|---|---|
| `stateSeq` | Número do estado |
| `table` | Código, nome, blinds, `phase`, `handSeq`, `dealerSeat`, `visibility`, `chipKind`, `closing`, `saving`, `revealHands`, `noRebuy`, `playTimeMs` e `playTimeRunning` |
| `you` | O lugar da pessoa (-1 sem lugar), situação, `isHost`, cartas, `bestHand`, `legal` e `handNet` |
| `seats` | Um item por lugar, nulo quando vazio |
| `hand` | Rodada, board, potes, vez, histórico e resultado; nulo entre as mãos |
| `clock` | De quem é a vez e quanto falta; nulo sem ninguém para agir |
| `scoreboard` | Entradas, pilha, saldo, `handsWon` e, na mesa sem reentrada, posição de cada um |
| `waitingCount` | Quantos esperam pelo lugar de um bot |
| `tournament` | Nível, próximos blinds, prêmios, colocação e `handsWon`; nulo fora de torneio |
| `match` | Partida da mesa sem reentrada: `status` (`waiting`, `starting`, `running`, `paused` ou `finished`), `canStart`, próximos blinds, quantos restam e `yourPosition`; nulo nas outras mesas |

Detalhes que importam:

- **`you.legal`** só existe na vez da pessoa. Traz os tipos de ação, quanto custa pagar e os limites `minTo` e `maxTo`, que são **totais** da rodada. O front não calcula nada disso.
- **`seats[].holeCards`** é nulo, menos para as próprias cartas e as que a mão expôs.
- **`seats[].playerId`** identifica a pessoa dentro daquela mesa. É um resumo que não revela o id dela.
- **`hand.result`** tem os vencedores de cada pote, `refund`, as cartas mostradas e as pilhas finais. `revealed` só vem em mesa com `revealHands`.
- **`clock`** traz durações, não horários, para não depender do relógio do aparelho: `graceRemainingMs`, `turnRemainingMs` e `reserveRemainingMs`.
- **`table.playTimeMs`** também é uma duração: o tempo desde a primeira mão. É nulo, e `handsWon` não vem, em mesa que [não contou desde o começo](domain.md#tempo-de-jogo-e-mãos-ganhas).
- **`closing`** avisa que a mesa fecha no fim da mão, e **`saving`**, que ela espera o banco.

## Da página para a mesa

| `type` | Campos | Quem |
|---|---|---|
| `player_action` | `action`, `amount` | Quem está na vez |
| `sit_back` | | Quem está de fora |
| `rebuy` | `amount`, só em mesa de carteira | Quem está sem fichas |
| `leave` | | Quem tem lugar ou espera um |
| `remove_player` | `seat` | Quem criou a mesa privada |
| `close_table` | | Quem criou a mesa privada |
| `start_match` | | Quem cuida da mesa sem reentrada, antes do início |
| `add_bot` | `seat`, `level` | Quem cuida dos bots |
| `set_bot_level` | `seat`, `level` | Quem cuida dos bots |
| `remove_bot` | `seat` | Quem cuida dos bots |
| `keep_bot` | `seat` | Quem cuida dos bots; desfaz a saída pedida durante a mão |
| `react` | `reaction` | Quem tem lugar; não precisa de `actionSeq` |

```json
{ "type": "player_action", "actionSeq": 41, "action": "raise", "amount": 200 }
```

`amount` vale para `bet` e `raise`, e é o total da rodada. Em um torneio só valem `player_action`, `sit_back` e `leave`; sair significa ficar ausente, com as fichas na mesa.

Depois do início de uma partida sem reentrada, `rebuy` e `add_bot` são recusados, e `leave` elimina a pessoa. Quem foi eliminado continua recebendo `table_state`, sem lugar.

## Motivos de recusa

| `reason` | Quando |
|---|---|
| `stale` | O estado mudou antes do comando |
| `not_your_turn` | Não é a vez da pessoa |
| `action_not_allowed` | A jogada não vale agora |
| `amount_too_low`, `amount_too_high` | Valor fora dos limites |
| `not_host` | Só quem cuida da mesa pode |
| `not_allowed_in_public` | Remover ou fechar em mesa pública |
| `bots_not_allowed` | Bots em mesa de carteira |
| `invalid_seat`, `invalid_level` | Lugar ou nível inválido |
| `invalid_reaction`, `reaction_limit` | Reação desconhecida ou cedo demais |
| `invalid_buy_in`, `insufficient_funds` | Compra fora dos limites ou sem saldo |
| `not_enough_players` | Começar com menos de 2 jogadores, ou só com bots |
| `try_again` | O banco não respondeu |
| `not_allowed_now` | Qualquer outro caso |

## Conexão da conta

`/ws/me` manda `my_sit_and_go` ao conectar e a cada mudança. A página não envia nada.

```json
{ "type": "my_sit_and_go", "sitAndGo": { "id": 12, "buyIn": 1000, "seats": 4, "occupied": 4, "code": "7K2QM9XA" }, "leagueMatch": null }
```

`code` fica vazio durante a fila. Quando aparece, a partida começou e a página leva a pessoa à mesa.

Manter essa conexão aberta é o que conta como presença na fila e nas partidas de liga.

## Fechamento

A conexão é aceita primeiro e só depois recusada, porque o navegador não vê o status HTTP de uma recusa.

| Código | Significado | A página reconecta? |
|---|---|---|
| 4401 | Sem conta, ou a sessão acabou | Não |
| 4403 | Sem lugar, removido ou perdeu o lugar | Não |
| 4404 | Mesa inexistente ou recurso desligado | Não |
| 4410 | Mesa fechada | Não |
| 1001 | Sem resposta ao ping | Sim |
| 1008 | A fila de mensagens encheu | Sim |
| 1011 | Erro interno | Sim |

Limites: 4 KiB por mensagem recebida, 16 mensagens na fila de saída, ping a cada 20 s com 10 s para a resposta, e 10 s por escrita.

Encerrar uma sessão, ao sair, trocar a senha ou apagar a conta, fecha as conexões dela.

## Criar ou mudar uma mensagem

1. Mude os tipos em `message.go` e, se for um conjunto de valores, também em `tygo.yaml`. Rode o `tygo`.
2. Trate o comando em `ws.go` e a regra em `internal/table`.
3. Teste que nenhuma carta alheia aparece na mensagem nova.
4. Trate a mensagem no [store da mesa](../frontend/state.md#estado-da-mesa).
5. Atualize esta página, as versões e os changelogs.
