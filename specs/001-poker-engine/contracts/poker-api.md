# Contrato: API Go de `internal/poker`

Interface pública do pacote. É o que a entrega 2 (`internal/table`) e a 3 (`internal/bot`) vão consumir. Nomes finais podem ser ajustados no `/implement`, desde que o contrato de comportamento fique igual.

```go
package poker

// Start a hand. Returns an error (and no hand) if the config is invalid.
func NewHand(cfg HandConfig) (*Hand, error)

// Apply an action from seat. On error nothing changes.
// On success the hand advances by itself: closes the round, refunds the uncalled
// part, deals the next street, runs out the board when betting is over, settles.
func (h *Hand) Apply(seat int, a Action) error

// Who acts now and what they may do. ok == false when no one acts (hand finished).
func (h *Hand) Legal() (LegalActions, bool)

// What seat may see. seat == -1 gives the spectator view (public only).
func (h *Hand) View(seat int) PlayerView

// Final result. ok == false while the hand is running.
func (h *Hand) Result() (HandResult, bool)

func (h *Hand) Street() Street
func (h *Hand) Finished() bool

// Seat for the public view.
const Spectator = -1
```

Cartas e avaliação ficam em subpacotes (research R11):

```go
package card // internal/poker/card

// Full ordered 52-card deck, for tests and for the shuffler outside the engine.
func NewOrderedDeck() Deck
// Short card form ("Ks", "Td"), used by tests and the oracle file.
func Parse(s string) (Card, error) // ErrInvalid
func (c Card) String() string

package eval // internal/poker/eval, imports only card

// Best 5 of 5 to 7 cards (before the flop, ranks the 2 hole cards).
func Evaluate(cards []card.Card) HandRank
// <0, 0, >0 like cmp.Compare.
func Compare(a, b HandRank) int
```

`LegalActions.Types` sempre inclui `fold`, mesmo quando `check` é possível (como no `engine.js`).

## Erros

| Erro | Quando |
|---|---|
| `ErrPlayerCount` | menos de 2 ou mais de 9 jogadores com fichas, ou mais de 9 lugares |
| `ErrInvalidDealer` | dealer fora dos lugares ou sem jogador com fichas |
| `ErrInvalidBlinds` | blind não positivo ou small > big |
| `ErrInvalidStack` | pilha negativa |
| `ErrInvalidDeck` | baralho sem exatamente 52 cartas distintas |
| `ErrHandFinished` | ação depois do fim da mão |
| `ErrNotYourTurn` | lugar não é o da vez (inclui lugar vazio, desistente, all-in) |
| `ErrActionNotAllowed` | tipo fora de `LegalActions.Types` (ex.: `check` devendo, `raise` sem reabertura) |
| `ErrAmountTooLow` | `bet`/`raise` abaixo de `MinTo` (e abaixo de `MaxTo`) |
| `ErrAmountTooHigh` | `bet`/`raise` acima de `MaxTo` |

Checagem com `errors.Is`. Nenhuma mensagem contém carta.

## Garantias de comportamento

1. Mesmo `HandConfig` + mesmas ações → mesmos `View`, `Legal` e `Result` (RF-027).
2. `Apply` com erro → `View(s)` de todo `s` e `Legal()` idênticos aos de antes (RF-012).
3. `View(s)` nunca contém carta de outro lugar, exceto as reveladas (RF-016, RF-019), e nunca de quem desistiu (RF-025).
4. Soma de `FinalStacks` = soma de `Stacks` iniciais; nenhuma negativa (RF-023).
5. `poker`, `card` e `eval` não importam rede, banco, relógio, log, acaso, `os` nem pacote do módulo fora de `internal/poker` (RF-028).

## Oráculo de conferência

`internal/poker/testdata/reference_hands.json`, gerado por `internal/poker/testdata/gen_reference_hands.js` a partir de `docs/brief/reference/engine.js`:

```json
{
  "generatedBy": "engine.js",
  "hands": [
    {
      "stacks": [1200, 0, 340, 5000],
      "dealer": 2,
      "smallBlind": 25,
      "bigBlind": 50,
      "deck": ["Ks", "7h", "..."],
      "actions": [{ "seat": 3, "type": "raise", "amount": 150 }, { "seat": 0, "type": "call" }],
      "finalStacks": [1050, 0, 340, 5150],
      "pots": [300]
    }
  ]
}
```

`deck` já está na ordem de consumo do Go (inversa da do `engine.js`).
