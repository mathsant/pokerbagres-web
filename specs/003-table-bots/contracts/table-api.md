# Contrato: API Go de `internal/table` e `internal/bot`

Base: `specs/002-private-table/contracts/table-api.md`, que continua valendo. Os nomes podem mudar no `/implement`, desde que o comportamento seja o mesmo.

## `internal/bot` (novo, puro)

```go
package bot

// Level is how well a bot plays.
type Level string

const (
	Easy   Level = "easy"
	Medium Level = "medium"
	Hard   Level = "hard"
)

// ErrInvalidLevel is returned by ParseLevel.
var ErrInvalidLevel = errors.New("bot: invalid level")

func ParseLevel(s string) (Level, error)

// Decide picks an action for the owner of view, which must be on their turn
// (view.Legal != nil). It sees only view: no deck, no other hole cards. The
// returned action is always one of view.Legal.Types, with an amount inside
// [MinTo, MaxTo] for Bet and Raise. rng is the only source of randomness.
func Decide(view poker.PlayerView, level Level, rng *rand.Rand) poker.Action
```

Imports permitidos: `internal/poker`, `internal/poker/card`, `internal/poker/eval`, `math/rand/v2` e a biblioteca padrão sem rede, arquivo, relógio ou log. Um `purity_test.go`, como o do motor, garante isso.

## `internal/table` (mudanças)

```go
type CreateConfig struct {
	Name       string
	SmallBlind int64
	BigBlind   int64
	Seats      int
	Bots       int       // 0..Seats-1
	BotLevel   bot.Level // required when Bots > 0
}

// Commands of the host, each with ActionSeq like the others.
type AddBot struct {
	ActionSeq int64
	Seat      int
	Level     bot.Level
}
type SetBotLevel struct {
	ActionSeq int64
	Seat      int
	Level     bot.Level
}
type RemoveBot struct {
	ActionSeq int64
	Seat      int
}
type KeepBot struct {
	ActionSeq int64
	Seat      int
}

// Sit returns seat = -1 when g queues for a bot's seat (the HTTP answer
// derives waiting from it).
func (t *Table) Sit(ctx context.Context, g account.GuestID, nickname string) (seat int, err error)
```

`NewRegistry` não muda: cada mesa cria o próprio gerador `math/rand/v2` PCG com semente de `crypto/rand` (`newBotRand`), e os testes trocam `Table.botRand` e `Table.decide` direto, por estarem no mesmo pacote. Decidido no `/implement` por ser mais simples que um parâmetro novo usado só por testes.

Erros novos: `ErrInvalidBots` (criação) e `bot.ErrInvalidLevel`, repassado.

## Garantias de comportamento (cada uma com teste)

1. Só `t.host` executa `AddBot`, `SetBotLevel`, `RemoveBot` e `KeepBot`. De outro → `ErrNotHost`, nada muda.
2. O bot adicionado durante uma mão não recebe cartas nela e recebe na seguinte.
3. A troca de nível durante uma mão não muda o nível usado nela. Na próxima, vale o último nível pedido.
4. O bot removido durante a mão joga até o fim, sem desistir de propósito, e sai com `cash_out`. `KeepBot` antes do fim desfaz a saída.
5. A entrada de `Decide` é `reflect.DeepEqual` a `hand.View(seat)` do bot e não contém carta fechada de outro lugar.
6. A ação do bot é aplicada entre `BotThinkMin` e `BotThinkMax` depois do início da vez (`testing/synctest`).
7. Um `Decide` que não responde a tempo cai no fim do tempo: passa ou desiste. O bot não fica `sitting_out`.
8. Bot com pilha 0 no fim da mão recebe outro `buy_in` de `BotStackBB` e joga a próxima.
9. Mesa cheia com k bots: as k primeiras pessoas ficam `waiting`, a k+1-ésima recebe `ErrTableFull`. Ao fim da mão, cada `waiting` senta no lugar do bot com maior `SatSeq`.
10. Sem pessoa apta, nenhuma mão começa, mesmo com ≥ 2 bots. Quando uma pessoa fica apta, a mão começa.
11. `Σ stack + pote = Σ buy_in − Σ cash_out` depois de todo comando, e `Σ net = 0` entre mãos, com bots, trocas, saídas e novos stacks.
12. Queda no meio da mão com bot removido, nível trocado e pessoa `waiting` → ao carregar, o bot saiu, o nível novo vale e a pessoa está sentada.
13. Bots não abrem conexão nem seguram o fechamento por inatividade.
