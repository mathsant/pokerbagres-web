# Modelo de dados: Motor de poker

Tudo vive em memória, em `internal/poker`; `Card`/`Deck` ficam em `internal/poker/card` e `HandRank`/`Category` em `internal/poker/eval` (research R11). Nada é persistido nesta entrega. Fichas são sempre `int64`.

## Card

| Campo | Tipo | Regra |
|---|---|---|
| `Rank` | `Rank` (2..14; `Ace` = 14) | Ás vale 1 só na sequência A-2-3-4-5 |
| `Suit` | `Suit` (`Spades`, `Hearts`, `Diamonds`, `Clubs`) | não desempata |

`String()` devolve a forma curta (`"Ks"`, `"7h"`, `"Td"`), usada nos testes.

## Deck

`[]Card` com exatamente as 52 cartas distintas, na ordem de uso (índice 0 primeiro). Recebido de fora; o motor nunca embaralha.

## HandConfig (entrada de `NewHand`)

| Campo | Tipo | Regra |
|---|---|---|
| `Stacks` | `[]int64` | um item por lugar; `0` = lugar vazio; de 2 a 9 itens > 0; nenhum negativo; no máximo 9 lugares |
| `Dealer` | `int` | índice de lugar com pilha > 0 |
| `SmallBlind`, `BigBlind` | `int64` | `0 < SmallBlind <= BigBlind` |
| `Deck` | `Deck` | 52 cartas distintas |

## Player (interno)

| Campo | Significado |
|---|---|
| `seat` | índice do lugar |
| `stack` | fichas atrás |
| `holeCards` | 2 cartas |
| `streetBet` | aposta na rodada atual |
| `totalContributed` | total posto na mão |
| `folded`, `allIn` | estado |
| `hasActed` | agiu desde o último aumento completo |
| `lastAction` | última `ActionType` na mão (ou nenhuma) |

## Hand

| Campo | Significado |
|---|---|
| `players` | por lugar (`nil` = vazio ou sem fichas) |
| `dealer`, `smallBlindSeat`, `bigBlindSeat` | posições |
| `smallBlind`, `bigBlind` | valores |
| `deck`, `next` | baralho e índice da próxima carta |
| `street` | `Street`: `Preflop`, `Flop`, `Turn`, `River`, `Finished` |
| `board` | 0, 3, 4 ou 5 cartas |
| `toAct` | lugar da vez, ou `-1` |
| `currentBet` | maior aposta da rodada |
| `lastRaiseSize` | tamanho do último aumento completo (começa em `bigBlind`) |
| `cardsExposed` | se as cartas de quem disputa já foram reveladas (all-in sem apostas ou showdown) |
| `history` | `[]ActionRecord` públicos |
| `result` | `*HandResult` quando `street == Finished` |

**Transições de `street`**: `Preflop → Flop → Turn → River → Finished`. O showdown acontece dentro da passagem do river para `Finished` (como `Apply` avança sozinho, um estado `Showdown` nunca seria visível); se houve showdown se vê por `HandResult.Shown`. Se resta um jogador, vai direto para `Finished`. Se no máximo um jogador pode apostar, `cardsExposed = true` e as cartas restantes saem até o fim.

**Invariantes** (checados no teste de 100 mil mãos): soma de `stack + totalContributed` constante durante a mão; soma das pilhas finais = soma inicial; nenhuma pilha negativa; `toAct` sempre aponta para jogador não desistente e não all-in.

## Action / ActionType

`ActionType`: `Fold`, `Check`, `Call`, `Bet`, `Raise`, `AllIn` (texto: `fold`, `check`, `call`, `bet`, `raise`, `all_in`).
Só no histórico: `PostSmallBlind`, `PostBigBlind` (`post_small_blind`, `post_big_blind`); `Apply` recusa esses tipos.
`Action{Type, Amount}`: `Amount` só em `Bet`/`Raise`, e é o total da aposta do jogador na rodada.

## ActionRecord (histórico público)

`{Seat, Street, Type, Amount}` — `Amount` é o total da aposta na rodada depois da ação. Blinds entram como `ActionType` `PostSmallBlind`/`PostBigBlind`. Não tem carta.

## LegalActions

| Campo | Significado |
|---|---|
| `Seat` | quem está na vez |
| `Types` | tipos permitidos agora |
| `CallAmount` | quanto falta para pagar (limitado à pilha); 0 se pode passar |
| `MinTo`, `MaxTo` | limites do total de `Bet`/`Raise`; `MaxTo` = aposta atual + pilha |

`Raise`/`Bet` só aparecem se o jogador pode reabrir (RF-009) e tem fichas além do que paga.

## Pot

`{Amount, Eligible []int}` — `Eligible` = lugares não desistentes que contribuíram até o nível do pote.

## HandRank

| Campo | Significado |
|---|---|
| `Category` | `HighCard`, `OnePair`, `TwoPair`, `ThreeOfAKind`, `Straight`, `Flush`, `FullHouse`, `FourOfAKind`, `StraightFlush` (texto em `snake_case`) |
| `Ranks` | valores que definem a mão e os kickers, em ordem de desempate (ex.: dois pares K-7 com kicker J → `[K, 7, J]`) |
| `Cards` | as 5 cartas usadas |

Comparação (`eval.Compare`): categoria, depois `Ranks` em ordem. Naipe nunca conta.

## HandResult

| Campo | Significado |
|---|---|
| `Pots` | `[]PotResult{Amount, Winners []Award}` |
| `Award` | `{Seat, Amount, Rank *HandRank}` — `Rank` vazio quando ganhou sem showdown |
| `Refund` | `{Seat, Amount}` da aposta não paga, quando houver |
| `Shown` | mãos reveladas: `[]{Seat, HoleCards, Rank}` (vazio se ninguém chegou ao showdown) |
| `FinalStacks` | pilha por lugar ao fim da mão |

## PlayerView

| Campo | Significado |
|---|---|
| `Seat` | dono da visão (`Spectator` = `-1`, sem cartas próprias) |
| `Street`, `Dealer`, `SmallBlind`, `BigBlind`, `Board` | públicos |
| `Players` | por lugar: `Seat`, `Stack`, `StreetBet`, `InHand`, `AllIn`, `LastAction`, `HoleCards` (só as próprias, ou as reveladas por RF-016/RF-019) |
| `Pots`, `PotTotal` | potes atuais |
| `ToAct` | lugar da vez |
| `Legal` | `*LegalActions`, só se a vez é do dono da visão |
| `BestHand` | `*HandRank` com as próprias cartas + mesa (nil se desistiu ou para espectador); antes do flop avalia só as 2 cartas |
| `History` | `[]ActionRecord` |
| `Result` | `*HandResult` quando `Finished` |
