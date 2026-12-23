# Modelo de Dados: Bots

**Feature**: `specs/003-table-bots` | **Base**: `specs/002-private-table/data-model.md`

Só o que muda em relação à entrega 2. As regras de lá continuam: o estado só é gravado entre mãos e a cada mudança, a mão em andamento é anulada numa queda, e o livro (`table_ledger_entries`) é imutável.

## Memória (`internal/table`)

### `Player` (muda)

| Campo | Tipo | Novo? | Regra |
|---|---|---|---|
| `Guest` | `account.GuestID` | — | Para bot: `bot:<base64url de 16 bytes>` (research B6). |
| `Bot` | `*BotInfo` | sim | `nil` para pessoa. |
| `SatSeq` | `int64` | sim | `Seq` do `buy_in` que sentou o jogador (B9). Define "o último que entrou". |
| `Played` | `bool` | sim | `true` desde a primeira mão em que recebeu cartas (B10). |
| `Status` | `PlayerStatus` | valor novo | `waiting`: pessoa sem lugar, esperando o lugar de um bot (B8). Bot só usa `active` e `left`. |
| `exitAfterHand` | `bool` | sim, não exportado | Bot removido durante a mão: joga até o fim e sai (B7). Só bots. |

`BotInfo`:

| Campo | Tipo | Regra |
|---|---|---|
| `Level` | `bot.Level` (`easy`, `medium`, `hard`) | Nível da mão em andamento. |
| `nextLevel` | `bot.Level` (vazio = sem troca) | Aplicado em `endHand`. Vale a última troca. |

### Transições do bot

```
(add_bot)            → active, sentado, buy_in de BotStackBB, SatSeq = seq do buy_in
active  + endHand com pilha 0     → active, novo buy_in (SatSeq não muda)
active  + set_bot_level (na mão)  → nextLevel; endHand aplica
active  + set_bot_level (fora)    → Level na hora
active  + remove_bot (na mão)     → exitAfterHand; endHand → left, cash_out
active  + keep_bot                → exitAfterHand = false
active  + remove_bot (fora)       → left, cash_out
active  + cede o lugar (B8)       → left, cash_out (entre mãos)
```

Bot nunca vira `sitting_out` nem `busted`, e o relógio não conta `TimeoutsInARow` para ele.

### Pessoa esperando lugar (`waiting`)

```
sit com a mesa cheia e bot cedível → waiting, Seat = -1, sem buy_in
waiting + seatWaiting() entre mãos → active, sentado, buy_in, SatSeq
waiting + leave                    → left (sem cash_out: não tinha fichas)
```

`seatWaiting()` roda ao fim da mão, ao sentar, ao sair, em toda mudança de bot entre mãos e ao carregar a mesa:

1. aplica as saídas marcadas (`exitAfterHand` dos bots; `leaveAfterHand`/`removeAfterHand` das pessoas já são aplicados em `endHand`);
2. para cada `waiting`, na ordem de chegada: lugar vago → senta; senão, o bot `active` com maior `SatSeq` sai com `cash_out` e a pessoa senta no lugar dele.

**Pode sentar** quando `#waiting < #lugares vagos + #bots com exitAfterHand + #bots sem exitAfterHand`. Se há lugar vago e ninguém esperando, senta direto, como na entrega 2.

**Bots que vão ceder** (só para a visão, durante a mão): os k bots sem `exitAfterHand` de maior `SatSeq`, com `k = max(0, #waiting − #lugares vagos − #bots com exitAfterHand)`.

### Regras de mão

- **Aptos** (`canPlay`) não muda. **Começar mão** passa a exigir ≥ 2 aptos com ≥ 1 pessoa apta (B12).
- Ao dar as cartas, todo jogador com `dealt[s]` recebe `Played = true`.
- **Conservação** (RF-015): `Σ stack + pote = Σ buy_in − Σ cash_out`, agora com bots no somatório. Pessoas `waiting` não têm fichas nem lançamentos.

### Placar (`ScoreRow`)

Ganha `IsBot bool`. Linhas omitidas: bot com `Played == false` que já saiu (B10) e pessoa `waiting` sem nenhum `buy_in`. A soma de `Net` de todas as linhas, inclusive as omitidas (que têm `Net = 0`), é zero.

### `Rules` (muda)

| Campo | Padrão | Env | Validação |
|---|---|---|---|
| `BotThinkMin` | 1 s | `BOT_THINK_MIN` | > 0 |
| `BotThinkMax` | 4 s | `BOT_THINK_MAX` | ≥ mín, < `TurnTime` |
| `BotStackBB` | 100 | `BOT_STACK_BB` | > 0 |
| `BotNames` | Traíra, Dourado, Piaba, Pintado, Lambari, Cascudo, Tucunaré, Surubim | `BOT_NAMES` (vírgulas) | `len ≥ MaxSeats`, cada nome um apelido válido, chaves distintas |

## Banco

### Migration `db/migrations/00002_add_table_bots.sql`

```sql
-- +goose Up
ALTER TABLE table_players
    ADD COLUMN bot_level       text    CHECK (bot_level IN ('easy', 'medium', 'hard')),
    ADD COLUMN sat_seq         bigint  NOT NULL DEFAULT 0,
    ADD COLUMN exit_after_hand boolean NOT NULL DEFAULT false,
    ADD COLUMN played          boolean NOT NULL DEFAULT false;
ALTER TABLE table_players DROP CONSTRAINT table_players_status_check;
ALTER TABLE table_players ADD CONSTRAINT table_players_status_check
    CHECK (status IN ('active', 'sitting_out', 'busted', 'left', 'removed', 'waiting'));

-- +goose Down
DELETE FROM table_players WHERE status = 'waiting';
ALTER TABLE table_players DROP CONSTRAINT table_players_status_check;
ALTER TABLE table_players ADD CONSTRAINT table_players_status_check
    CHECK (status IN ('active', 'sitting_out', 'busted', 'left', 'removed'));
ALTER TABLE table_players
    DROP COLUMN played,
    DROP COLUMN exit_after_hand,
    DROP COLUMN sat_seq,
    DROP COLUMN bot_level;
```

O nome da restrição (`table_players_status_check`) é o gerado pelo Postgres para o `CHECK` em linha da migration 00001; o `/implement` confere com `\d table_players` antes de escrever. `sat_seq` das linhas antigas fica 0, o que é correto: só serve para ordenar bots, e não havia bots.

`bot_level` grava o nível **depois** da mão em andamento (`nextLevel` se houver), e `exit_after_hand` a remoção marcada (B11). `table_ledger_entries` não muda: bots usam `buy_in`/`cash_out` com o `guest_id` sintético.

### Queries (`db/queries/tables.sql`)

`UpsertTablePlayer` e `ListTablePlayers` passam a incluir as quatro colunas. Nenhuma query nova.

### `Store` / `Snapshot`

`PlayerRecord` ganha `BotLevel bot.Level` (`""` para pessoa), `SatSeq int64`, `ExitAfterHand bool`, `Played bool`. A interface `Store` não muda. `newTable`, ao carregar, aplica `exit_after_hand` e roda `seatWaiting()` antes de `maybeStartHand`.

## Pacote `internal/bot`

| Tipo | Campos |
|---|---|
| `Level` | `string`: `easy`, `medium`, `hard`. `ParseLevel(string) (Level, error)`. |
| `params` (não exportado) | `sims`, `noise`, `slack`, `bet`, `bluff`, `fear`, `enter`, por nível (research B3). |

Sem estado entre chamadas: o que o bot "lembra" está todo na visão (`History`).
