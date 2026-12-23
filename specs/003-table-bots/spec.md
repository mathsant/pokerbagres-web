# Especificação de Feature: Bots

**Branch**: `feat/table-bots`
**Criado em**: 2026-12-22
**Status**: Rascunho
**Entrada**: descrição original do usuário: "spec 003 -> table-bots" (texto completo em `docs/roadmap.md`, entrega 3, "Texto para o /specify")

## Contexto

Um grupo de amigos raramente chega todo junto, e duas pessoas sozinhas não formam uma boa mesa. Esta entrega põe bots de três níveis (Fácil, Médio e Difícil) na mesa privada da entrega 2 (`specs/002-private-table`), para dar para jogar com poucas pessoas, ou sozinho, enquanto o resto do grupo não chega.

Três princípios guiam a entrega:

- **Ninguém é enganado.** Todo bot aparece como bot, em todas as telas.
- **O bot não sabe mais que um jogador.** Ele decide só com o que um jogador naquele lugar veria.
- **Os níveis são de fato diferentes.** O mais forte ganha do mais fraco no longo prazo.

**Fica fora**: bots em mesa só para contas, Sit & Go ou liga, que nunca terão bots; bots que conversam ou reagem; ajuste de estilo além dos três níveis; animações e sons (entrega 4).

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Matheus cria uma mesa de 6 lugares e põe 4 bots no nível Médio. Senta com seu apelido e já joga contra os bots enquanto manda o link no grupo. Um amigo chega e senta no lugar livre. Quando o sexto chega, a mesa está cheia. Ele senta mesmo assim, e ao fim da mão o último bot que entrou cede o lugar a ele. No meio da noite, Matheus sobe os bots para Difícil e tira um deles. Cada mudança vale a partir da próxima mão. Quando todos vão embora, os bots param de jogar.

### Cenários de aceitação

**Criar a mesa com bots**

1. **Dado** a tela "Criar mesa", **quando** a pessoa escolhe "Bots para completar" (de 0 até lugares − 1) e, com 1 bot ou mais, o "Nível dos bots" (Fácil, Médio ou Difícil), **então** a mesa é criada com esses bots sentados, todos no nível escolhido, e a prévia mostra os bots com a legenda "bot".
2. **Dado** "Bots para completar" em 0, **quando** a tela é exibida, **então** "Nível dos bots" não aparece.
3. **Dado** uma mesa criada com bots e a criadora sentada, **quando** há pelo menos 2 jogadores aptos, **então** a mão começa sozinha, como na entrega 2.

**Adicionar, mudar e remover**

4. **Dado** a criadora na mesa e um lugar vago, **quando** ela toca em "Adicionar bot" (computador) ou "Pôr bot" (celular), **então** abre o diálogo "Adicionar bot" para escolher o nível, com o texto de que ele entra na próxima mão com 100 big blinds.
5. **Dado** um bot adicionado durante uma mão, **quando** a mão está em andamento, **então** ele aparece no lugar com a etiqueta "Entra na próxima" e só recebe cartas na mão seguinte. Entre mãos, entra direto na próxima.
6. **Dado** uma pessoa que não criou a mesa, **quando** vê um lugar vago, **então** vê "Lugar vago", e tocar nele copia o convite, como na entrega 2.
7. **Dado** a criadora na mesa, **quando** toca na placa de um bot, **então** abre um diálogo com o nome do bot e o nível atual, com as opções de mudar para os outros dois níveis ou "Remover da mesa".
8. **Dado** a criadora muda o nível de um bot, **quando** há mão em andamento, **então** o bot termina a mão no nível antigo e joga no novo a partir da próxima.
9. **Dado** a criadora remove um bot durante uma mão em que ele está, **quando** a mão continua, **então** o bot a termina jogando normalmente, mostra a etiqueta "Sai após a mão" e deixa o lugar ao fim dela. Até lá, a criadora pode desfazer com "Manter na mesa".
10. **Dado** a criadora remove um bot que não está numa mão, **quando** confirma, **então** o lugar vaga na hora.
11. **Dado** uma pessoa que não criou a mesa, **quando** toca na placa de um bot, **então** nada abre, e ela não consegue adicionar, mudar ou remover bots, nem mandando o pedido direto ao servidor.

**Bots jogando**

12. **Dado** a vez de um bot, **quando** ele decide, **então** a ação aparece depois de 1 a 4 s, sorteados a cada vez.
13. **Dado** a vez de um bot, **quando** ele decide, **então** usa só o que um jogador naquele lugar receberia: as próprias cartas, as comunitárias, as pilhas, as apostas e as ações válidas. Nunca as cartas fechadas dos outros nem as próximas cartas do baralho.
14. **Dado** a vez de um bot, **quando** ele não decide dentro do tempo da vez, **então** vale a regra do fim do tempo da entrega 2 (passa se puder, senão desiste), e a mesa não trava.
15. **Dado** um bot que perdeu todas as fichas, **quando** a mão termina, **então** ele pega sozinho outro stack de 100 big blinds e joga a próxima mão. Esse stack conta no placar como um novo lançamento.

**Mesa cheia: bot cede o lugar**

16. **Dado** todos os lugares ocupados e pelo menos um bot sentado, **quando** uma pessoa abre o convite, **então** a tela "Entrar na mesa" deixa sentar, avisando que ela entra na próxima mão.
17. **Dado** essa pessoa sentou, **quando** a mão em andamento termina (ou na hora, se não há mão), **então** o bot que entrou por último na mesa sai, e ela ocupa o lugar dele com 100 big blinds. Até lá, ela vê a mesa com "Entra na próxima".
18. **Dado** a mesa cheia e o número de pessoas esperando igual ao número de bots, **quando** mais uma pessoa abre o convite, **então** vê "Mesa cheia", como na entrega 2.

**Mesa sem pessoas**

19. **Dado** uma mesa em que nenhuma pessoa está apta (sentada, com fichas e não "de fora"), **quando** uma mão iria começar, **então** ela não começa, mesmo com 2 bots ou mais: os bots não jogam sozinhos.
20. **Dado** a mesa pausada, **quando** uma pessoa senta, volta ao jogo ou pega outro stack, **então** a próxima mão começa sozinha, se houver pelo menos 2 jogadores aptos.
21. **Dado** menos de 2 jogadores aptos, **quando** a mesa espera, **então** a criadora vê o aviso "Adicione um bot para jogar". Os outros veem que a mesa espera jogadores, como na entrega 2.

**Placar**

22. **Dado** uma mesa com bots, **quando** alguém abre o "Placar", **então** cada bot que jogou na mesa, inclusive os que saíram, tem a sua linha, com o selo "bot", stacks recebidos, pilha atual ou final e saldo.
23. **Dado** qualquer sequência de mãos com bots, entradas, saídas, trocas de nível e novos stacks, **quando** o placar é calculado, **então** a soma dos saldos de pessoas e bots é zero.

### Casos de borda

- **Bot no meio da mão quando a mesa fecha**: a mão é anulada como na entrega 2, e o placar final mostra os bots.
- **Servidor cai e volta**: os bots continuam nos mesmos lugares, com o mesmo nível, e as mudanças pedidas para a próxima mão (entrar, sair, trocar o nível) não se perdem, se já tinham sido salvas.
- **Duas mudanças no mesmo bot durante a mão** (por exemplo, Médio → Difícil → Fácil): vale a última.
- **Remover e depois "Manter na mesa"**: o bot continua, sem sair.
- **Bot adicionado e removido antes de jogar**: o lugar vaga na hora, e o bot não entra no placar.
- **Pessoa esperando o lugar de um bot sai antes da mão terminar**: o bot fica.
- **Criadora remove o bot escolhido para ceder o lugar**: o lugar vai para a pessoa que espera do mesmo jeito.
- **Apelido de pessoa igual ao nome de um bot**: é recusado pela regra de apelido repetido da entrega 2. Um bot novo nunca recebe nome igual ao de alguém sentado.
- **Todos os nomes de bot em uso**: não acontece, porque a lista de nomes tem mais nomes que lugares.
- **Bot e "de fora"**: um bot nunca fica "de fora" e nunca conta para fechar a mesa por inatividade. A mesa fecha após 30 min sem nenhuma pessoa conectada, mesmo com bots.
- **Heads-up entre uma pessoa e um bot**: vale como qualquer mão de 2 jogadores.
- **Mensagens de erro e registros**: não contêm cartas fechadas, inclusive as do bot.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Criar a mesa com bots**

- **RF-001**: "Criar mesa" DEVE ter "Bots para completar", de 0 até o número de lugares − 1, e "Nível dos bots" (Fácil, Médio, Difícil), que só aparece com 1 bot ou mais.
- **RF-002**: Os bots escolhidos ao criar DEVEM sentar na mesa já na criação, todos no nível escolhido.

**Quem controla os bots**

- **RF-003**: Só a criadora (`host`) DEVE poder adicionar, mudar o nível e remover bots. O servidor DEVE recusar o pedido de qualquer outra pessoa, sem mudar o estado.
- **RF-004**: Para a criadora, o lugar vago DEVE mostrar "Adicionar bot" no computador e "Pôr bot" no celular, abrindo o diálogo de nível. Para os outros, continua "Lugar vago", que copia o convite.
- **RF-005**: Para a criadora, a placa de um bot DEVE abrir um diálogo para mudar o nível ou remover o bot.

**Quando a mudança vale**

- **RF-006**: Um bot adicionado DEVE entrar na próxima mão. Durante uma mão, mostra a etiqueta "Entra na próxima".
- **RF-007**: Uma troca de nível DEVE valer a partir da próxima mão. Na mão em andamento, o bot segue no nível antigo.
- **RF-008**: Um bot removido durante uma mão em que está DEVE terminá-la e sair ao fim dela, mostrando "Sai após a mão" até lá. A criadora pode desfazer com "Manter na mesa". Fora de uma mão, o lugar vaga na hora.

**Identidade**

- **RF-009**: Todo bot DEVE aparecer com o selo "bot" em todas as telas que mostram jogadores: a mesa, a prévia de "Criar mesa", a lista de jogadores de "Entrar na mesa" e o placar.
- **RF-010**: Cada bot DEVE receber um nome de peixe da lista do protótipo (Traíra, Dourado, Piaba, Pintado, Lambari, Cascudo, Tucunaré, Surubim), sem repetir o nome de ninguém sentado na mesa.
- **RF-011**: O rótulo acessível da placa do bot DEVE dizer que é bot e o nível, por exemplo "Dourado, bot nível médio, 5.000 fichas".

**Fichas**

- **RF-012**: Um bot DEVE entrar com 100 big blinds, como uma pessoa.
- **RF-013**: Um bot que perde todas as fichas DEVE pegar sozinho outro stack de 100 big blinds ao fim da mão e jogar a próxima. Cada stack do bot é um lançamento (`buy_in`), como os das pessoas.
- **RF-014**: O placar DEVE ter uma linha para cada bot que jogou na mesa, inclusive os que saíram, com o selo "bot", e a soma dos saldos de pessoas e bots DEVE ser zero.
- **RF-015**: As fichas DEVEM se conservar com bots, como no RF-041 da entrega 2: a soma das pilhas e do pote é igual à soma dos stacks recebidos menos as pilhas finais de quem saiu, pessoas e bots.

**Decisão do bot**

- **RF-016**: O bot DEVE decidir só com a mesma visão que um jogador naquele lugar recebe. Ele não tem acesso a cartas fechadas de outros nem ao baralho.
- **RF-017**: O bot DEVE sempre escolher uma ação válida para o momento.
- **RF-018**: A ação do bot DEVE aparecer depois de um tempo sorteado entre 1 e 4 s a cada vez.
- **RF-019**: Se o bot não decidir dentro do tempo da vez, DEVE valer a regra do fim do tempo da entrega 2. Um bot que falha não trava a mesa.
- **RF-020**: Os três níveis DEVEM jogar de forma diferente, com força crescente: em simulação de muitas mãos, Difícil termina com mais fichas que Médio, e Médio com mais que Fácil.

**Mesa cheia**

- **RF-021**: Com todos os lugares ocupados, uma pessoa DEVE poder sentar enquanto houver mais bots sentados do que pessoas esperando lugar. Ela entra na próxima mão.
- **RF-022**: Para cada pessoa esperando, o bot que entrou por último na mesa (dentre os que ainda não vão ceder o lugar) DEVE sair ao fim da mão em andamento, ou na hora se não há mão, e a pessoa ocupa o lugar com 100 big blinds.
- **RF-023**: Sem bot que possa ceder o lugar, a mesa cheia DEVE recusar com "Mesa cheia", como na entrega 2.

**Pausa sem pessoas**

- **RF-024**: Uma mão só DEVE começar com pelo menos 2 jogadores aptos, sendo pelo menos 1 deles uma pessoa apta (sentada, com fichas e não "de fora"). Bots nunca jogam mãos só entre si.
- **RF-025**: Com menos de 2 jogadores aptos, a criadora DEVE ver o aviso "Adicione um bot para jogar". Os outros veem que a mesa espera jogadores.
- **RF-026**: Bots NÃO DEVEM contar como presença para o fechamento por inatividade. Um bot nunca fica "de fora".

**Persistência e segurança**

- **RF-027**: Bots, seus níveis, nomes e mudanças pendentes (entrar, sair, trocar o nível) DEVEM ser salvos com o estado da mesa e sobreviver à queda do servidor, como os jogadores da entrega 2.
- **RF-028**: Nenhuma mensagem, erro ou registro DEVE conter cartas fechadas de outro jogador, inclusive as dos bots e as usadas na decisão do bot.
- **RF-029**: Os textos novos DEVEM estar em pt-BR.
- **RF-030**: O tempo de decisão (1 a 4 s), o stack do bot em big blinds e a lista de nomes DEVEM ser configuráveis no servidor, sem nova entrega.

**Onde não há bots**

- **RF-031**: Bots só DEVEM existir em mesas com fichas da mesa. Nesta entrega são as mesas privadas. Mesas só para contas, Sit & Go e liga nunca terão bots (essas mesas vêm nas entregas 6 a 8).

### Entidades-chave

- **Bot**: um jogador controlado pelo servidor numa `Table`. Atributos: `name` (nome de peixe), `level` (`easy`, `medium`, `hard`), `seat`, `stack`, `status` (`active`, `left`), `joined_at` (para saber qual entrou por último). É uma linha do placar, como um `TablePlayer`.
- **PendingChange**: mudança pedida que vale na próxima mão: `join` (bot entra), `leave` (bot sai, por remoção ou para ceder o lugar), `set_level` (troca de nível).
- **SeatRequest**: uma pessoa que sentou com a mesa cheia e espera o lugar de um bot. Vira um `TablePlayer` comum quando o bot sai.
- **BotView**: o que o bot recebe para decidir. É a mesma visão por lugar que um jogador recebe, sem nada a mais.
- **BuyIn**, **Scoreboard**, **Table** e **TablePlayer**: os da entrega 2. `BuyIn` e `Scoreboard` passam a incluir bots.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Critérios do roadmap (entrega 3):

- [x] Os três níveis jogam mãos completas sem ação inválida em 100 mil mãos simuladas. *(`TestSimValidity` com `BOT_SIM=full`)*
- [x] Em simulação, Difícil termina à frente de Médio, e Médio à frente de Fácil. *(`TestSimRanking` com `BOT_SIM=full`: Difícil +48,7 bb/100 sobre Médio, Médio +65,9 sobre Fácil)*
- [x] Teste prova que o bot recebe a mesma visão de um jogador, e nada além dela. *(`TestBotActsAfterThinkingOnThePlayerView`, `TestViewWithBotsNeverLeaksCards`, `TestLeakWithBots`)*
- [x] Só quem criou a mesa adiciona, troca ou remove bots, e a mudança vale na próxima mão. *(`TestBotCommandsOnlyForTheHost`, `TestSetBotLevel`, `TestRemoveBotDuringHand`, `TestSocketBotCommands`, e2e)*
- [x] Com a mesa cheia, uma pessoa que pede lugar senta na próxima mão no lugar de um bot. *(`seating_test.go`, `TestTablesWithBotsHTTP`, e2e)*
- [x] Mesa sem pessoas aptas pausa e volta quando alguém entra. *(`TestBotsDoNotPlayAlone`, `TestRebuyWakesATableOfBots`)*
- [x] Todo bot aparece com o selo "bot" na mesa, em "Criar mesa", em "Entrar na mesa" e no placar. *(Vitest de `PlayerSeat`, `panels`, `CreateTablePage`, `JoinTablePage`; e2e)*

Decisões desta spec, cada uma com teste automático:

- [x] O bot entra com 100 big blinds e, ao zerar, pega outro stack sozinho, registrado no placar. *(`TestAddBot`, `TestBustedBotBuysInAgain`)*
- [x] Cada bot tem a sua linha no placar, e a soma dos saldos de pessoas e bots é zero, com teste de conservação com muitas mãos, bots e novos stacks. *(`TestScoreboardWithBots`, `TestConservationWithBots`)*
- [x] Com mais de um bot, quem cede o lugar é o último que entrou. *(`TestLastBotInGivesUpItsSeat`, e2e)*
- [x] Nomes de bot não se repetem na mesa, e um apelido igual ao nome de um bot é recusado. *(`TestBotNamesAreUnique`, `TestPersonCannotTakeABotName`)*
- [x] O tempo de 1 a 4 s é testado com relógio e sorteio controlados, sem esperar de verdade. *(`TestBotActsAfterThinkingOnThePlayerView`, com `testing/synctest` e gerador de semente fixa)*
- [x] Bot que não decide a tempo cai na regra do fim do tempo, sem travar a mesa. *(`TestStuckBotTimesOut`)*

Entrega:

- [x] Playwright cobre criar uma mesa com bots e jogar mãos contra eles, e a criadora adicionar, trocar o nível e remover um bot. *(`web/e2e/table-bots.spec.ts`)*
- [ ] CI verde, e a seção "Comandos úteis" do `CLAUDE.md` atualizada com os comandos novos (por exemplo, a simulação entre níveis).

---

## Esclarecimentos

### Sessão 2026-12-22 (no `/specify`)

- P: Com quantas fichas o bot entra? → R: 100 big blinds, como uma pessoa (5.000 nos blinds 25/50, como no design).
- P: O que acontece quando o bot zera? → R: pega outro stack de 100 BB sozinho e joga a próxima mão.
- P: Bots aparecem no placar? → R: sim, cada bot na sua linha com o selo "bot"; a soma continua zero.
- P: Com mais de um bot, qual cede o lugar? → R: o último que entrou.
- P: Mesa cheia com bots: o que a pessoa que chega vê? → R: senta e espera a próxima mão; um bot sai ao fim da mão.
- P: O que conta como pessoa para pausar a mesa? → R: pessoa apta (sentada, com fichas e não "de fora").
- P: O que o lugar vago mostra? → R: para a criadora, "Adicionar bot"/"Pôr bot"; para os outros, "Lugar vago", que copia o convite.
- P: Como os bots se chamam? → R: nomes de peixe do protótipo, sem repetir na mesa.
- Nota: o protótipo troca o nível na hora, mas o roadmap ("Cada mudança vale a partir da próxima mão") já decidiu. A troca vale na próxima mão.

---

## Checklist de Revisão

### Qualidade do conteúdo

- [x] Sem detalhes de implementação (linguagens, frameworks, APIs)
- [x] Focado em valor para o usuário e necessidades de negócio
- [x] Escrito para stakeholders não-técnicos
- [x] Todas as seções obrigatórias preenchidas

### Completude dos requisitos

- [x] Nenhum marcador `[NEEDS CLARIFICATION]` remanescente
- [x] Requisitos são testáveis e não-ambíguos
- [x] Critérios de sucesso são mensuráveis
- [x] Escopo está claramente delimitado
- [x] Dependências e premissas identificadas
- [x] Definição de Pronto preenchida, com critérios objetivos e verificáveis (não vagos)
