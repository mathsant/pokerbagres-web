# Contrato WebSocket: Ligas

- `/ws/me` abre com o Sit & Go ou as ligas ligados. A mensagem `my_sit_and_go` ganha `leagueMatch`, `{code, league}` ou nulo: a partida em que a pessoa ainda joga.
- `/ws/tables/{code}`: `tournament` ganha `isLeague`. Numa partida de liga, `prizes` vem `[0]` e a tela não mostra prêmios.

Não há mensagem nova.
