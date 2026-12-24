# Pesquisa: Mesa privada por link

**Feature**: `specs/002-private-table` | **Data**: 2026-12-22

A stack vem de `.specify/memory/architecture.md` e não é rediscutida aqui. Este arquivo registra as decisões novas desta entrega, as dependências que ela adiciona e o mapeamento das telas.

## R1. Goroutine da mesa e registro de mesas

- **Decisão**: cada mesa aberta é um `*table.Table` com uma goroutine (`run`) dona de todo o estado. Ela lê comandos de um channel `cmds chan command` e timers de um `select`. Cada comando traz um channel de resposta. O `table.Registry` guarda `map[code]*Table` atrás de um `sync.Mutex`. O mutex protege só o mapa, nunca o estado de uma mesa. Na subida, o registro carrega do banco as mesas com `status = 'open'` e inicia uma goroutine para cada uma.
- **Justificativa**: é o padrão da arquitetura ("uma goroutine por mesa, comandos por channel, sem mutex em volta do estado"). O mapa é compartilhado por todas as requisições HTTP, por isso o mutex.
- **Alternativas**: uma goroutine "registro" com channel próprio. Ela daria o mesmo resultado com mais código. Carregar as mesas sob demanda, na primeira visita, complicaria o fechamento por inatividade depois de uma queda.

## R2. Tempo e testes de tempo

- **Decisão**: a mesa usa `time.Timer`/`time.AfterFunc` reais, que mandam um comando para a própria goroutine (`timerFired{kind, handSeq}`), e testa o tempo com `testing/synctest` (estável desde o Go 1.25). Dentro da bolha do `synctest.Test`, o relógio é falso e avança sozinho quando todas as goroutines estão bloqueadas, então 20 s + 30 s ou 30 min passam na hora. Timers antigos são descartados pelo `handSeq`/`turnSeq` do comando.
- **Justificativa**: o roadmap pede "relógio injetado e testes que avançam o tempo sem esperar". O `synctest` entrega isso só com a biblioteca padrão, sem uma interface `Clock` espalhada pelo código.
- **Alternativas**: uma interface `Clock` com `Now`/`AfterFunc` e um relógio falso. Funciona, mas é mais código e mais fácil de esquecer num ponto.

## R3. Persistência e anulação da mão

- **Decisão**: o banco guarda só o estado **entre mãos**. Ao fim de cada mão e a cada mudança entre mãos (sentar, sair, novo stack, voltar ao jogo, remover, fechar), a goroutine grava numa transação as pilhas (`table_players.stack`), o status de cada pessoa, o dealer e os lançamentos novos do placar. A mão em andamento só existe na memória. Se o processo cair, o banco já tem as pilhas do início da mão, e a mão é anulada de graça (RF-025). Mudanças pedidas durante uma mão (sair, remover) só são aplicadas e gravadas ao fim dela.
- **Gravação**: síncrona, dentro da goroutine da mesa, com `context.WithTimeout` de 5 s. Se falhar, registra o erro em log sem dados privados, mantém o estado em memória e tenta de novo na próxima gravação, que reescreve o estado inteiro. A mesa não para por causa do banco.
- **Justificativa**: uma gravação por mão (poucos ms) não atrasa o jogo de 6 pessoas, e a gravação síncrona mantém a ordem sem uma fila extra.
- **Alternativas**: gravar cada ação, para retomar a mão no meio. A spec manda anular, não retomar. Um gravador assíncrono traria ordem e falha mais difíceis de testar.

## R4. Placar como livro de lançamentos

- **Decisão**: a tabela `table_ledger_entries` só recebe inserções. Cada linha é um `buy_in` (stack inicial ou novo stack) ou um `cash_out` (pilha final de quem saiu, foi removido ou estava sentado quando a mesa fechou). Saldo de uma pessoa = pilha atual + soma dos `cash_out` − soma dos `buy_in`. Invariante, testado com muitas mãos: soma das pilhas + pote = soma dos `buy_in` − soma dos `cash_out` (RF-041), e a soma dos saldos é zero (RF-028).
- **Idempotência**: cada lançamento tem `(table_id, entry_seq)` único, com `entry_seq` gerado pela goroutine da mesa. Regravar o mesmo estado depois de uma falha não duplica nada (`ON CONFLICT DO NOTHING`).
- **Justificativa**: segue a mesma ideia da carteira (princípio 3). O placar vira uma conta sobre lançamentos, e não um número guardado que pode divergir.

## R5. Identidade de convidado

- **Decisão**: o cookie `pb_guest` guarda `<guestID>.<assinatura>`. O `guestID` tem 16 bytes de `crypto/rand` em base64url, e a assinatura é HMAC-SHA256 com o segredo `GUEST_COOKIE_SECRET`. O cookie é `HttpOnly`, `SameSite=Lax`, `Secure` em produção, `Path=/` e dura 400 dias. Ele é emitido na primeira requisição que precisa dele (criar mesa ou sentar). Fica em `internal/account/guest.go`, como manda a arquitetura. O `GuestID` é o que liga uma pessoa à criadora (`host_guest_id`), à sua linha do placar e ao bloqueio. Nenhuma tabela de convidados no banco: a identidade é só o cookie.
- **WebSocket**: o upgrade lê o mesmo cookie. O `coder/websocket` recusa `Origin` de outro site por padrão, e a mesa não abre `InsecureSkipVerify`.
- **Alternativas**: um token no `localStorage`. Fica exposto a XSS e precisaria ser mandado à mão no WebSocket. Uma sessão no banco seria uma tabela a mais sem necessidade nesta entrega.

## R6. Código de convite

- **Decisão**: 8 caracteres em base32 Crockford (sem I, L, O e U), gerados com `crypto/rand`, o que dá 40 bits. O índice é único, e uma colisão gera outro código. Quem digita o código pode usar minúsculas e hífen (a entrada é normalizada). O link é `https://<host>/m/<CODE>`, e o host vem da requisição, então trocar o domínio não muda código.
- **Justificativa**: o RF-002 pede um código difícil de adivinhar. Com algumas centenas de mesas abertas, a chance de acertar uma por tentativa fica abaixo de 1 em 10⁹. O código de 4 caracteres do design é só exemplo.

## R7. Protocolo da mesa ao vivo

- **Decisão**: o HTTP cuida do que vem antes de sentar (criar, consultar o convite, sentar), e o WebSocket `/ws/tables/{code}` cuida de tudo depois. A cada mudança, o servidor manda a cada conexão uma mensagem `table_state` com a **visão completa** daquele jogador, nunca deltas. Toda visão leva `stateSeq`, um contador que sobe a cada mudança de estado. O cliente manda `actionSeq = stateSeq` que viu ao agir. Se o número for diferente do atual, a ação é recusada como `stale`, e isso cobre a ação repetida, a dupla de abas e a ação antiga (RF-023). Contrato em `contracts/ws-protocol.md`.
- **Justificativa**: sem animação nesta entrega, mandar o estado inteiro torna a reconexão igual a uma mensagem comum, e com 6 jogadores a mensagem tem poucos KB. A entrega 4 pode acrescentar eventos para animar sem mudar o `table_state`.
- **Alternativas**: eventos com deltas. Exigiriam replay e ordenação no cliente, e o risco de estado divergente seria maior.

## R8. Conexões lentas e fila de saída

- **Decisão**: cada conexão tem uma goroutine de leitura e uma de escrita, com um `chan []byte` de saída com buffer de 16. A goroutine da mesa nunca bloqueia ao mandar uma mensagem: se o buffer estiver cheio, a conexão é fechada e o cliente reconecta e recebe o estado completo. A mesa mantém uma contagem de conexões por jogador, que alimenta o `connected` e o fechamento por inatividade (RF-034).
- **Justificativa**: um celular lento não pode travar a mesa de todos.

## R9. Visão por jogador e vazamento

- **Decisão**: `internal/table/view.go` monta `TableView` para um `GuestID` a partir de `poker.Hand.View(seat)`, ou de `poker.Spectator` para quem não está sentado ou está "de fora". Os dados da mesa (apelidos, status, relógio, placar) vêm por cima. Os DTOs com tags JSON ficam em `internal/transport/message.go`, e é deles que o `tygo` gera os tipos. Testes antes do código: (a) `internal/table/view_test.go` percorre todas as fases e todos os lugares e procura cartas alheias; (b) `internal/transport/message_test.go` serializa cada tipo de mensagem (`table_state`, `action_rejected`, `table_closed`, erros HTTP) e procura em cada uma as cartas fechadas dos outros.
- **Logs**: só `table_code`, `seat`, `action_type`, `hand_seq` e o erro. Um teste captura o `slog` de uma mão inteira e procura cartas.

## R10. Normalização do apelido e nova dependência

- **Decisão**: o apelido aceito é `strings.TrimSpace` com 1 a 12 runas. A chave de comparação é: NFD, remover marcas (`unicode.Mn`), `strings.ToLower` e NFC. Usa `golang.org/x/text/unicode/norm` e `golang.org/x/text/runes` + `transform`.
- **Dependência nova**: `golang.org/x/text` (v0.45.0, a mais recente no proxy em 2026-12-22, conferida com `go list -m -versions`). É mantida pelo time do Go, e a biblioteca padrão não tem normalização Unicode. Montar uma tabela de acentos à mão erraria casos como "ç" composto e decomposto.
- **Alternativas**: comparar só sem diferenciar maiúsculas, o que fica abaixo do que a spec pede.

## R11. Embaralhamento

- **Decisão**: `internal/table/shuffle.go`, com Fisher–Yates sobre `card.NewOrderedDeck()` usando `crypto/rand` (`rand.Int`). A `Table` recebe um `Shuffler func() card.Deck` na construção. Em teste, entra um baralho fixo.

## R12. Valores configuráveis

- **Decisão**: `table.Rules` reúne tempo da vez (20 s), reserva (30 s), pausa do showdown (3 s), stack inicial em big blinds (100), opções de blinds, lugares (2 a 6), mãos esgotadas até ficar "de fora" (2) e tempo de inatividade (30 min). Os valores são lidos de variáveis de ambiente em `cmd/server/config.go`, com esses padrões, e validados na subida (RF-042). Um valor inválido derruba a subida com uma mensagem clara.

## R13. Front: rotas e dados

- **Rotas** (`web/src/app/router.tsx`): `/` é o Início; `/new` é Criar mesa; `/m/:code` mostra Entrar na mesa se o cookie não está sentado na mesa e a Mesa se está. A decisão vem do campo `you` da consulta do convite.
- **HTTP** via TanStack Query (`web/src/shared/api/client.ts`). Mesa ao vivo num store Zustand (`web/src/features/table/tableStore.ts`), alimentado por `useTableSocket.ts`, que reconecta com espera crescente (0,5 s até 5 s). O store **substitui** o estado a cada `table_state`, nunca mistura.
- **Nome da mão**: `web/src/features/table/handName.ts` monta o texto pt-BR a partir de `category` + `ranks` (decisão R6 da entrega 1).
- **Sem animação**: cada `table_state` é desenhado direto (princípio 6). GSAP não entra nesta entrega.

## R14. Servir o front e build

- **Decisão**: em produção, o `vite build` gera `web/dist`, que é embutido no binário por `web/embed.go` (`package web`, `//go:embed all:dist`). O `cmd/server` serve `/api/*` e `/ws/*`, e as outras rotas caem no `index.html` (SPA). Em desenvolvimento, o Vite (porta 5173) faz proxy de `/api` e `/ws` para o Go (porta 8080). Um `Dockerfile` multi-stage (Node 26 → Go 1.27 → `gcr.io/distroless/static`) gera a imagem.

- **Versões do front (ajuste na implementação)**: `@vitejs/plugin-react` 6.3.1 e Zustand 5.1.0, uma versão abaixo do planejado. A 6.4.0 e a 5.1.1 foram publicadas em 2026-12-22, e o pnpm 12 recusa pacotes com menos de 24 h (`minimumReleaseAge`). A trava fica ligada, sem exceção por pacote; subir de versão depois é só trocar no `package.json`.

## R15. Banco local e CI

- **Decisão** (escolha do usuário): um `compose.yaml` na raiz com `postgres:18.7`, porta 5432, volume nomeado e `DATABASE_URL` de exemplo no `.env.example`. As migrations rodam na subida do servidor (`goose.Up` com as migrations embutidas por `db/migrations/embed.go`). O `/localdev` pode refinar isso depois.
- **CI** (etapas da entrega 2 no roadmap): o job Go ganha um service container `postgres:18.7`, `goose up`/`down-to 0`/`up`, `sqlc diff` e `tygo generate` + `git diff --exit-code`. Um job `web` roda `pnpm install --frozen-lockfile`, lint, `tsc --noEmit`, Vitest e `vite build`. Um job `e2e` sobe o binário com Postgres e roda o Playwright. Um build do binário com o front embutido fecha o CI.
- **Testes com banco**: ficam atrás da variável `TEST_DATABASE_URL`. Sem ela, são pulados com `t.Skip`, então o `go test -short` local segue rápido. No CI, ela está sempre definida.

## R16. Deploy

> **Substituído em 2026-12-24** por `docs/deploy.md`: um ambiente só, gratuito, com o banco no Neon.

- **Provedor** (escolha do usuário): **Render**, com um `render.yaml` (Blueprint) que cria dois ambientes iguais, cada um com um web service Docker e um Postgres 18 gerenciado:
  - **teste** (`pokerbagres-staging`): faz deploy automático da `main` quando o CI passa (`autoDeployTrigger: checksPass`). É onde a mesa é jogada por duas ou mais pessoas antes da noite.
  - **produção** (`pokerbagres`): faz deploy manual, pelo painel ou pelo deploy hook, do commit da `main` já testado. Assim, a produção sai da `main` depois do CI verde (roadmap).
- **Domínio** (escolha do usuário): o subdomínio do Render (`*.onrender.com`) por enquanto. Como o link usa o host da requisição (R6), um domínio próprio depois é só configuração.
- **Backup**: o Postgres de produção num plano pago do Render, que tem backup diário automático e recuperação a um ponto no tempo. O plano gratuito expira e não tem backup, então não serve para produção. O ambiente de teste pode usar o plano mais barato. Planos e preços são conferidos no momento do deploy.
- **WebSocket**: o Render repassa WebSocket. O cliente reconecta sozinho num redeploy, e a mão em curso é anulada pela regra de R3.
- **Segredos**: `GUEST_COOKIE_SECRET` é gerado pelo Blueprint (`generateValue: true`), e `DATABASE_URL` vem do banco ligado (`fromDatabase`).
- **Um processo só**: o plano fica em 1 instância, sem autoscaling (constituição, restrições adicionais).
- **ECA Digital**: antes da primeira noite, confirmar com o advogado se já há exigência para mesas privadas (roadmap). Isso não é código, mas é item do quickstart.

## R17. Testes de queda do servidor

- **Decisão**: o teste de integração em `internal/table` (com Postgres) cria uma mesa, joga algumas mãos, começa outra e age até o meio dela. Em seguida, para a goroutine sem gravar (`table.Kill()`, só em teste, via `export_test.go`), recarrega a mesa pelo `Registry` e confere que as pilhas são as do início da mão, que os lugares e o placar se mantêm e que uma nova mão começa. Uma versão ponta a ponta no Playwright fica como verificação manual no quickstart (derrubar o processo).

## Mapeamento de telas e divergências design × spec

Telas cobertas (as vinculadas a `specs/002-private-table` no `design/manifest.md`): **Início** (`home`, só a abertura), **Criar mesa** (`create-table`), **Entrar na mesa** (`join-table`) e **Mesa** (`table`). Fonte visual: `design/screens/<tela>.md`, `design/components.md`, `design/design-system.md` e `design/tokens.css` (copiado para `web/src/shared/styles/tokens.css`, sem redefinir valores).

A spec vence nas divergências:

| Onde | Design | Spec (vale esta) |
|---|---|---|
| Mesa, showdown | botão "Próxima mão"; protótipo segue após 2300 ms | sem botão; próxima mão sozinha após 3 s configuráveis (RF-015) |
| Mesa, lugar vazio | "Adicionar bot" / "Pôr bot" | "Lugar vago"; tocar copia o convite (RF-037), na mesma pílula `--ring-ghost` |
| Mesa, aviso com menos de 2 | "Adicione um bot para jogar" | "Esperando jogadores" com o convite (RF-016) |
| Mesa, sem fichas | protótipo: painel de recompra | botão de novo stack de 100 BB, sem limite (RF-026) |
| Mesa, topo | sem "Placar"; celular sem "Sair da mesa" | botão "Placar" (RF-029); no celular, "Placar" e "Sair" num menu do topo |
| Mesa, criadora | não existe | tocar na placa de outro jogador abre "Tirar da mesa" (como o diálogo do bot); "Fechar mesa" no menu do topo, com confirmação |
| Mesa, "de fora" | não existe | etiqueta "De fora" na placa; na própria barra, botão "Voltar ao jogo" |
| Mesa, relógio | só na barra do próprio jogador no artboard | anel e relógio na placa de quem tem a vez, para todos (RF-018); mesmo token `--ring-turn` |
| Mesa, animações e sons | movimento detalhado | fora da entrega (entrega 4); cada mudança aparece direto |
| Mesa, "Últimas mãos" | botão | fora da entrega (entrega 4) |
| Mesa, fechada | não existe | aviso "Mesa fechada" com o placar final (RF-035) |
| Criar mesa | bots, "Qualquer pessoa", "Só contas" | só nome, blinds e lugares; "Só com o link" fixo, mostrado como texto |
| Entrar na mesa | "entrar com Google"; "Matheus chamou você" | sem o Google; "Matheus chamou você" usa o apelido da criadora se ela já sentou, senão "Você foi chamado para…" |
| Entrar na mesa | sem estados de erro | estados "Mesa cheia", "Convite inválido ou mesa fechada", "Já tem alguém com esse apelido", "Você foi removido desta mesa" |
| Início | "Mesas abertas" | fora da entrega (entrega 5) |
| TopBar | abas e saldo | versão `guest` sem saldo; só "Mesas" funciona, as outras abas ficam fora |

Ficam sem tela nesta entrega: carregando e desconectado. Decisão do plano: um aviso discreto "Reconectando…" na Mesa e esqueletos simples nas páginas, com os tokens existentes.
