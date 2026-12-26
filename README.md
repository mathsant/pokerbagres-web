<p align="center">
  <img src="web/public/icon-192.png" width="96" alt="">
</p>

<h1 align="center">PokerBagres</h1>

<p align="center">Texas Hold'em No-Limit para jogar com os amigos, no celular ou no computador, só com fichas fictícias.</p>

![Mesa com cinco jogadores, no river](docs/images/table.webp)

Crie uma mesa, mande o link e jogue. Para uma mesa privada, basta um apelido.

## A noite acaba em resenha

Quando a mesa privada fecha, os prêmios da noite saem num show em 3D: quem foi o tubarão, quem mordeu a isca e quem levou o maior pote.

<p align="center">
  <img src="docs/images/recap-show.webp" width="480" alt="Show da resenha: o tubarão sai de um mar de fichas, o maior pote transborda e o bagre da noite é fisgado">
</p>

- **Seis prêmios**, cada um com a sua cena e os seus sons: Tubarão, Bagre da noite, Maior pote, Rei do all-in, Pior azar e Caixa eletrônico.
- **Placar** durante o jogo e no fim, com mãos ganhas, pilha, saldo e quantas vezes cada um pegou fichas.
- **Imagem da resenha**, com os prêmios e o placar, para mandar no grupo.

A resenha aparece nas mesas com um mínimo de mãos jogadas, e quem abre o link da mesa depois também a vê.

## O que dá para fazer

- **Mesa privada por link**, de 2 a 6 lugares, com placar, resenha, últimas mãos e reações.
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

## Documentação

- [Back-end](docs/backend/README.md): arquitetura, API, WebSocket, banco, configuração e regras. [Changelog](docs/backend/CHANGELOG.md).
- [Front-end](docs/frontend/README.md): rotas, estado, mesa e componentes. [Changelog](docs/frontend/CHANGELOG.md).
- [Versões e documentação](docs/versioning.md): como subir a versão de cada lado e o que atualizar em cada mudança.
- [Roadmap](docs/roadmap.md): entregas, ordem e situação.
- [Deploy](docs/deploy.md): como publicar no Render com o banco no Neon, e os limites do plano gratuito.

## Licença

MIT. Veja [LICENSE](LICENSE).
