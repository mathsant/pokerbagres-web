# Modelo de dados: Sit & Go

Migration `00006_add_tournaments.sql`, com `Down`.

## `tournaments`

| Campo | Regra |
|---|---|
| `id` | identidade |
| `buy_in`, `seat_count` | maiores que zero; 2 a 9 lugares |
| `status` | `waiting`, `starting`, `running`, `paused`, `finished`, `cancelled` |
| `structure` | JSON: fichas iniciais, níveis, duração, prêmios e prazos |
| `table_id` | a mesa, depois de cheia; única |
| `level_elapsed_ms` | tempo jogado, que define o nível |
| `winning_hand` | JSON com categoria e valores, só se foi mostrada |
| `created_at`, `started_at`, `finished_at` | UTC |

Índice único em (`buy_in`, `seat_count`) onde `status = 'waiting'`: uma partida aberta de cada tipo.

`waiting → starting → running ⇄ paused → finished`; de qualquer um não final para `cancelled`.

## `tournament_players`

| Campo | Regra |
|---|---|
| `id` | a inscrição; entra nas chaves da carteira |
| `tournament_id`, `account_id` | únicos juntos |
| `seat` | ordem de entrada, definida ao começar |
| `position`, `prize` | nulo e 0 até a pessoa terminar |
| `refund` | parte recebida num cancelamento depois do início |
| `ended_at` | eliminação, vitória ou cancelamento |

Índice único em `account_id` onde `ended_at IS NULL`: um Sit & Go por conta. Sair da fila apaga a linha.

Fichas de torneio, ausência e apelido ficam em `table_players`, como em toda mesa (`account_id` nulo, ver T4).

## Mudanças

- `tables.chip_kind` aceita `tournament`.
- `wallet_entries` ganha `tournament_id` e os tipos `tournament_buy_in` (< 0), `tournament_refund` e `tournament_prize` (> 0), sempre com `tournament_id` e sem `table_id`.

## Invariantes

- Σ fichas de torneio = fichas iniciais × jogadores, em qualquer gravação.
- Por partida: entradas − devoluções − prêmios = prêmio por pagar; zero em `finished` e `cancelled`.
