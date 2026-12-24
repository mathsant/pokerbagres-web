# Contrato HTTP: Ligas

Com `LEAGUES` desligada, todas respondem 403 `leagues_disabled`. Sem conta, 401 `signed_out`, menos `GET invite`. Quem não é membro recebe 404 `league_not_found`; membro em ação do organizador, 403 `not_organizer`.

| Rota | Corpo | Resposta |
|---|---|---|
| `GET /api/leagues` | | `LeagueList` |
| `POST /api/leagues` | `{name, matches}` | 201 `LeagueRef` |
| `GET /api/leagues/{id}` | | `League` |
| `GET /api/leagues/invites/{code}` | | `LeagueInvite` (sem conta também) |
| `POST /api/leagues/invites/{code}` | | `LeagueRef` |
| `POST /api/leagues/{id}/invite` * | | 204, código trocado |
| `DELETE /api/leagues/{id}/members/{memberId}` | | 204; o próprio sai, o organizador remove |
| `POST /api/leagues/{id}/seasons` * | `{matches}` | 204 |
| `DELETE /api/leagues/{id}/seasons/current` * | | 204 |
| `POST /api/leagues/{id}/matches` * | `{startsAt}` | 204 |
| `DELETE /api/leagues/{id}/matches/{matchId}` * | | 204 |
| `PUT /api/leagues/{id}/matches/{matchId}/presence` | | 204 |
| `DELETE /api/leagues/{id}/matches/{matchId}/presence` | | 204 |
| `GET /api/leagues/results/{code}` | | `LeagueResult` |

\* só o organizador.

| Erro | Status | Quando |
|---|---|---|
| `invalid_league_name` | 400 | vazio ou acima de 24 caracteres |
| `invalid_match_count` | 400 | fora de 1 a 30 |
| `invalid_match_time` | 400 | passado, ou mais de 1 ano à frente |
| `league_invite_not_found` | 404 | convite trocado ou inexistente |
| `league_full` | 409 | 30 membros |
| `league_limit` | 409 | a conta já está em 10 ligas |
| `season_full` | 409 | não há vaga para outra partida |
| `season_over` | 409 | temporada encerrada |
| `season_running` | 409 | abrir outra com esta em curso |
| `match_running` | 409 | encerrar com partida em jogo |
| `match_full` | 409 | 6 confirmados |
| `match_not_open` | 409 | já começou, foi cancelada ou não aconteceu |

## Rotas que mudam

- `GET /api/config`: campo `leagues`.
- `GET /api/me`: campo `leagueMatch`, `{code, league}` ou nulo.
- `GET /api/tables/{code}` de partida terminada: 410 `league_match_over`, no lugar de `tournament_over`.
