# Modelo de dados: Mesa privada por link

**Feature**: `specs/002-private-table` | **Data**: 2026-12-22

Duas camadas: o estado em memória, dono da goroutine da mesa (`internal/table`), e o estado salvo entre mãos (PostgreSQL). A mão em andamento só existe em memória (research R3). Fichas são sempre `int64`.

## Em memória (`internal/table`)

### `Table`

| Campo | Tipo | Regra |
|---|---|---|
| `id` | `int64` | id do banco |
| `code` | `string` | 8 caracteres base32 Crockford (R6) |
| `name` | `string` | 1 a 24 runas, sem espaços nas pontas |
| `smallBlind`, `bigBlind` | `int64` | um dos pares de `Rules.BlindOptions` |
| `seatCount` | `int` | `Rules.MinSeats`..`Rules.MaxSeats` (2..6) |
| `host` | `account.GuestID` | quem criou (RF-003) |
| `status` | `TableStatus` | `open` → `closed` (sem volta) |
| `dealerSeat` | `int` | −1 antes da primeira mão |
| `players` | `map[account.GuestID]*Player` | todos que já sentaram, inclusive quem saiu (linhas do placar) |
| `seats` | `[]account.GuestID` | `len = seatCount`; vazio = `""` |
| `hand` | `*poker.Hand` | nil entre mãos |
| `handSeq` | `int64` | número da mão; sobe a cada mão iniciada |
| `stateSeq` | `int64` | sobe a cada mudança visível; base do `actionSeq` (R7) |
| `entrySeq` | `int64` | próximo número de lançamento (R4) |
| `ledger` | `[]LedgerEntry` | lançamentos da mesa |
| `pending` | `[]LedgerEntry` | lançamentos ainda não gravados |
| `clock` | `*ActionClock` | nil quando ninguém age |
| `phase` | `Phase` | `waiting`, `playing`, `showdown_pause`, `closed` |
| `idleTimer` | `*time.Timer` | ativo só quando nenhum jogador está conectado (RF-034) |

### `Player` (linha do placar; `table_players` no banco)

| Campo | Tipo | Regra |
|---|---|---|
| `guest` | `account.GuestID` | único na mesa |
| `nickname` | `string` | 1 a 12 runas, sem espaços nas pontas |
| `nicknameKey` | `string` | chave normalizada (R10); única entre quem está **sentado** |
| `seat` | `int` | −1 quando `left` ou `removed` |
| `stack` | `int64` | ≥ 0; pilha no início da mão em curso enquanto ela não termina |
| `status` | `PlayerStatus` | ver transições |
| `timeoutsInARow` | `int` | mãos seguidas em que o tempo esgotou; zera ao agir a tempo |
| `connections` | `int` | conexões WebSocket abertas; `connected = connections > 0` (só em memória) |
| `leaveAfterHand` | `bool` | saída ou remoção pedida durante a mão |
| `removeAfterHand` | `bool` | remoção pela criadora pedida durante a mão |

`PlayerStatus`:

| Valor | Significado | Joga a próxima mão? |
|---|---|---|
| `active` | sentado, com fichas | sim |
| `sitting_out` | sentado, "de fora" (RF-020) | não; não paga blinds |
| `busted` | sentado, sem fichas, esperando novo stack | não |
| `left` | saiu; pilha final lançada como `cash_out` | — |
| `removed` | tirado pela criadora; bloqueado (RF-011) | — |

Transições (só entre mãos; pedidos durante a mão esperam o fim dela):

```
(novo) --sit--> active
active --2 mãos com tempo esgotado--> sitting_out --sit_back--> active
active --pilha 0 ao fim da mão--> busted --rebuy--> active
active|sitting_out|busted --leave--> left --sit (mesmo navegador)--> active (novo buy_in)
active|sitting_out|busted --remove (criadora)--> removed   (definitivo)
qualquer sentado --mesa fecha--> left (cash_out da pilha)
```

Aptos para a mão = `status == active` e `stack > 0`. A mão começa com ≥ 2 aptos (RF-012).

### `ActionClock`

| Campo | Tipo | Regra |
|---|---|---|
| `seat` | `int` | lugar da vez |
| `turnSeq` | `int64` | identifica a vez; timer de vez antiga é descartado |
| `turnEndsAt` | `time.Time` | início da vez + `Rules.TurnTime` |
| `reserveLeft` | `map[int]time.Duration` | por lugar; cheia (`Rules.ReserveTime`) no início de cada mão (RF-018) |
| `usingReserve` | `bool` | a vez passou dos 20 s |

Esgotado: `check` se estiver em `Legal().Types`, senão `fold` (RF-019); `timedOutThisHand[seat] = true`. Ao fim da mão: `timeoutsInARow++` para quem esgotou, `= 0` para quem agiu a tempo; com `≥ Rules.TimeoutsToSitOut` vira `sitting_out`.

### `LedgerEntry` (`table_ledger_entries`)

| Campo | Tipo | Regra |
|---|---|---|
| `seq` | `int64` | único por mesa; idempotência (R4) |
| `guest` | `account.GuestID` | dono |
| `kind` | `EntryKind` | `buy_in` ou `cash_out` |
| `amount` | `int64` | > 0 para `buy_in`; ≥ 0 para `cash_out` |
| `createdAt` | `time.Time` | UTC |

### `Scoreboard` (calculado, não salvo)

Por `Player`: `nickname`, `buyIns` (quantidade de `buy_in`), `stack` (pilha atual; 0 se `left`/`removed`), `net = stack + Σcash_out − Σbuy_in`. Ordenado por `net` desc e, no empate, por apelido. Invariantes (testados):

- `Σ net = 0` em todo instante entre mãos (RF-028).
- `Σ stack(sentados) + pote = Σ buy_in − Σ cash_out` em qualquer instante (RF-041).

### `Rules` (configuração, R12)

`TurnTime=20s`, `ReserveTime=30s`, `ShowdownPause=3s`, `StartingStackBB=100`, `BlindOptions=[(10,20),(25,50),(50,100),(100,200)]`, `MinSeats=2`, `MaxSeats=6`, `TimeoutsToSitOut=2`, `IdleClose=30m`.

## No banco (PostgreSQL, migration `00001_create_private_tables.sql`)

Nomes de tabela no plural, colunas em `snake_case`, datas em `timestamptz` UTC.

### `tables`

| Coluna | Tipo | Restrição |
|---|---|---|
| `id` | `bigint generated always as identity` | PK |
| `code` | `text` | `unique`, `not null`, `check (code ~ '^[0-9A-HJKMNP-TV-Z]{8}$')` |
| `name` | `text` | `not null`, `check (char_length(name) between 1 and 24)` |
| `small_blind`, `big_blind` | `bigint` | `not null`, `check (small_blind > 0 and big_blind >= small_blind)` |
| `seat_count` | `smallint` | `not null`, `check (seat_count between 2 and 9)` (o limite de 6 é regra de config) |
| `host_guest_id` | `text` | `not null` |
| `status` | `text` | `not null`, `check (status in ('open','closed'))` |
| `dealer_seat` | `smallint` | `not null default -1` |
| `hand_seq` | `bigint` | `not null default 0` |
| `created_at` | `timestamptz` | `not null default now()` |
| `closed_at` | `timestamptz` | nulo enquanto aberta |

Índice parcial `tables_open_idx on tables (id) where status = 'open'` para a carga na subida.

### `table_players`

| Coluna | Tipo | Restrição |
|---|---|---|
| `table_id` | `bigint` | FK `tables(id) on delete cascade` |
| `guest_id` | `text` | |
| `nickname` | `text` | `not null`, `check (char_length(nickname) between 1 and 12)` |
| `nickname_key` | `text` | `not null` |
| `seat` | `smallint` | nulo quando `left`/`removed` |
| `stack` | `bigint` | `not null`, `check (stack >= 0)` |
| `status` | `text` | `check (status in ('active','sitting_out','busted','left','removed'))` |
| `timeouts_in_a_row` | `smallint` | `not null default 0` |
| `updated_at` | `timestamptz` | `not null default now()` |

PK `(table_id, guest_id)`. Únicos parciais: `(table_id, seat) where seat is not null` e `(table_id, nickname_key) where seat is not null`.

### `table_ledger_entries`

| Coluna | Tipo | Restrição |
|---|---|---|
| `table_id` | `bigint` | FK `tables(id) on delete cascade` |
| `seq` | `bigint` | |
| `guest_id` | `text` | `not null` |
| `kind` | `text` | `check (kind in ('buy_in','cash_out'))` |
| `amount` | `bigint` | `not null`, `check (amount >= 0)` |
| `created_at` | `timestamptz` | `not null default now()` |

PK `(table_id, seq)`. Só `INSERT ... ON CONFLICT DO NOTHING`; nenhuma query de `UPDATE`/`DELETE` em `db/queries/`.

`Down` da migration: `drop table` das três, na ordem inversa.

### Fichas da mesa ao fechar

Ao fechar (RF-035): `cash_out` da pilha de cada sentado, `status = left`, `tables.status = 'closed'`, `closed_at = now()`, tudo numa transação. As linhas ficam para o placar final, mas a mesa não aceita mais nada e o convite responde "mesa fechada". Limpeza de mesas antigas fica para depois (não é requisito).

## Gravação (`Store`, interface declarada em `internal/table`)

```go
type Store interface {
	CreateTable(ctx context.Context, t NewTable) (id int64, err error)
	// SaveBetweenHands writes the whole between-hands snapshot in one transaction:
	// table row, every player row, and the pending ledger entries (idempotent).
	SaveBetweenHands(ctx context.Context, s Snapshot) error
	LoadOpenTables(ctx context.Context) ([]Snapshot, error)
	LoadTable(ctx context.Context, code string) (Snapshot, error) // closed tables too, for the scoreboard
}
```

Implementação em `internal/table/pgstore.go` sobre `internal/db` (sqlc). Em teste de unidade, `memStore` em `internal/table/memstore_test.go`.
