# API HTTP

Contrato entre o front e o servidor. Os formatos estão em `internal/transport/message.go`, de onde saem os tipos TypeScript de `web/src/generated/messages.ts`. Os nomes em `Maiúsculas` abaixo são esses tipos.

## Convenções

- **Corpos** em JSON, com até 4 KiB. Um corpo inválido responde `400 invalid_request`.
- **Fichas** são inteiros. **Durações** são milissegundos e terminam em `Ms`. **Instantes** são ISO 8601 em UTC.
- **Erros** seguem `ErrorResponse`, com um código estável em `error`. O texto em português é do front.
- **Quem é a pessoa** vem dos cookies, nunca do corpo.
- **Outro site** não escreve em `/api`: a resposta é `403 cross_origin`.
- **Recurso desligado** responde 403 com o código dele, como `leagues_disabled`.
- **`Cache-Control: no-store`** acompanha a lista de mesas e as rotas de conta, Sit & Go e ligas.

## Geral

| Rota | Resposta | Para quê |
|---|---|---|
| `GET /healthz` | `200 ok` ou `503 database unavailable`, em texto | Saúde do serviço, com teste do banco |
| `GET /api/config` | `ConfigResponse` | O que está ligado, blinds, lugares, níveis de bot e intervalos |

Qualquer outro caminho sob `/api` responde `404 not_found`. Fora dele, o servidor entrega o front: os arquivos de `assets/` ficam em cache por um ano, e as demais páginas são o `index.html`, sem cache. Com `PUBLIC_URL`, o `index.html` leva a imagem da prévia do link.

## Mesas

| Rota | Corpo | Resposta |
|---|---|---|
| `GET /api/tables` | | `OpenTablesResponse`: as mesas públicas com alguém conectado |
| `POST /api/tables` | `CreateTableRequest` | `201 CreateTableResponse` |
| `GET /api/tables/{code}` | | `TableSummary`: o que o convite mostra |
| `POST /api/tables/{code}/seat` | `SeatRequest` | `SeatResponse` |
| `POST /api/tables/{code}/start` | | `204`: quem cuida da mesa sem reentrada começa a partida, mesmo sem lugar |

**Criar uma mesa:**

```json
{ "name": "Sexta", "smallBlind": 25, "bigBlind": 50, "seats": 6, "bots": 2, "botLevel": "medium" }
```

```json
{ "code": "7K2QM9XA", "inviteUrl": "https://exemplo.com/m/7K2QM9XA" }
```

| Campo | Regra |
|---|---|
| `name` | De 1 a 24 caracteres |
| `smallBlind`, `bigBlind` | Um dos pares de `blindOptions` |
| `seats` | De `minSeats` a `maxSeats` |
| `bots`, `botLevel` | De 0 a `seats - 1`; o nível é obrigatório quando há bots |
| `visibility` | `private` (padrão) ou `public` |
| `chipKind` | `table` (padrão) ou `wallet`, que exige conta e não aceita bots |
| `revealHands` | Só em mesa privada com fichas da mesa |
| `noRebuy` | Mesa [sem reentrada](domain.md#sem-reentrada); vale em qualquer mesa |

Quem cria não senta: a pessoa entra pelo convite, como as outras.

**Sentar:**

- Com fichas da mesa, mande `nickname`, de 1 a 12 caracteres.
- Com fichas da carteira, mande `amount`. O apelido é o da conta.
- `seat` igual a -1, com `waiting` verdadeiro, significa que a pessoa espera pelo lugar de um bot.
- Quem já está sentado recebe o próprio lugar, sem fichas novas.

**Mesa sem reentrada:** `TableSummary` traz `noRebuy`, `matchStarted`, `canStart` e, em `you.position`, a posição de quem já foi eliminado, que continua podendo assistir. `OpenTable` traz `noRebuy` e `matchStarted`. A partir do início, `canSit` é falso. `ConfigResponse.noRebuyLevelMs` é a duração do nível de blinds. No placar, `position` é zero para quem ainda joga e fora dessas mesas.

**Mesa fechada:** `GET /api/tables/{code}` responde 410 com `table_closed`, o placar final e, na mesa privada que teve mãos suficientes, a [resenha](domain.md#resenha-da-noite) em `recap`; `tournament_over` ou `league_match_over`. Os dois últimos têm página de resultado.

`handsWon`, no placar final e nos dois resultados, não vem quando a mesa [não contou desde o começo](domain.md#tempo-de-jogo-e-mãos-ganhas).

## Conta

Exigem `ACCOUNTS`. As de Google e as de senha exigem também a sua forma de entrada.

| Rota | Corpo | Resposta |
|---|---|---|
| `GET /api/me` | | `Me`, ou `{"account": null}` sem conta |
| `POST /api/account` | `NicknameRequest` | `201 Me`; `200` se a pessoa já tinha conta |
| `PATCH /api/account` | `NicknameRequest` | `Me`, com o apelido novo |
| `DELETE /api/account` | `{"confirm": true}` | `204` |
| `POST /api/auth/logout` | | `204` |
| `GET /api/auth/google?returnTo=` | | `302` para o Google |
| `GET /api/auth/google/callback` | | `302` para uma página do site |
| `POST /api/auth/password` | `EmailPasswordRequest` | `Me` |
| `PUT /api/account/password` | `ChangePasswordRequest` | `Me`; encerra as outras sessões |

`POST /api/account` termina um cadastro que começou pelo Google ou pelo e-mail. Mudar o apelido e apagar a conta são recusados para quem está em uma mesa de carteira (`seated`) ou em um Sit & Go (`in_tournament`).

`returnTo` só aceita páginas do site: `/`, `/tables`, `/new`, `/wallet` e as da mesa, do Sit & Go e das ligas. Qualquer outro valor vira `/`.

A volta do Google leva a `returnTo`, a `/signup?returnTo=` se falta o apelido, ou a `?login=` com o motivo:

| `login` | Motivo |
|---|---|
| `failed` | Algo deu errado, ou a tentativa venceu |
| `cancelled` | A pessoa desistiu no Google |
| `unverified` | O Google não verificou o e-mail |
| `email_in_use` | O e-mail é de uma conta que não está ligada a esse Google |

### Pedidos por e-mail

Cada navegador tem um pedido por vez, guardado no cookie `pb_email`.

| Rota | Corpo | Resposta |
|---|---|---|
| `GET /api/auth/email` | | `EmailStep`; `purpose` vazio quando não há pedido |
| `DELETE /api/auth/email` | | `204` |
| `POST /api/auth/email/signup` | `EmailPasswordRequest` | `EmailStep` |
| `POST /api/auth/email/reset` | `ResetPasswordRequest` | `EmailStep` |
| `POST /api/auth/email/create-password` | | `EmailStep`; exige conta aberta |
| `POST /api/auth/email/resend` | | `EmailStep` |
| `POST /api/auth/email/confirm` | `ConfirmCodeRequest` | `ConfirmCodeResponse` |

```mermaid
sequenceDiagram
  participant P as Página
  participant S as Servidor
  P->>S: POST /api/auth/email/signup
  S-->>P: EmailStep, com o código a caminho
  P->>S: POST /api/auth/email/confirm
  S-->>P: me nulo: falta o apelido
  P->>S: POST /api/account
  S-->>P: 201 Me
```

Com `EMAIL_CONFIRMATION=false`, o primeiro passo já volta com `confirmed` verdadeiro, e as rotas que dependem de código respondem `email_confirmation_disabled`. Na troca de senha, `confirm` leva também a senha nova e devolve `me`.

## Carteira

| Rota | Resposta |
|---|---|
| `POST /api/wallet/refill` | `Me`, com o saldo novo |
| `GET /api/wallet/entries?before=` | `WalletEntriesResponse`: 30 lançamentos, do mais novo para o mais antigo |

Para a próxima página, mande em `before` o `nextBefore` recebido. Ele é nulo na última.

## Sit & Go

Exige `SIT_AND_GO`.

| Rota | Resposta |
|---|---|
| `GET /api/sit-and-go` | `SitAndGoList`: filas abertas, fichas iniciais e níveis |
| `POST /api/sit-and-go/{id}/entry` | `Me`; entra na fila e desconta a entrada |
| `DELETE /api/sit-and-go/{id}/entry` | `Me`; sai da fila e devolve a entrada |
| `GET /api/sit-and-go/results/{code}` | `SitAndGoResult`, só para quem jogou |

`status` do resultado é `playing`, `finished` ou `cancelled`.

## Ligas

Exigem `LEAGUES` e, menos para ver o convite, uma conta.

| Rota | Quem | Corpo | Resposta |
|---|---|---|---|
| `GET /api/leagues` | Conta | | `LeagueList` |
| `POST /api/leagues` | Conta | `CreateLeagueRequest` | `201 LeagueRef` |
| `GET /api/leagues/{id}` | Membro | | `League` |
| `GET /api/leagues/invites/{code}` | Qualquer pessoa | | `LeagueInvite` |
| `POST /api/leagues/invites/{code}` | Conta | | `LeagueRef`; entra na liga |
| `POST /api/leagues/{id}/invite` | Organização | | `204`; troca o convite |
| `DELETE /api/leagues/{id}/members/{item}` | Organização, ou o próprio membro | | `204` |
| `POST /api/leagues/{id}/seasons` | Organização | `SeasonRequest` | `204` |
| `DELETE /api/leagues/{id}/seasons/current` | Organização | | `204` |
| `POST /api/leagues/{id}/matches` | Organização | `MatchRequest` | `204` |
| `DELETE /api/leagues/{id}/matches/{item}` | Organização | | `204` |
| `PUT /api/leagues/{id}/matches/{item}/presence` | Membro | | `204`; vou |
| `DELETE /api/leagues/{id}/matches/{item}/presence` | Membro | | `204`; não vou |
| `GET /api/leagues/results/{code}` | Membro ou quem jogou | | `LeagueResult` |

O id de membro é o da participação na liga, não o da conta. Quem não é membro recebe `league_not_found`, como se a liga não existisse.

## Cookies

Todos são `HttpOnly` e `SameSite=Lax`, e `Secure` com `COOKIE_SECURE=true`.

| Cookie | O que guarda | Duração |
|---|---|---|
| `pb_guest` | Id do convidado, assinado com HMAC-SHA256 | 400 dias |
| `pb_session` | Token da sessão; o banco guarda só o SHA-256 | `SESSION_DURATION`, renovada com o uso |
| `pb_login` | Tentativa de entrada com o Google, selada | 10 min |
| `pb_signup` | Identidade do Google à espera do apelido, selada | 30 min |
| `pb_email` | Token do pedido por e-mail | 1 h mais `SIGNUP_TTL` |

## Erros

| Código | Status | Quando |
|---|---|---|
| `invalid_request` | 400 | Corpo inválido ou grande demais |
| `not_found` | 404 | Rota que não existe |
| `cross_origin` | 403 | Requisição de outro site |
| `internal_error` | 500 | Falha inesperada; o detalhe fica no log |
| `try_again` | 503 | O banco não respondeu; repita |

### Mesas

| Código | Status | Quando |
|---|---|---|
| `invalid_name` | 400 | Nome vazio ou longo |
| `invalid_blinds` | 400 | Par fora das opções |
| `invalid_seats` | 400 | Número de lugares fora do limite |
| `invalid_bots` | 400 | Bots demais |
| `invalid_level` | 400 | Nível de bot desconhecido |
| `invalid_visibility` | 400 | Nem `private` nem `public` |
| `invalid_chip_kind` | 400 | Nem `table` nem `wallet` |
| `invalid_nickname` | 400 | Apelido vazio ou longo |
| `invalid_buy_in` | 400 | Entrada fora dos limites |
| `bots_not_allowed` | 400 | Bots em mesa de carteira |
| `reveal_not_allowed` | 400 | Revelar as mãos fora da mesa privada comum |
| `blocked_name`, `blocked_nickname` | 400 | Termo bloqueado |
| `account_required` | 401 | A mesa é só para contas |
| `not_host` | 403 | Só quem cuida da mesa começa a partida |
| `removed` | 403 | A pessoa foi removida desta mesa |
| `public_tables_disabled` | 403 | Mesas públicas desligadas |
| `table_not_found` | 404 | Código desconhecido ou inválido |
| `match_started` | 409 | A partida da mesa sem reentrada já começou |
| `not_enough_players` | 409 | Começar exige 2 jogadores com lugar, um deles pessoa |
| `not_allowed_now` | 409 | Começar uma mesa que não é sem reentrada, ou que está fechando |
| `table_full` | 409 | Sem lugar, nem de bot |
| `nickname_taken` | 409 | Apelido em uso na mesa |
| `guest_table_limit` | 409 | A pessoa já tem uma mesa pública aberta |
| `tournament_table` | 409 | Na mesa de torneio só se entra pela fila |
| `seated_elsewhere` | 409 | Já está em outra mesa, que vem em `table` |
| `return_stack` | 409 | Precisa trazer ao menos `min`, por mais `forMs` |
| `table_closed` | 410 | Fechada; traz `scoreboard`, e `recap` se houver, ao consultar o convite |
| `tournament_over`, `league_match_over` | 410 | A partida acabou |
| `address_table_limit` | 429 | Mesas públicas demais no endereço |
| `private_table_limit` | 429 | Mesas privadas demais no endereço, em uma hora |

### Conta e carteira

| Código | Status | Quando |
|---|---|---|
| `accounts_disabled` | 403 | Contas desligadas |
| `google_login_disabled`, `password_login_disabled` | 403 | Forma de entrada desligada |
| `email_confirmation_disabled` | 403 | Não há código por e-mail |
| `signed_out` | 401 | Sem sessão |
| `signup_expired` | 401 | O cadastro venceu; comece de novo |
| `email_flow_expired` | 401 | Não há pedido aberto neste navegador |
| `wrong_credentials` | 401 | E-mail ou senha errados |
| `wrong_password` | 400 | Senha atual errada, na troca |
| `invalid_email` | 400 | E-mail inválido |
| `invalid_password` | 400 | Fora de 8 a 128 caracteres |
| `common_password` | 400 | Senha fácil de adivinhar |
| `invalid_code` | 400 | Código errado |
| `code_expired` | 400 | Código vencido ou com tentativas demais |
| `email_unverified` | 403 | E-mail sem verificação no Google |
| `nickname_in_use` | 409 | Outra conta tem o apelido |
| `email_in_use` | 409 | Outra conta tem o e-mail |
| `password_exists`, `no_password` | 409 | A conta já tem senha, ou não tem nenhuma |
| `seated` | 409 | Está em uma mesa de carteira, que vem em `table` |
| `in_tournament` | 409 | Está em um Sit & Go |
| `insufficient_funds` | 409 | Saldo menor que o valor |
| `refill_not_ready` | 409 | Ainda não deu a hora da recarga |
| `login_locked` | 429 | Senhas erradas demais; espere `forMs` |
| `code_too_soon` | 429 | Código pedido há pouco; espere `forMs` |
| `code_limit` | 429 | Códigos demais em uma hora |
| `signup_limit` | 429 | Contas novas demais no endereço |
| `email_unavailable` | 503 | O e-mail não saiu |

### Sit & Go e ligas

| Código | Status | Quando |
|---|---|---|
| `sit_and_go_disabled`, `leagues_disabled` | 403 | Recurso desligado |
| `tournament_full` | 409 | A fila encheu |
| `tournament_started` | 409 | A partida já começou |
| `result_not_found` | 404 | Resultado inexistente, ou de quem não jogou |
| `league_not_found` | 404 | Liga ou item inexistente, ou de quem não é membro |
| `league_invite_not_found` | 404 | Convite inválido ou trocado |
| `not_organizer` | 403 | Só quem organiza pode |
| `invalid_league_name` | 400 | Nome vazio ou longo |
| `invalid_match_count` | 400 | Fora de 1 a 30 partidas |
| `invalid_match_time` | 400 | Horário inválido, passado ou a mais de um ano |
| `league_full` | 409 | Liga com o máximo de membros |
| `league_limit` | 409 | Conta em ligas demais |
| `season_full` | 409 | Todas as partidas da temporada já estão marcadas |
| `season_over`, `season_running` | 409 | A temporada acabou, ou ainda não |
| `match_running` | 409 | Há uma partida em andamento |
| `match_full` | 409 | Partida com todos os lugares confirmados |
| `match_not_open` | 409 | A partida já começou ou foi cancelada |

A correspondência entre erro do Go, status e código está em `internal/transport/errors.go`.

## Criar ou mudar uma rota

1. Escreva os tipos em `message.go` e rode o `tygo`.
2. Registre a rota em `router.go` e na lista de `TestRoutes`.
3. Ligue o erro novo ao código em `errors.go` e ao texto em `web/src/features/lobby/errors.ts`.
4. Atualize esta página, as versões e os changelogs, como em [Versões e documentação](../versioning.md).
