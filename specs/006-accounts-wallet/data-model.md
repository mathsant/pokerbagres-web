# Modelo de dados: Conta, carteira e recarga

## Banco: `db/migrations/00004_add_accounts_wallet.sql`

### `accounts`

| Coluna | Tipo | Regra |
|---|---|---|
| `id` | `bigint identity` | chave |
| `google_subject` | `text` | único |
| `email` | `text` | |
| `nickname` | `text` | 1 a 12 caracteres |
| `nickname_key` | `text` | único; mesma normalização da mesa |
| `created_at` | `timestamptz not null` | |
| `deleted_at` | `timestamptz` | |

`CHECK`: ou `deleted_at` é nulo e os quatro textos estão preenchidos, ou ele tem valor e os quatro são nulos.

### `sessions`

`token_hash bytea` (chave), `account_id` (referência, `ON DELETE CASCADE`), `created_at`, `last_used_at`, `expires_at`. Índice em `account_id`.

### `wallet_entries`

| Coluna | Tipo | Regra |
|---|---|---|
| `account_id` | `bigint` | referência; chave com `seq` |
| `seq` | `bigint` | 1, 2, 3… por conta |
| `kind` | `text` | `welcome`, `refill`, `table_buy_in`, `table_cash_out`, `account_closed` |
| `amount` | `bigint` | diferente de zero, salvo em `account_closed`; negativo em `table_buy_in` e `account_closed` |
| `balance_after` | `bigint` | `>= 0` |
| `table_id` | `bigint` | referência; preenchida só nos dois tipos de mesa |
| `idempotency_key` | `text` | única |
| `created_at` | `timestamptz not null` | relógio do servidor |

Um gatilho recusa `UPDATE` e `DELETE`.

### Colunas novas

| Tabela | Coluna | Regra |
|---|---|---|
| `tables` | `chip_kind text not null default 'table'` | `table` ou `wallet`; não muda |
| `tables` | `closing boolean not null default false` | fechamento pedido, esperando a mão |
| `table_players` | `account_id bigint` | referência; só em mesa `wallet` |
| `table_players` | `left_at timestamptz`, `left_stack bigint` | última saída |
| `table_players` | `anonymized boolean not null default false` | conta apagada |

Índice único em `table_players (account_id) WHERE account_id IS NOT NULL AND seat IS NOT NULL`.

**Down**: fecha as mesas `wallet` abertas, esvazia os lugares delas e remove colunas e tabelas. Apaga as carteiras: é só para desenvolvimento, e a migration diz isso num comentário.

**Consultas**: `db/queries/accounts.sql`, `db/queries/wallet.sql` e mudanças em `db/queries/tables.sql`. O `UPSERT` de jogador mantém o apelido de linha `anonymized`.

## Servidor

### `internal/wallet`

- `AccountID int64`, `Kind`, `Entry`, `Config{Welcome, Refill int64; RefillInterval time.Duration}`.
- `Post(ctx, q, posts)`: trava as contas em ordem, ignora chaves que existem e lança. Roda na transação de quem chama. É a única função que insere em `wallet_entries`.
- `Service`: `Get` (saldo, recarga, em jogo), `Entries` (página), `CollectRefill`.
- Erros: `ErrInsufficientFunds`, `ErrRefillNotReady`, `ErrAccountGone`.

### `internal/account`

- `Account{ID, Email, Nickname}`. `LogValue` mostra só o `ID`, para e-mail nunca cair em log.
- `Google` (início e volta), `Sessions` (criar, achar, encerrar), `Service` (`Create`, `Rename`, `Delete`).
- Erros: `ErrLoginInvalid`, `ErrNoSignup`, `ErrNicknameInUse`, `ErrSeated`.

### `internal/table`

`Rules` (novos), com a origem na configuração:

| Campo | Env | Padrão | Validação |
|---|---|---|---|
| `Accounts` | `ACCOUNTS` | `false` | `true` ou `false` |
| `WalletBuyInMinBB` | `WALLET_BUY_IN_MIN_BB` | 40 | > 0 |
| `WalletBuyInMaxBB` | `WALLET_BUY_IN_MAX_BB` | 100 | >= mínimo |
| `WalletReturnWindow` | `WALLET_RETURN_WINDOW` | 30 min | > 0 |
| `WalletAbsenceLimit` | `WALLET_ABSENCE_LIMIT` | 30 min | > 0 |

Fora de `Rules`: `WELCOME_CHIPS` (15000), `REFILL_CHIPS` (15000), `REFILL_INTERVAL` (4h), `SESSION_DURATION` (720h), `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL`, `OIDC_ISSUER` (`https://accounts.google.com`).

- `Table`: `wallet bool` (não muda), `closing`, `unsaved bool` e o timer de repetição.
- `Player`: `account wallet.AccountID`, `leftAt`, `leftStack`, `anonymized`, `unconfirmed` (só em memória).
- `Visitor{Guest account.GuestID; Account wallet.AccountID}`: as identidades de um pedido.
- `ScoreRow.Deleted`, `Summary.Wallet`, `Summary.BuyIn{Min, Max, ReturnFor}`, `Listing.Wallet`, `TableView`: `Wallet`, `Closing`, `Saving`.
- Erros: `ErrAccountsDisabled`, `ErrAccountRequired`, `ErrBotsNotAllowed`, `ErrInvalidBuyIn`, `ErrTryAgain`, `ReturnStackError{Min, For}`.

## Transições

- **Conta**: nenhuma → (Google) cadastro no cookie → (apelido) aberta → apagada. Nova entrada do mesmo Google cria outra conta.
- **Entrada na mesa**: pedida → gravada (`active`), recusada (desfeita) ou sem resposta (`unconfirmed`, repete).
- **Fechamento da "Só contas"**: aberta → `closing`, se há mão → fechada em memória → gravada → goroutine termina.
- **Ausência**: a da entrega 5, também na "Só contas" privada, com `WalletAbsenceLimit`.

## Invariantes

1. Saldo = soma dos `amount` da conta = último `balance_after`, nunca negativo.
2. Soma dos saldos + pilhas gravadas nas mesas `wallet` abertas = boas-vindas + recargas − encerramentos. Vale em qualquer transação gravada.
3. Mesa `table` nunca tem lançamento em `wallet_entries`.
4. Cada `buy_in`, e cada `cash_out` maior que zero, do livro de uma mesa `wallet` tem exatamente um lançamento, com o sinal contrário.
5. Conta apagada não tem lugar, sessão, saldo nem dado pessoal.
