# Modelo de dados: Cadastro e login com e-mail e senha

Migration `00005_add_password_login.sql`.

## `accounts` (alterada)

| Coluna | Tipo | Regra |
|---|---|---|
| `email_key` | `text` único | E-mail em minúsculas, sem espaços nas pontas. Preenchida a partir de `email` nas contas que já existem. |
| `password_hash` | `text` | Argon2id (E1). `PasswordCredential` da spec é esta coluna: há no máximo uma por conta. |

- **Conta aberta**: `email`, `email_key`, `nickname` e `nickname_key` preenchidos, e pelo menos um entre `google_subject` e `password_hash`.
- **Conta apagada**: os seis nulos.
- **Subir**: se duas contas abertas tiverem o mesmo e-mail, a migration falha sem mudar nada. As contas nunca foram ligadas em produção.
- **Descer**: conta sem Google recebe um `google_subject` postiço (`password:<id>`), para a carteira não se perder. Só para desenvolvimento.

## `email_flows` (nova)

Um pedido de código, num navegador.

| Coluna | Tipo | Regra |
|---|---|---|
| `token_hash` | `bytea` PK | SHA-256 do cookie `pb_email` |
| `purpose` | `text` | `signup`, `reset_password`, `create_password` |
| `email`, `email_key` | `text` | Como digitado, e normalizado |
| `password_hash` | `text` | Só em `signup` |
| `account_id` | `bigint` FK | Só em `create_password` |
| `code_hash` | `bytea` | HMAC do código com o segredo do servidor |
| `code_sent_at`, `code_expires_at` | `timestamptz` | 15 min |
| `failed_attempts` | `int` | Com 5, o código deixa de valer |
| `confirmed_at` | `timestamptz` | Só em `signup` sem conta: falta o apelido |
| `expires_at` | `timestamptz` | 1 h depois do último envio, ou 30 min depois de confirmado |

Estados: `aguardando código` → `confirmado` (só `signup` de e-mail novo) → linha apagada ao concluir, cancelar ou vencer. Um fluxo novo apaga os não confirmados de mesmo e-mail e finalidade.

## Em memória

| O quê | Chave | Guarda por |
|---|---|---|
| Códigos enviados | e-mail; endereço de rede | 1 h |
| Contas criadas | endereço de rede | 24 h |
| Senhas erradas (`LoginThrottle`) | e-mail | 15 min bloqueado; contagem esquecida após 24 h sem erro |
