# Modelo de dados: Mesas públicas

## Banco: `db/migrations/00003_add_public_tables.sql`

Colunas novas em `tables`:

| Coluna | Tipo | Regra |
|---|---|---|
| `visibility` | `text not null default 'private'` | `private` ou `public` |
| `creator_guest_id` | `text not null` | preenchida com `host_guest_id` nas mesas que já existem |
| `creator_address` | `text` | só em mesa pública aberta; `CHECK (creator_address IS NULL OR (visibility = 'public' AND status = 'open'))` |

`host_guest_id` passa a ser quem cuida dos bots agora.

**Down**: fecha as mesas públicas abertas (`status`, `closed_at`, endereço nulo) e remove as três colunas. Sem isso elas virariam privadas abertas.

**Consultas** (`db/queries/tables.sql`): `CreateTable` recebe as três colunas. `UpdateTable` passa a gravar `host_guest_id` e zera `creator_address` quando `status = 'closed'`.

## Servidor (`internal/table`)

### `Rules` (novos)

| Campo | Env | Padrão | Validação |
|---|---|---|---|
| `PublicTables` | `PUBLIC_TABLES` | `false` | só `true` ou `false`; outro valor impede a subida |
| `PublicTablesPerGuest` | `PUBLIC_TABLES_PER_GUEST` | 1 | > 0 |
| `PublicTablesPerAddress` | `PUBLIC_TABLES_PER_ADDRESS` | 5 | > 0 |
| `PublicAbsenceLimit` | `PUBLIC_ABSENCE_LIMIT` | 5 min | > 0 |
| `PublicIdleClose` | `PUBLIC_IDLE_CLOSE` | 5 min | > 0 |
| `BlockedTerms` | `BLOCKED_TERMS` | lista embutida | nenhum termo vazio depois de normalizado |

`CLIENT_IP_HEADER` fica em `transport.Deps`, não em `Rules`.

### `Table`

- `public bool` e `creator account.GuestID`: não mudam. O texto `private`/`public` só existe no banco e na API.
- `host account.GuestID`: muda só em mesa pública (P4).

`TableRecord` e `NewTable` ganham `Public`, `Creator` e, em `NewTable`, `CreatorAddress`. O `LoadOpenTables` também devolve o endereço, para refazer o limite.

### `Player` (só em memória)

- `absentTimer *time.Timer`: ligado enquanto a pessoa está ausente. É o `absent_since` da spec.
- `lostSeat bool`: perdeu o lugar por ausência. Volta a falso ao sentar.

**Ausente** = pessoa sentada em mesa pública que está `sitting_out`, `busted` ou sem conexão.

`seated_at` da spec é o `SatSeq` que já existe.

### `publicIndex` (do `Registry`, com mutex próprio)

- `publicByCreator map[account.GuestID]int` e `publicByAddress map[string]int`.
- `publicSeat map[account.GuestID]string`: código da mesa pública em que a pessoa está.
- `listings map[string]Listing`.

### `Listing`

`Code`, `Name`, `SmallBlind`, `BigBlind`, `SeatCount`, `People`, `Bots`, `CanSit`, `id` (para a ordem). Existe só com pelo menos uma pessoa sentada e conectada. `People` conta quem está sentado, mesmo sem conexão. `CanSit` é o mesmo do resumo do convite.

### Erros novos

`ErrPublicDisabled`, `ErrGuestTableLimit`, `ErrAddressTableLimit`, `ErrBlockedName`, `ErrBlockedNickname`, `ErrNotAllowedInPublic` e `SeatedElsewhereError{Code, Name}`.

## Transições

- **`host`**: criador → quem senta, se o `host` não está sentado → ao vagar o lugar do `host`, a pessoa com menor `SatSeq`. Sem ninguém, fica como está até alguém sentar.
- **Presença**: presente → ausente (liga o timer) → presente (desliga) ou lugar perdido (`left`, com `cash_out` no livro).
- **Mesa pública**: aberta → fechada por falta de gente ou no `Load` com a configuração desligada. Nunca por comando.

## Invariantes

- Soma dos saldos do placar é zero depois de qualquer saída por ausência ou fechamento.
- `publicSeat` tem a pessoa se, e só se, ela está sentada ou esperando em uma mesa pública aberta.
- Mesa privada nunca entra em `listings`, nos contadores nem em `publicSeat`.
