# Contrato: API Go de `internal/table`

É o que `internal/transport` consome. Os nomes podem mudar no `/implement`, desde que o comportamento seja o mesmo. Toda chamada vira um comando enviado à goroutine da mesa e espera a resposta (ou o `ctx`). Nada lê o estado de fora.

```go
package table

// Registry owns the open tables of this process.
type Registry struct{ /* mu sync.Mutex guards only the map */ }

func NewRegistry(store Store, rules Rules, shuffle Shuffler, log *slog.Logger) *Registry
// Load starts a goroutine for every open table in the store (server start).
func (r *Registry) Load(ctx context.Context) error
func (r *Registry) Create(ctx context.Context, host account.GuestID, cfg CreateConfig) (code string, err error)
// Get returns the table, or ErrNotFound / ErrClosed (closed tables are not kept in memory).
func (r *Registry) Get(code string) (*Table, error)
// Summary works for closed tables too (final scoreboard).
func (r *Registry) Summary(ctx context.Context, code string, you account.GuestID) (Summary, error)
func (r *Registry) Shutdown(ctx context.Context) // stops goroutines without annulling saved state

func (t *Table) Sit(ctx context.Context, g account.GuestID, nickname string) (seat int, err error)
// Connect registers a connection. The first view arrives on the returned channel
// before any other; the channel is closed when the table drops the connection.
func (t *Table) Connect(ctx context.Context, g account.GuestID) (<-chan Outbound, func(), error)
func (t *Table) Do(ctx context.Context, g account.GuestID, c Command) error
```

`Command` é uma das structs `PlayerAction`, `SitBack`, `Rebuy`, `Leave`, `RemovePlayer` e `CloseTable`. Cada uma leva `ActionSeq int64`. `Outbound` é um `TableView`, `Rejected`, `Closed` ou `Removed`, e `internal/transport` o transforma na mensagem JSON.

## Erros (sentinelas, checagem com `errors.Is`)

| Erro | Quando |
|---|---|
| `ErrNotFound` | código inexistente |
| `ErrClosed` | mesa fechada |
| `ErrTableFull` | sem lugar livre |
| `ErrNicknameTaken` | chave do apelido já usada por alguém sentado |
| `ErrInvalidNickname` | vazio ou mais de 12 runas |
| `ErrRemoved` | navegador removido pela criadora |
| `ErrNotSeated` | conectar ou agir sem estar sentado |
| `ErrStale` | `ActionSeq` diferente do `stateSeq` atual |
| `ErrNotHost` | comando de criadora vindo de outra pessoa |
| `ErrNotAllowedNow` | ex.: `Rebuy` sem estar `busted`, `SitBack` sem estar `sitting_out` |
| `poker.Err*` | erros do motor, repassados com `%w` |

Nenhum erro contém carta, e `internal/transport` mapeia cada um para o `reason`/`error` dos contratos.

## Garantias de comportamento (cada uma com teste)

1. Comando com erro → nenhum `stateSeq` novo, nenhuma visão enviada, nada gravado.
2. A primeira mensagem de `Connect` é a visão completa do jogador.
3. A mão começa sozinha com ≥ 2 aptos. A próxima começa `ShowdownPause` depois do fim da anterior.
4. Tempo da vez e reserva conforme `Rules`. Ao esgotar, o jogador passa se puder, senão desiste. Com `TimeoutsToSitOut` mãos seguidas esgotadas, fica `sitting_out` (testado com `testing/synctest`).
5. Ao fim de cada mão e a cada mudança entre mãos, `Store.SaveBetweenHands` é chamado com o estado inteiro.
6. Morte da goroutine no meio da mão seguida de `Registry.Load` → pilhas iguais às do início da mão (research R17).
7. `Σ stack + pote = Σ buy_in − Σ cash_out` depois de todo comando. `Σ net = 0` entre mãos.
8. Sem conexão de nenhum jogador por `IdleClose`, a mesa fecha como em `CloseTable`.
9. Nenhuma visão para um jogador contém carta fechada de outro (`view_test.go`, antes do código).
