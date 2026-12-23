# Modelo de dados: Experiência da mesa

Sem mudança no banco.

## Servidor (`internal/table`)

### `Rules` (novos ou com padrão novo)

| Campo | Env | Padrão | Validação |
|---|---|---|---|
| `DealGrace` | `DEAL_GRACE` | 2,5 s | ≥ 0 |
| `FoldPause` | `FOLD_PAUSE` | 3 s | > 0 |
| `ShowdownPause` | `SHOWDOWN_PAUSE` | 7,5 s (era 3 s para tudo) | > 0 |
| `RunoutStreetPause` | `RUNOUT_STREET_PAUSE` | 2,5 s | ≥ 0 |
| `ReactionInterval` | `REACTION_INTERVAL` | 3 s | > 0 |

### `Table` e `Player`

- `Table.dealtTo []account.GuestID`: quem recebeu cartas em cada lugar nesta mão.
- `Table.startStacks []int64`: pilhas no começo da mão, para `HandNet`.
- `Table.boardSeen int`: cartas da mesa já vistas antes da última ação. Define a folga e as ruas do all-in.
- `Player.lastReaction time.Time`: hora da última reação aceita. Não é salva.
- `ActionClock.graceEndsAt time.Time`.

### `ReactionKind`

`clap`, `laugh`, `surprise`, `cry`, `fire`, `fish`. Outro valor → `ErrInvalidReaction`.

## Front (`web/src/features/table`)

### `Scene` e `Frame`

- `Scene`: `id`, `prev` e `next` (estados de origem), `frames`, `index`.
- `Frame`: `view` (visão a desenhar), `ms`, `motions`, `sounds` e o que a visão não diz: `deal` (`none`/`down`/`up`), `boardDown` (cartas da mesa ainda viradas), `flipFrom`, `folding` (lugares), `tagStreet`, `payouts`, `resultPending`.

### `HandSummary`

`handSeq`, `text`, `net` (ou `null`), `holeCards`, `board`, `shown[]` (`nickname`, `cards`, `hand`). Até 20, só em memória.

### `localStorage`

| Chave | Valor |
|---|---|
| `pokerbagres.sound` | `on` ou `muted`; ausente = `on` |
| `pokerbagres.muted.<code>` | lista JSON de `playerId` |

Sem `localStorage` (modo privado), a escolha vale até recarregar.
