# Changelog do back-end

O formato é o do [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e as versões seguem o [SemVer](https://semver.org/lang/pt-BR/). Como e quando escrever aqui está em [Versões e documentação](../versioning.md).

## [1.4.0] - 2026-12-25

### Adicionado

- Tempo de jogo da mesa, desde a primeira mão, em `playTimeMs` e `playTimeRunning`.
- Mãos ganhas por jogador, em `handsWon`, no placar, na classificação e nos resultados do Sit & Go e da liga.
- Migration `00012_add_play_time`. Mesas que já tinham mãos jogadas não mostram nenhum dos dois.

## [1.3.0] - 2026-12-25

### Adicionado

- Mesa sem reentrada (`noRebuy`), privada, pública ou só para contas: quem fica sem fichas sai com uma posição, os blinds sobem e o último vence.
- `POST /api/tables/{code}/start` e o comando `start_match`, para começar a partida.
- `match` no estado da mesa, e posições no placar.
- Variáveis `NO_REBUY_LEVEL_TIME`, `NO_REBUY_START_DELAY`, `NO_REBUY_AWAY_TIME` e `NO_REBUY_BLINDS`.
- Migration `00011_add_no_rebuy`.

## [1.2.0] - 2026-12-25

### Adicionado

- Resenha da noite: a mesa privada guarda, mão a mão, o que rende seis prêmios, e os envia em `recap` quando fecha e a quem abre o link depois.
- Variável `RECAP_MIN_HANDS`, com o mínimo de mãos para haver resenha.

## [1.1.0] - 2026-12-24

### Adicionado

- A entrada com o Google pode voltar para `/tables`.

## [1.0.0] - 2026-12-24

Primeira versão numerada: o que já estava na `main`.

### Adicionado

- Motor de Texas Hold'em No-Limit para 2 a 9 jogadores, com potes paralelos.
- Mesas privadas por link, com relógio, reserva de tempo, placar e reações.
- Opção de revelar as mãos de todos no fim, na mesa privada.
- Bots em três níveis.
- Mesas públicas, com lista, limites e filtro de termos.
- Contas com Google ou com e-mail e senha.
- Carteira com extrato, recarga a cada 4 horas e mesas só para contas.
- Sit & Go de uma mesa, com fila, níveis de blinds e prêmios.
- Ligas com convite, temporadas, partidas marcadas e classificação.
- API HTTP e WebSocket, com o front embutido no binário.
- Versão do servidor no log de início.
