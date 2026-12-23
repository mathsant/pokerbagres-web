# Pesquisa: Bots

**Feature**: `specs/003-table-bots` | **Data**: 2026-12-22

Decisões técnicas da entrega 3. Cada uma tem decisão, justificativa e alternativas. As decisões da entrega 2 (`specs/002-private-table/research.md`, R1 a R17) continuam valendo. Aqui só entra o que muda ou é novo.

## B1. Onde mora a decisão do bot

- **Decisão**: um pacote novo `internal/bot` com uma função pura `Decide(view poker.PlayerView, level Level, rng *rand.Rand) poker.Action`. Ele não importa rede, banco, relógio nem log, e o sorteio entra por parâmetro, como o baralho no motor. Usa `internal/poker/eval` e `internal/poker/card` para avaliar mãos.
- **Justificativa**: `architecture.md` já reserva `internal/bot/` para isso. Uma função pura sobre a visão do jogador é testável em milissegundos, repetível com semente fixa e não tem como ver mais do que a visão (RF-016).
- **Alternativas**: decidir dentro de `internal/table`, que mistura regra de bot com goroutine e relógio e fica difícil de simular aos milhares; uma interface `Player` comum a pessoas e bots, que é abstração demais para um único uso.

## B2. A visão que o bot recebe

- **Decisão**: o bot recebe `t.hand.View(seat)`, a mesma função que monta as cartas e as ações válidas de `TableView` para uma pessoa naquele lugar (`internal/table/view.go`). Antes de cada mão, cada bot passa a ser tratado como `dealt` igual a qualquer jogador. O teste prova duas coisas: a entrada de `Decide` é igual (`reflect.DeepEqual`) a `hand.View(seat)`, e ela não contém nenhuma carta fechada de outro lugar.
- **Justificativa**: é o princípio 2 ("os bots recebem a mesma visão que um jogador receberia"). Reusar a mesma função elimina o risco de uma visão "de bot" com dados a mais.
- **Alternativas**: passar `TableView` inteira, que tem placar, apelidos e relógio, inúteis para decidir; criar uma struct própria de bot, que abre a porta para vazar algo novo.

## B3. Algoritmo e níveis

- **Decisão**: equidade por Monte Carlo, como o protótipo (`docs/brief/reference/prototype.html`, `decide`/`equity`), escrita em Go idiomático, sem portar linha a linha. A partir das cartas próprias e da mesa, sorteia as cartas desconhecidas entre as que o bot não vê, avalia com `eval` e estima a chance de ganhar. Com ela, as pot odds e um pouco de ruído, escolhe entre desistir, passar, pagar, apostar ou aumentar. O tamanho da aposta é arredondado para o small blind e limitado por `MinTo`/`MaxTo`. Parâmetros por nível, os mesmos do protótipo:

  | Nível | Simulações | Ruído | Folga | Aposta | Blefe | Medo | Entrada |
  |---|---|---|---|---|---|---|---|
  | `easy` | 40 | 0,16 | −0,09 | 0,40 | 0,03 | 0 | 0,90 |
  | `medium` | 140 | 0,06 | 0 | 0,60 | 0,05 | 0,06 | 1,10 |
  | `hard` | 320 | 0,02 | 0,03 | 0,85 | 0,06 | 0,16 | 1,25 |

  O número de oponentes vem de quem ainda está na mão (`InHand`) na visão.

  Se a ação escolhida não estiver em `Legal.Types`, vale a mais próxima permitida: `raise`/`bet` caem para `call`/`check`, e `call` cai para `check`. Um teste cobre cada fallback.
- **Justificativa**: o protótipo já foi jogado e aprovado, e seus níveis se distinguem. A equidade vem só do que o bot vê, então respeita B2. O custo é baixo: 320 simulações com até 5 oponentes ficam abaixo de 10 ms.
- **Alternativas**: tabelas de mãos iniciais e regras fixas, que deixam os níveis parecidos e são fáceis de explorar; CFR ou solver, desproporcionais para fichas fictícias entre amigos.

## B4. Sorteio dos bots

- **Decisão**: `math/rand/v2` com `rand.New(rand.NewPCG(seed1, seed2))`, um gerador por mesa, criado com semente de `crypto/rand` em produção e semente fixa em teste. Só a goroutine da mesa usa esse gerador: com ele sorteia o tempo de pensar e cria, para cada decisão, um gerador filho (`rand.New(rand.NewPCG(r.Uint64(), r.Uint64()))`). É o filho que vai para `Decide`, fora da goroutine, então nenhum gerador é usado por duas goroutines.
- **Justificativa**: o embaralhamento continua com `crypto/rand` (R11 da entrega 2), porque é ele que protege o jogo. O sorteio do bot não precisa ser imprevisível, mas precisa ser repetível em teste. A biblioteca padrão basta, e não há dependência nova.
- **Alternativas**: `crypto/rand` para tudo, que deixa a simulação lenta e não repetível; `math/rand` global, que não é repetível nem seguro entre goroutines.

## B5. Rodar a decisão sem travar a mesa

- **Decisão**: quando a vez é de um bot, `startTurn` liga o relógio normal (20 s + reserva) e chama `t.runBot`. Esse método copia a visão e o nível, sorteia o tempo de pensar `d` entre `BotThinkMin` e `BotThinkMax` e dispara uma goroutine. A goroutine calcula `Decide`, espera o que falta de `d` e manda a ação de volta com `t.post`. Ao chegar, a ação só vale se `t.clock == c && c.turnSeq == seq`. Se o bot não responder, o relógio da vez esgota como para uma pessoa: passa se puder, senão desiste (RF-019). Bots nunca ficam `sitting_out` (RF-026).
- **Justificativa**: o cálculo roda fora da goroutine da mesa, que continua atendendo pessoas. O `turnSeq` descarta respostas atrasadas, como já fazem os timers (R1/R2 da entrega 2), e o relógio de sempre serve de prazo, sem mecanismo novo. Com `testing/synctest`, o tempo de pensar é testado sem esperar.
- **Alternativas**: decidir dentro da goroutine da mesa, que bloqueia a mesa durante o cálculo; um `context` com prazo próprio, que duplica o relógio da vez.

## B6. Bot como jogador da mesa

- **Decisão**: o bot é um `table.Player` com o campo `Bot *BotInfo` (`Level`, `nextLevel`), e `nil` indica uma pessoa. O `Guest` dele é um id sintético `bot:<16 bytes aleatórios em base64url>`. O `:` não existe no alfabeto do cookie, então não colide com convidados. Lugar, pilha, livro (`buy_in`/`cash_out`), placar e gravação são os de qualquer jogador. Os bots não têm conexão e não entram no fechamento por inatividade. Na visão, a placa do bot sai com `bot: {level}`, e o front não mostra "Desconectado" para bots.
- **Justificativa**: reaproveita a conservação, o placar e a persistência da entrega 2 sem caminho paralelo. RF-014 e RF-015 valem de graça.
- **Alternativas**: tabela e tipo separados para bots, que duplicam livro, placar e gravação; tratar o bot como "pessoa conectada", que confunde o fechamento por inatividade.

## B7. Mudanças que valem na próxima mão

- **Decisão**:
  - **Entrar**: o bot senta na hora, num lugar vago, com `buy_in`. Como a mão em andamento já fixou `dealt`, ele só joga a próxima, e a visão mostra `joiningNextHand`. A mesma marca passa a aparecer para a pessoa que senta no meio da mão.
  - **Nível**: `nextLevel` é aplicado em `endHand`. Fora de mão, a troca vale na hora. Várias trocas na mesma mão: vale a última.
  - **Remover**: na mão, marca `exitAfterHand`; o bot joga até o fim e sai em `endHand` com `cash_out`. Fora de mão, sai na hora. `KeepBot` desfaz a marca. Diferente do `leaveAfterHand` das pessoas, o bot não desiste na vez.
  - **Novo stack**: em `endHand`, bot com pilha zero recebe outro `buy_in` de `BotStackBB` e continua `active`.
- **Justificativa**: o motor já resolve "entra na próxima" com `dealt`. As outras mudanças entram no ponto onde a entrega 2 já aplica as saídas.
- **Alternativas**: uma fila genérica de mudanças pendentes, que é mais código para três casos simples.

## B8. Pessoa que senta com a mesa cheia

- **Decisão**: sem lugar vago e com bot sentado, quem chega vira um `Player` com `Status = waiting` e sem lugar (RF-021). Pode conectar no WebSocket e vê a mesa como espectador, com "Entra na próxima". Não há pareamento guardado entre pessoa e bot. Sempre que a mesa está entre mãos (no fim da mão, ao sentar, ao sair, ao carregar), `seatWaiting()` resolve a fila:
  1. aplica as saídas pendentes;
  2. para cada pessoa esperando, na ordem de chegada: se há lugar vago, senta nele; senão, tira o bot com o maior `SatSeq` (o último que sentou) com `cash_out` e senta no lugar dele, com `buy_in`.

  Durante a mão, a visão marca "Sai após a mão" nos bots que vão ceder o lugar, calculados pela mesma regra: os k bots de maior `SatSeq` sem saída marcada, com k = pessoas esperando − lugares que vão vagar.

  Pode sentar enquanto `esperando < lugares vagos + lugares com saída marcada + bots sem saída marcada`. Fora disso, `ErrTableFull` (RF-023). Se a pessoa que espera sai, ela simplesmente sai da fila e o bot fica.
- **Justificativa**: sem estado de pareamento não há o que dessincronizar, nem com a criadora removendo bots ou com uma queda. Cobre o caso de borda "criadora remove o bot escolhido": a saída marcada libera o lugar do mesmo jeito.
- **Alternativas**: reservar um lugar e guardar `yieldTo` no bot, o que exige desfazer o pareamento quando a criadora mexe; trocar o bot no meio da mão, o que o roadmap proíbe.

## B9. Qual bot é "o último que entrou"

- **Decisão**: `SatSeq` é o `Seq` do lançamento `buy_in` que sentou o jogador. Ele é único, cresce sempre e é gravado na linha do jogador. O novo stack de um bot zerado não muda o `SatSeq`.
- **Justificativa**: usa um contador que já existe (`entrySeq`), sem relógio nem desempate.
- **Alternativas**: `created_at`, que pode empatar e depende do relógio; a ordem de `players` em memória, que se perde ao carregar (a consulta ordena por `guest_id`).

## B10. Bot que nunca jogou não entra no placar

- **Decisão**: `Player.Played` vira `true` quando o jogador recebe cartas pela primeira vez, e é gravado. O placar omite bots com `Played == false` que já saíram. Os lançamentos deles ficam no livro, imutável, com `buy_in` e `cash_out` de mesmo valor, então a soma e a conservação continuam certas.
- **Justificativa**: cumpre o caso de borda da spec sem apagar lançamento.
- **Alternativas**: adiar o `buy_in` até a primeira mão, que quebra a conservação enquanto o bot está sentado sem ter jogado; apagar a linha do jogador, que contraria o livro imutável.

## B11. Persistência e queda

- **Decisão**: migration `00002_add_table_bots.sql` em `table_players`:
  - `bot_level text NULL CHECK (bot_level IN ('easy','medium','hard'))`;
  - `sat_seq bigint NOT NULL DEFAULT 0`;
  - `exit_after_hand boolean NOT NULL DEFAULT false`;
  - `played boolean NOT NULL DEFAULT false`;
  - status ganha `waiting`.

  Toda mudança de bot, inclusive no meio da mão, chama `save()`, que grava o nível já com `nextLevel` aplicado e `exit_after_hand`. As pilhas gravadas continuam as do início da mão (R3 da entrega 2). Ao carregar, `newTable` aplica as saídas marcadas e roda `seatWaiting()` antes da primeira mão. O resultado é o mesmo de a mão anulada ter terminado ali, então as mudanças pendentes não se perdem (RF-027). O `Down` apaga as linhas `waiting`, remove as colunas e restaura o `CHECK` de status.
- **Justificativa**: gravar o estado "como ficará depois da mão" casa com a anulação da mão. Nada de novo precisa ser gravado no meio da mão além das próprias mudanças.
- **Alternativas**: tabela própria para mudanças pendentes, desnecessária; não gravar no meio da mão, que perde a mudança numa queda.

## B12. A mesa pausa sem pessoas

- **Decisão**: `maybeStartHand` passa a exigir pelo menos 2 jogadores `canPlay`, sendo pelo menos 1 deles uma pessoa (`Bot == nil`) (RF-024). Sem isso, a fase fica `waiting`. A visão já traz `you.isHost`, e o front mostra "Adicione um bot para jogar" à criadora e "Esperando jogadores" aos outros (RF-025).
- **Justificativa**: é uma linha a mais na regra que já decide quando a mão começa.
- **Alternativas**: um estado `paused` novo, que é a mesma coisa que `waiting` com outro nome.

## B13. Nomes dos bots

- **Decisão**: `Rules.BotNames` tem por padrão os 8 nomes de peixe do protótipo. O nome de um bot novo é sorteado entre os da lista cuja chave normalizada (`NormalizeNickname`) não está em uso por ninguém sentado ou esperando. O `sit` de pessoas já recusa uma chave em uso, então um apelido igual ao nome de um bot é recusado. `Rules.Validate` exige `len(BotNames) >= MaxSeats`, então sempre sobra um nome (há no máximo `MaxSeats` jogadores sentados ao mesmo tempo, pessoas incluídas).
- **Justificativa**: reaproveita a normalização da entrega 2 (R10).
- **Alternativas**: "Bot 1", "Bot 2", descartado na spec.

## B14. Valores configuráveis

- **Decisão**: `Rules` ganha `BotThinkMin` (1 s), `BotThinkMax` (4 s), `BotStackBB` (100) e `BotNames`. Variáveis de ambiente: `BOT_THINK_MIN`, `BOT_THINK_MAX`, `BOT_STACK_BB` e `BOT_NAMES` (separados por vírgula). `Validate` exige 0 < mín ≤ máx < `TurnTime`. O e2e usa tempos curtos.
- **Justificativa**: RF-030, no mesmo padrão de R12 da entrega 2.

## B15. Simulação entre níveis e custo no CI

- **Decisão**: `internal/bot/sim_test.go` joga mãos completas só com o motor e `Decide`, sem `internal/table`, usando baralho e sorteio de semente fixa:
  - **Validade**: os três níveis, misturados em mesas de 2 a 6 lugares, jogam N mãos. Toda ação passa em `hand.Apply`, e as fichas se conservam.
  - **Ranking**: mãos espelhadas (cada baralho jogado de novo com os lugares trocados), heads-up Difícil × Médio e Médio × Fácil. Passa se o mais forte termina com saldo positivo.

  Tamanho: por padrão, 400 mãos de validade e 1.200 pares espelhados por confronto (cerca de 25 s com `-race`), o bastante para o `go test -race ./...` de sempre. Com `BOT_SIM=full`, roda 100.000 mãos de validade e 20.000 pares por confronto. Cada simulação é dividida em 8 partes paralelas, cada uma com sua semente.

  **Resultado medido** (2026-12-22, `BOT_SIM=full`, cerca de 7 min sem `-race`): as 100 mil mãos sem ação recusada nem ficha a mais ou a menos; Difícil +48,7 bb/100 mãos contra Médio; Médio +65,9 bb/100 contra Fácil. Os parâmetros do protótipo (B3) não precisaram de ajuste. O CI ganha um passo `BOT_SIM=full go test ./internal/bot -run Sim` sem `-race`. Com sementes fixas o resultado é sempre o mesmo, então o teste não pisca.

  **Revisão** (2026-12-23): no CI, a simulação completa passou a rodar dividida em 6 jobs paralelos, e só quando mudam `internal/bot`, `internal/poker`, `go.mod`/`go.sum` ou o próprio workflow. O tamanho não mudou, e a versão padrão segue em todo run.
- **Justificativa**: cumpre os dois critérios do roadmap sem deixar o teste comum lento. As mãos espelhadas tiram a sorte das cartas da comparação, e com menos mãos a diferença fica clara.
- **Alternativas**: rodar as 100 mil mãos com `-race` em todo teste, que leva minutos; comparar níveis sem espelhar, que exige muito mais mãos para vencer a variância.

## B16. Protocolo

- **Decisão**: o mesmo `table_state` completo, com campos novos, e quatro comandos da criadora: `add_bot`, `set_bot_level`, `remove_bot` e `keep_bot` (`contracts/ws-protocol.md`). Criar mesa aceita `bots` e `botLevel`, e o resumo do convite diz se dá para sentar e se é no lugar de um bot (`contracts/http-api.md`). Os tipos do front são gerados pelo tygo.
- **Justificativa**: segue R7 da entrega 2, sem delta e sem mensagem nova.

## Telas cobertas e divergências design × spec

Telas desta entrega (vinculadas em `design/manifest.md`):

- `design/screens/table.md`: estado "Bot", "Adicionar bot"/"Pôr bot", diálogos, "Entra na próxima", "Sai após a mão", "Adicione um bot para jogar".
- `design/screens/create-table.md`: "Bots para completar" e "Nível dos bots".
- `design/screens/join-table.md`: bots na lista e mesa cheia com bot.

Divergências (a spec vence):

1. **Nível**: o protótipo troca na hora ("A mudança de nível vale na hora."). Pela spec, vale na próxima mão (RF-007), e o texto do diálogo muda para "A mudança vale a partir da próxima mão."
2. **Fichas do bot**: o design diz "Ele entra na próxima mão, com 5.000 fichas." A spec pede 100 big blinds (RF-012), então o texto mostra o valor calculado.
3. **Lugar vago**: o design mostra "Adicionar bot" para todos. Pela spec, só a criadora vê, e os outros veem "Lugar vago" (RF-004).
4. **Pessoa esperando lugar**: o design não tem esse estado. Usa a faixa da mesa com "Você entra na próxima mão, no lugar de um bot", com os componentes que já existem.
5. **Join com mesa cheia de bots**: o design só tem "Mesa cheia". O texto novo do botão fica a cargo do front ("Sentar na próxima mão"), sem componente novo.
6. **Selo no celular**: o protótipo esconde o selo com nomes de 8 letras ou mais. A spec exige o selo sempre (RF-009). No celular, o nome é truncado, mas o selo fica.
