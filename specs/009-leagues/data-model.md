# Modelo de Dados: Ligas

Migration `00007_add_leagues.sql`.

## Tabelas novas

**`leagues`**: `id`, `name`, `invite_code` (único), `organizer_id` → `accounts` (nulo quando não sobra ninguém), `created_at`.

**`league_members`**: `id` (é o que as mensagens mostram, nunca o da conta), `league_id`, `account_id`, `joined_at`, `left_at`. Único por liga e conta: quem volta reusa a linha.

**`league_seasons`**: `id`, `league_id`, `number`, `matches` (1 a 100), `win_bonus`, `started_at`, `ended_at`. Único por liga e número.

**`league_matches`**: `id`, `season_id`, `starts_at`, `status`, `tournament_id` (único), `created_at`. Único por temporada e `starts_at` entre as marcadas. `tournament_id` existe se e só se `status = 'started'`.

**`league_confirmations`**: `match_id`, `account_id`, `confirmed_at`; chave primária nos dois primeiros. Depois do início, quem está aqui e não em `tournament_players` faltou.

## Alterações

- `tournaments.buy_in`: `>= 0`. Zero é partida de liga.
- `tournament_players.league`: `boolean NOT NULL DEFAULT false`; o índice de participação ativa vale só para `false`.

## Estados da partida

| `status` | Torneio | Conta no total da temporada | Pontua |
|---|---|---|---|
| `scheduled` | – | sim, ocupa vaga | não |
| `started` | em andamento | sim | não |
| `started` | `finished` | sim, é "jogada" | sim |
| `started` | `cancelled` | não | não |
| `missed` | – | não | não |
| `cancelled` | – | não | não |

Transições: `scheduled` → `started`, `missed` ou `cancelled`. Nenhuma volta.

## Volta da migration

Apaga as ligas e os torneios de liga, com suas mesas. Só para desenvolvimento.
