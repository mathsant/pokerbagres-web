# Changelog do back-end

O formato é o do [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e as versões seguem o [SemVer](https://semver.org/lang/pt-BR/). Como e quando escrever aqui está em [Versões e documentação](../versioning.md).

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
