# Banco de dados

PostgreSQL 18, com `pgx` e consultas geradas pelo `sqlc`.

## Visão geral

```mermaid
erDiagram
  tables ||--o{ table_players : tem
  tables ||--o{ table_ledger_entries : registra
  accounts ||--o{ sessions : abre
  accounts ||--o{ email_flows : pede
  accounts ||--o{ wallet_entries : movimenta
  accounts |o--o{ table_players : senta
  tables |o--o| tournaments : joga
  tournaments ||--o{ tournament_players : tem
  accounts ||--o{ tournament_players : entra
  tables |o--o{ wallet_entries : origina
  tournaments |o--o{ wallet_entries : origina
  leagues ||--o{ league_members : reúne
  accounts ||--o{ league_members : participa
  leagues ||--o{ league_seasons : tem
  league_seasons ||--o{ league_matches : agenda
  league_matches ||--o{ league_confirmations : recebe
  accounts ||--o{ league_confirmations : confirma
  league_matches |o--o| tournaments : vira
```

## Tabelas

### `tables`

Uma linha por mesa, aberta ou fechada.

| Coluna | O que é |
|---|---|
| `id`, `code` | Id interno e código do convite, único |
| `name`, `small_blind`, `big_blind`, `seat_count` | Configuração. O banco aceita de 2 a 9 lugares |
| `host_guest_id`, `creator_guest_id` | Quem cuida da mesa agora e quem a criou |
| `creator_address` | Endereço de quem criou. Só existe enquanto uma mesa pública está aberta |
| `status`, `closing` | `open` ou `closed`, e se fecha no fim da mão |
| `visibility` | `private` ou `public` |
| `chip_kind` | `table`, `wallet` ou `tournament` |
| `reveal_hands` | Só em mesa privada com fichas da mesa |
| `no_rebuy` | Mesa sem reentrada; nunca em mesa de torneio |
| `match_state` | `jsonb` com a partida da mesa sem reentrada: níveis, tempo jogado e posições. Nulo antes do início |
| `night_stats` | `jsonb` com o que a mesa privada guarda para a resenha; nulo em mesa pública, de torneio ou anterior à coluna |
| `first_hand_at` | Começo da primeira mão. Nulo antes dela, e em mesa que já tinha mãos jogadas quando a coluna foi criada |
| `dealer_seat`, `hand_seq` | Onde o jogo parou |
| `created_at`, `closed_at` | Datas |

### `table_players`

Uma linha por pessoa ou bot que já sentou. A chave é `(table_id, guest_id)`.

| Coluna | O que é |
|---|---|
| `guest_id` | Id do convidado, `acct:<id>` para contas ou `bot:…` para bots |
| `account_id` | A conta, em mesas de carteira |
| `nickname`, `nickname_key` | Apelido, e a forma usada para comparar |
| `seat`, `stack`, `status` | Lugar (nulo sem lugar), fichas e situação |
| `timeouts_in_a_row` | Mãos seguidas em que o tempo acabou |
| `bot_level`, `exit_after_hand` | Nível do bot e se ele sai no fim da mão |
| `sat_seq`, `played` | Ordem de quem sentou e se recebeu cartas alguma vez |
| `hands_won` | Mãos em que levou parte de um pote. Só vale se a mesa tem `first_hand_at` |
| `left_at`, `left_stack` | Para a regra de voltar com a mesma pilha |
| `anonymized` | A conta foi apagada |

Índices únicos impedem dois jogadores no mesmo lugar, apelidos iguais entre os sentados e uma conta em dois lugares.

### `table_ledger_entries`

Entradas e saídas de fichas da mesa: `(table_id, seq)`, `kind` (`buy_in` ou `cash_out`) e `amount`.

### `accounts`

| Coluna | O que é |
|---|---|
| `google_subject`, `password_hash` | As formas de entrada; uma conta aberta tem ao menos uma |
| `email`, `email_key` | O e-mail e a forma única para comparar |
| `email_verified` | Falso quando ninguém provou que o e-mail é seu |
| `nickname`, `nickname_key` | Apelido, único |
| `created_at`, `deleted_at` | Datas |

Uma restrição garante que conta apagada não guarda nenhum dado pessoal.

### `sessions`

`token_hash` (SHA-256 do token), `account_id`, `created_at`, `last_used_at` e `expires_at`.

### `email_flows`

Um pedido de código: `token_hash`, `purpose`, e-mail, `password_hash` (só no cadastro), `code_hash`, validade, tentativas erradas e `confirmed_at`. Os vencidos são apagados ao iniciar e a cada hora.

### `wallet_entries`

O extrato. A chave é `(account_id, seq)`.

| Coluna | O que é |
|---|---|
| `kind`, `amount` | Tipo e valor, com o sinal conferido pelo banco |
| `balance_after` | Saldo depois do lançamento, nunca negativo |
| `table_id`, `tournament_id` | De onde veio |
| `idempotency_key` | Única: repetir a gravação não duplica |

Só aceita `INSERT`: um trigger recusa `UPDATE` e `DELETE`. Para corrigir algo, faça outro lançamento.

### `tournaments` e `tournament_players`

Sit & Go e partidas de liga, que têm `buy_in` zero.

- `structure` (JSON) guarda as fichas, os níveis, os tempos e os prêmios que valiam para aquela partida. Mudar a configuração não altera uma partida em andamento.
- `level_elapsed_ms` permite retomar o relógio dos blinds.
- `winning_hand` (JSON) só existe se a última mão foi mostrada.
- Há uma fila aberta por opção do menu, e uma conta só pode estar em um Sit & Go por vez. As duas regras são índices únicos parciais.

### Ligas

| Tabela | O que guarda |
|---|---|
| `leagues` | Nome, convite e quem organiza (nulo quando não sobra ninguém) |
| `league_members` | Participações. `left_at` marca quem saiu; quem volta usa a mesma linha |
| `league_seasons` | Número, quantidade de partidas e bônus por vitória |
| `league_matches` | Horário e situação: `scheduled`, `started`, `missed` ou `cancelled` |
| `league_confirmations` | Quem confirmou presença em cada partida |

## O que é apagado

- Ao **apagar a conta**: dados pessoais, sessões e pedidos por e-mail. O extrato e os resultados ficam sem nome.
- Ao **fechar uma mesa pública**: o endereço de quem a criou.
- **Sessões vencidas** de uma conta: quando ela entra de novo.
- **Pedidos por e-mail vencidos**: ao iniciar o servidor e a cada hora.

As mesas fechadas ficam, para o placar final.

## Migrations

Ficam em `db/migrations`, no formato do `goose`, vão embutidas no binário e são aplicadas a cada início.

| Arquivo | O que faz |
|---|---|
| `00001_create_private_tables` | Mesas, jogadores e lançamentos |
| `00002_add_table_bots` | Bots e espera |
| `00003_add_public_tables` | Visibilidade e criador |
| `00004_add_accounts_wallet` | Contas, sessões e carteira |
| `00005_add_password_login` | Senha e pedidos por e-mail |
| `00006_add_tournaments` | Sit & Go |
| `00007_add_leagues` | Ligas |
| `00008_add_email_verified` | E-mail comprovado ou não |
| `00009_add_reveal_hands` | Revelar as mãos |
| `00010_add_night_recap` | Resenha da noite |
| `00011_add_no_rebuy` | Mesa sem reentrada |
| `00012_add_play_time` | Tempo de jogo e mãos ganhas |

Para criar outra:

1. Use o próximo número. Nunca edite uma que já foi para a `main`.
2. Escreva `Up` e `Down`. O `Down` serve ao desenvolvimento e aos testes; em produção só se anda para a frente.
3. O binário anterior precisa continuar funcionando com o esquema novo, porque no deploy os dois ficam no ar por cerca de um minuto. Para remover uma coluna, primeiro publique uma versão que não a usa.
4. Rode o `sqlc`, atualize esta página, a versão e o changelog.

## Consultas

Escreva o SQL em `db/queries` e rode `sqlc generate`. O Go sai em `internal/db`, com um tipo por tabela e um método por consulta.

| Arquivo | Assunto |
|---|---|
| `tables.sql` | Mesas, jogadores e lançamentos |
| `accounts.sql` | Contas e sessões |
| `email_flows.sql` | Pedidos por e-mail |
| `wallet.sql` | Extrato |
| `tournaments.sql` | Sit & Go e partidas |
| `leagues.sql` | Ligas |

**Ordem dos bloqueios**, para não haver deadlock: contas primeiro, em ordem crescente de id, e depois a liga.
