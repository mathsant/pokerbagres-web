<p align="center">
  <img src="web/public/icon-192.png" width="96" alt="">
</p>

<h1 align="center">PokerBagres</h1>

<p align="center">Texas Hold'em No-Limit para jogar com os amigos, no celular ou no computador, só com fichas fictícias.</p>

![Mesa com cinco jogadores, no river](docs/images/table.webp)

Crie uma mesa, mande o link e jogue. Para uma mesa privada, basta um apelido.

## O que dá para fazer

- **Mesa privada por link**, de 2 a 6 lugares, com placar, últimas mãos e reações.
- **Bots** em três níveis, para completar a mesa.
- **Mesas públicas**, para jogar com quem aparecer.
- **Conta e carteira**, com Google ou e-mail e senha, e recarga de 15.000 fichas a cada 4 horas.
- **Sit & Go** de uma mesa, que começa quando enche.
- **Ligas** entre amigos, com partidas e classificação.
- **Temas**: cada pessoa escolhe o cenário, a mesa e o verso das cartas.

| Boteco | Arraiá |
|---|---|
| ![Mesa de lata num boteco](docs/images/theme-bar.webp) | ![Mesa de chita numa festa junina](docs/images/theme-june.webp) |

As fichas não têm valor real: não há compra, venda, transferência, saque nem prêmio. O site é para maiores de 18 anos.

## Como rodar

Você precisa de Go 1.27, Node 26.15.1 ou mais novo, pnpm 12 e Docker.

```bash
cp .env.example .env
docker compose up -d db
pnpm --dir web install

# terminal 1: servidor em :8080, que cria as tabelas ao subir
set -a; . ./.env; set +a
go run ./cmd/server

# terminal 2: front em :5173
pnpm --dir web dev
```

Abra <http://localhost:5173>. No Windows, use o Git Bash.

Mesas públicas, contas, Sit & Go e ligas vêm desligados. Para ligar, mude no `.env`:

| Variável | O que liga | Precisa de |
|---|---|---|
| `PUBLIC_TABLES` | Mesas públicas | |
| `ACCOUNTS` | Contas e carteira | Google ou `PASSWORD_LOGIN` |
| `PASSWORD_LOGIN` | Entrada com e-mail e senha | `ACCOUNTS`, e um serviço de e-mail ou `EMAIL_CONFIRMATION=false` |
| `SIT_AND_GO` | Sit & Go | `ACCOUNTS` |
| `LEAGUES` | Ligas | `ACCOUNTS` |

As outras opções, como tempos, blinds e limites, estão comentadas no [`.env.example`](.env.example).

## Testes

```bash
go test -race ./...                              # servidor; os testes de banco pedem TEST_DATABASE_URL
pnpm --dir web test                              # front
pnpm --dir web exec playwright install chromium  # uma vez, antes do próximo
pnpm --dir web e2e                               # fluxos completos no navegador; precisa do banco no ar
```

O [`CLAUDE.md`](CLAUDE.md#comandos-úteis) lista os demais comandos: lint, geração de código e simulações de bots.

## Como funciona

Go no servidor, React com TypeScript no front, WebSocket entre os dois e PostgreSQL. Em produção, tudo sai em um binário só, com o front embutido.

- **O servidor decide.** O navegador pede ações e mostra o que recebe, sem nenhuma regra de poker.
- **Carta escondida não trafega.** Cada pessoa recebe uma versão própria do estado da mesa, sem as cartas dos outros.
- **Uma goroutine por mesa** é dona do estado e recebe os comandos por channel.
- **O motor é puro**: sem rede, banco ou relógio. Fichas são inteiros e se conservam em qualquer mão.

| Pasta | O que tem |
|---|---|
| `cmd/server` | Início do servidor e configuração |
| `internal/poker` | Motor do jogo |
| `internal/table` | Mesas em andamento |
| `internal/bot` | Bots |
| `internal/transport` | API HTTP e WebSocket |
| `internal/account`, `wallet`, `tournament`, `league` | Contas, carteira, Sit & Go e ligas |
| `db` | Migrations e consultas |
| `web` | Front e testes no navegador |
| `design` | Telas, componentes e tokens |
| `specs` | Spec, plano e tarefas de cada entrega |

## Documentação

- [Roadmap](docs/roadmap.md): entregas, ordem e situação.
- [Deploy](docs/deploy.md): como publicar no Render com o banco no Neon, e os limites do plano gratuito.
- [Arquitetura](.specify/memory/architecture.md) e [princípios](.specify/memory/constitution.md).

Cada entrega começa por uma spec em `specs/`, com os comandos `/specify`, `/plan`, `/tasks` e `/implement` do Claude Code.

## Licença

MIT. Veja [LICENSE](LICENSE).
