# Contrato HTTP: e-mail e senha

Complementa `specs/006-accounts-wallet/contracts/http-api.md`. JSON em tudo; erros em `{"error": código}`. Com `ACCOUNTS` desligada, `403 accounts_disabled`; com só `PASSWORD_LOGIN` desligada, `403 password_login_disabled` nas rotas novas.

## Rotas novas

| Rota | Corpo | Resposta |
|---|---|---|
| `POST /api/auth/password` | `{email, password}` | `200 Me`, com `pb_session` |
| `POST /api/auth/email/signup` | `{email, password}` | `200 EmailStep`, com `pb_email` |
| `POST /api/auth/email/reset` | `{email}` | `200 EmailStep`, igual com e sem conta |
| `POST /api/auth/email/create-password` | — (exige sessão) | `200 EmailStep` |
| `GET /api/auth/email` | — | `200 EmailStep`; `purpose: ""` sem fluxo |
| `POST /api/auth/email/resend` | — | `200 EmailStep` |
| `POST /api/auth/email/confirm` | `{code, password?}` | `200 {me}` ou `200 {me: null}`: falta o apelido |
| `DELETE /api/auth/email` | — | `204` |
| `PUT /api/account/password` | `{current, password}` (exige sessão) | `200 Me` |

- `EmailStep`: `{purpose, email, confirmed, resendInMs}`.
- `confirm`: `password` é a senha nova em `reset_password` e `create_password`. Ela é conferida antes do código e não gasta tentativa.
- `create_password` só é confirmado pela mesma conta que o pediu.

## Rotas alteradas

- `POST /api/account`: serve também ao cadastro com e-mail confirmado. O último modo iniciado é o que vale.
- `GET /api/me`: `account` ganha `hasGoogle` e `hasPassword`.
- `GET /api/config`: ganha `passwordLogin` e `googleLogin`. Com as contas ligadas, pelo menos um é verdadeiro.
- `GET /api/config` ganha também `emailConfirmation`. Desligada, `POST /api/auth/email/signup` responde com `confirmed: true` ou `409 email_in_use`, e o que depende de código responde `403 email_confirmation_disabled`.
- `GET /api/auth/google` e o callback: `403 google_login_disabled` sem a credencial do Google.
- `GET /api/auth/google/callback`: volta também com `login=unverified` (e-mail não verificado no Google) e `login=email_in_use` (o e-mail é de uma conta com outro Google).

## Erros novos

| Código | Status | Quando |
|---|---|---|
| `invalid_email` | 400 | Endereço inválido |
| `invalid_password` | 400 | Fora de 8 a 128 caracteres |
| `common_password` | 400 | Muito usada, ou igual ao e-mail |
| `wrong_credentials` | 401 | Entrada recusada: sem conta, sem senha ou senha errada |
| `wrong_password` | 400 | Senha atual errada, ao trocá-la |
| `login_locked` | 429 | 5 erros seguidos; `forMs` |
| `invalid_code` | 400 | Código errado |
| `code_expired` | 400 | Vencido, ou com 5 erros |
| `code_too_soon` | 429 | Menos de 60 s desde o último; `forMs` |
| `code_limit` | 429 | Mais de 5 por hora para o e-mail, ou 20 por endereço |
| `signup_limit` | 429 | 5 contas em 24 h pelo endereço |
| `email_flow_expired` | 401 | Sem fluxo, ou fluxo vencido |
| `email_unavailable` | 503 | O serviço de e-mail falhou |
| `password_exists` | 409 | Criar senha numa conta que já tem |
| `no_password` | 409 | Trocar senha numa conta sem senha |
| `password_login_disabled` | 403 | Desligado |
