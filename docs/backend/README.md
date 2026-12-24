# Back-end

Servidor em Go que decide tudo do jogo: baralho, turnos, fichas, contas e ligas. O navegador só pede ações e mostra o que recebe.

- **Versão**: `cmd/server/version.go`. As mudanças estão no [changelog](CHANGELOG.md).
- **Como manter esta documentação**: [Versões e documentação](../versioning.md).

| Documento | O que tem |
|---|---|
| Este | Arquitetura, pacotes, início, concorrência, segurança, logs e testes |
| [API HTTP](http-api.md) | Rotas, corpos, cookies e erros |
| [WebSocket](websocket.md) | Mensagens da mesa e da conta |
| [Banco de dados](database.md) | Tabelas, migrations e consultas |
| [Configuração](configuration.md) | Variáveis de ambiente |
| [Domínio](domain.md) | Regras do motor, da mesa, dos bots, da carteira, das contas, do Sit & Go e das ligas |

## Visão geral

Um processo só, um monólito modular, com PostgreSQL ao lado.

```mermaid
flowchart LR
  B[Navegador] -->|HTTP e WebSocket| T[transport]
  T --> A[account]
  T --> W[wallet]
  T --> TB[table]
  T --> LB[tournament/lobby]
  T --> LG[league]
  LB --> TB
  LG --> TB
  TB --> P[poker]
  TB --> BT[bot]
  BT --> P
  A & W & TB & LB & LG --> DB[(PostgreSQL)]
```

| Tecnologia | Para quê |
|---|---|
| Go 1.27 | Linguagem |
| `go-chi/chi` | Rotas HTTP |
| `coder/websocket` | WebSocket |
| `jackc/pgx` | PostgreSQL |
| `sqlc` | Gera o Go das consultas de `db/queries` |
| `pressly/goose` | Migrations |
| `coreos/go-oidc` e `x/oauth2` | Entrada com Google |
| `x/crypto` | Argon2id das senhas |
| `tygo` | Gera os tipos TypeScript das mensagens |

As versões exatas estão no `go.mod`.

## Princípios

1. **O servidor decide.** Nenhuma regra de poker existe no navegador.
2. **Carta escondida não trafega.** O estado da mesa é montado para cada pessoa. O motor só entrega as cartas do próprio lugar e as que a mão expôs. Vale também para logs e erros.
3. **Fichas são `int64`** e se conservam em qualquer mão, falha ou repetição.
4. **`internal/poker` é puro**: sem rede, banco, relógio, sorteio ou log. O baralho entra por parâmetro, e um teste recusa os imports proibidos.
5. **Uma goroutine por mesa** é dona do estado.
6. **A mão em andamento nunca vai para o banco.** Se o processo cair, ela é anulada e cada um volta com as fichas do início dela.

## Pacotes

| Pacote | Responsabilidade |
|---|---|
| `cmd/server` | Lê a configuração, monta as dependências, sobe e desliga o servidor |
| `internal/poker` | Motor de uma mão: ações válidas, rodadas, potes, resultado e visão por lugar |
| `internal/poker/card`, `internal/poker/eval` | Cartas e avaliação da melhor mão de cinco |
| `internal/bot` | Decisão de um bot a partir da visão do próprio lugar. Também é puro |
| `internal/table` | Mesas em andamento: lugares, relógio, bots, reações, mesas públicas, de carteira e de torneio |
| `internal/tournament` | Regras puras do Sit & Go: níveis, prêmios e colocações |
| `internal/tournament/lobby` | Filas do Sit & Go, início das partidas, devoluções e resultado |
| `internal/league` | Ligas, temporadas, partidas marcadas e classificação |
| `internal/account` | Convidados, contas, sessões, Google, senhas, códigos por e-mail, limites e presença |
| `internal/wallet` | Extrato imutável, saldo e recarga |
| `internal/mail` | Envio por SMTP |
| `internal/transport` | HTTP e WebSocket. Só traduz: não tem regra |
| `internal/db` | Código gerado pelo sqlc. Não edite |
| `db/migrations`, `db/queries` | Esquema e consultas em SQL |
| `web/embed.go` | Embute o front construído no binário |

Só para testes: `internal/dbtest`, `internal/account/googletest`, `internal/mail/mailtest` e `internal/table/tabletest`.

## Do início ao fim do processo

`cmd/server/main.go` faz, nesta ordem:

1. Lê e valida a configuração. Para no primeiro valor inválido.
2. Conecta ao banco e aplica as migrations que faltam.
3. Cria o registro de mesas e a presença das contas.
4. Prepara o Sit & Go e as ligas. O que estiver desligado tem as partidas abertas canceladas, com as entradas devolvidas.
5. Carrega as mesas abertas e inicia uma goroutine para cada uma. Fecha as de um tipo que foi desligado e as que estavam para fechar.
6. Abre as filas do Sit & Go e o agendador das ligas.
7. Procura o front embutido. Sem ele, avisa no log e serve só a API.
8. Monta contas, carteira, Google e senha, conforme o que está ligado.
9. Inicia a limpeza dos cadastros vencidos, agora e a cada hora.
10. Escuta em `ADDR` e registra `listening`, com a versão.

Ao receber `SIGTERM` ou `Ctrl+C`, espera até 10 segundos pelas requisições e para as mesas onde estão. A mão em andamento é anulada no próximo início.

**Só pode haver um processo.** As mesas, os limites por endereço e a presença ficam na memória. Dois processos gravariam as mesmas mesas.

## Concorrência

Cada `table.Table` tem uma goroutine, iniciada por `start`, que recebe funções por um channel e as executa uma a uma:

```go
for {
    select {
    case <-ctx.Done():
        return
    case f := <-t.cmds:
        f()
    }
}
```

| Método | Quem usa | Como funciona |
|---|---|---|
| `exec` | Requisições e conexões | Manda a função e espera o erro dela. Devolve `ErrClosed` se a mesa acabou |
| `post` | Tarefas internas | Manda sem esperar |
| `afterFunc` | Relógio, pausas e ausência | `time.AfterFunc` cujo retorno roda na goroutine da mesa |

Como só essa goroutine lê e altera o estado, a mesa não precisa de mutex. Os timers guardam um número de sequência: se dispararem tarde, para uma vez que já passou, são ignorados.

O que é compartilhado entre mesas tem mutex próprio e pequeno: o mapa do `Registry`, o índice das mesas públicas, os limites e a presença.

O bot pensa em outra goroutine, com uma cópia da própria visão, para não prender a mesa. A decisão volta como um comando.

Cada conexão tem uma fila de 16 mensagens. Quem não consegue acompanhar é desconectado, sem atrasar os outros, e recebe o estado inteiro ao voltar.

## Persistência das mesas

A mesa grava entre as mãos, em uma transação: a linha dela, a dos jogadores e os lançamentos novos. Cada gravação tem até 5 segundos.

- **Fichas da mesa**: se o banco falhar, o jogo continua e a próxima gravação leva tudo.
- **Fichas da carteira e torneios**: a mesa não começa outra mão e tenta de novo a cada 2 segundos. As chaves de idempotência garantem que repetir não move fichas duas vezes. Enquanto isso, `saving` vai como `true` no estado.

## Segurança

| Risco | Proteção |
|---|---|
| Vazamento de cartas | Visão montada por pessoa, com testes que procuram carta alheia nas mensagens e nos logs |
| Requisição de outro site | `http.CrossOriginProtection` em `/api`, cookies `SameSite=Lax` e a checagem de origem do WebSocket |
| Script de fora | `Content-Security-Policy` com `script-src 'self'` e sem `frame-ancestors` |
| Roubo de sessão | Cookie `HttpOnly`; o banco guarda só o SHA-256 do token |
| Senhas | Argon2id com 19 MiB, 2 passagens e no máximo 4 cálculos ao mesmo tempo; lista de senhas comuns; bloqueio após erros seguidos |
| Descobrir se um e-mail tem conta | O pedido de senha nova responde igual nos dois casos, e o e-mail sai em segundo plano |
| Abuso | Limites por endereço, por e-mail e por conta |
| Endereço falso | Só vale o cabeçalho de `CLIENT_IP_HEADER`. `X-Forwarded-For` nunca é lido, e IPv6 conta por `/64` |
| Corpo enorme | Limite de 4 KiB em HTTP e no WebSocket |
| Erro interno | Vira `500 internal_error`; o texto fica só no log |

Com `EMAIL_CONFIRMATION=false`, ninguém prova que o e-mail é seu, e o cadastro recusa um e-mail que já tem conta.

## Logs

Uma linha JSON por evento, na saída padrão, com `log/slog`. As da mesa levam `table_code`.

| Mensagem | Campos | Quando |
|---|---|---|
| `listening` | `addr`, `version` | O servidor está no ar |
| `tables loaded` | `count` | As mesas abertas foram lidas |
| `hand started`, `hand finished` | `hand_seq` | Início e fim de cada mão |
| `action` | `hand_seq`, `seat`, `action_type`, `bot` | Cada ação aceita |
| `time ran out` | `hand_seq`, `seat`, `action_type` | A mesa agiu por alguém |
| `bot added` | `seat`, `bot_level` | Um bot sentou |
| `table closed`, `table closed at start` | `hand_seq` ou `why` | A mesa fechou |
| `save table` (erro) | `hand_seq`, `error` | O banco não respondeu |
| `tournament paused`, `tournament player ended` | `hand_seq`, `seat`, `position` | Torneios |
| `tournaments cancelled: turned off` | `leagues`, `count` | O recurso foi desligado |
| `match started`, `match missed` | `match`, `players`, `absent` | Ligas |
| `request failed` (erro) | `error` | Uma requisição terminou em 500 |
| `shutting down` | | Desligamento pedido |

Carta, apelido, e-mail, endereço e senha nunca entram no log.

## Código gerado

| Comando | Origem | Destino |
|---|---|---|
| `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate` | `db/queries`, `db/migrations` | `internal/db` |
| `go run github.com/gzuidhof/tygo@v0.2.21 generate` | `internal/transport/message.go` | `web/src/generated/messages.ts` |

O CI falha se o que está no repositório for diferente do gerado.

## Testes

```bash
go test -race ./...                              # tudo; os de banco são pulados sem TEST_DATABASE_URL
go test -short ./internal/poker                  # rápido
go test ./internal/poker -run Conservation -v    # 100 mil mãos aleatórias
go test ./internal/poker -run Reference -v       # mil mãos comparadas com o motor de referência
BOT_SIM=full go test ./internal/bot -run Sim -v  # simulação completa dos níveis de bot
```

- **Banco**: cada teste cria um esquema próprio e o apaga no fim, então pode usar o banco de desenvolvimento.
- **Pureza**: `purity_test.go` confere os imports de `poker` e de `bot`.
- **Rotas**: `TestRoutes`, em `internal/transport/http_wallet_test.go`, tem a lista completa e quebra quando uma rota entra ou sai.
- **Completo no navegador**: veja os testes do [front-end](../frontend/README.md#testes).

O CI (`.github/workflows/ci.yml`) roda os testes com `-race`, o `golangci-lint`, a conferência do código gerado, a simulação dos bots quando `internal/bot` ou `internal/poker` mudam, e a construção da imagem.
