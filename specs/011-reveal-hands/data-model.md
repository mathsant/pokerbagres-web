# Modelo de dados: Revelar as mãos no fim

## `tables` (migration 00009)

| Coluna | Tipo | Regra |
|---|---|---|
| `reveal_hands` | `boolean NOT NULL DEFAULT false` | Só `true` com `visibility = 'private'` e `chip_kind = 'table'` |

Escrita só na criação. As mesas existentes ficam com `false`. O Down remove a coluna.

## `poker.DealtHand` (só em memória)

| Campo | O que é |
|---|---|
| `Seat` | lugar |
| `HoleCards` | as duas cartas |
| `Folded` | desistiu, o que inclui quem saiu da mesa durante a mão |
| `Rank` | melhor mão com as cartas da mesa abertas; nulo antes do flop |

Só existe em mão terminada. Uma mão anulada não tem nenhuma.

## `table.RevealedHand`

`DealtHand` mais `Nickname`, de quem recebeu as cartas, mesmo que o lugar já seja de outra pessoa.
