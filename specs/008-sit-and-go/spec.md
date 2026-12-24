# Especificação de Feature: Sit & Go

**Branch**: `feat/sit-and-go`
**Criado em**: 2026-12-23
**Status**: Rascunho
**Entrada**: descrição original do usuário: "segue com o /specify da proxima spec: sit-and-go" (texto completo em `docs/roadmap.md`, entrega 7, "Texto para o /specify")

## Contexto

Até aqui o jogo não tem fim: as pessoas sentam, jogam e saem quando querem. O Sit & Go é um torneio de uma mesa, com começo, meio e fim. Cada conta paga a mesma entrada com fichas da carteira, todos começam com as mesmas fichas de torneio, e a soma das entradas vira prêmio. O que as entregas 2 a 6 definem continua valendo na mesa do torneio, menos o que esta spec altera.

Quatro princípios guiam a entrega:

- **O prêmio é a soma das entradas.** Nada é cobrado por fora, criado ou perdido, com empate, cancelamento ou queda do servidor.
- **Três fichas que não se misturam.** A de torneio só existe naquela partida e não vira ficha da carteira. O que volta à carteira é prêmio ou devolução.
- **A partida anda.** Quem se ausenta não trava os outros. Ela só para quando todos os que restam estão ausentes.
- **Desligado até segunda ordem.** Torneio com entrada e prêmio só vai ao ar por decisão registrada.

**Fica fora**: torneio de várias mesas; recompra e fichas extras; taxa sobre a entrada; Sit & Go com fichas da mesa, para convidados ou com bots; Sit & Go criado por jogador ou privado; lista de partidas passadas; liga (entrega 8).

**Depende de**: entregas 2 e 6.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Duda abre "Sit & Go", vê a partida de 1.000 com 6 lugares e 5 ocupados, e toca em "Entrar". A entrada sai da carteira, a mesa enche, e Duda vai para ela com uma contagem de 10 segundos. Todos começam com 1.500 fichas de torneio e os blinds sobem a cada 5 minutos. Um a um, os outros são eliminados. Duda fica em 2º, vê o resultado com o prêmio de 1.800 fichas já na carteira e assiste ao fim ou entra em outra partida.

### Cenários de aceitação

**Lista e fila**

1. **Dado** uma conta aberta, **quando** a pessoa abre "Sit & Go", **então** vê uma partida aberta de cada tipo (500 com 2 lugares, 1.000 com 4, 1.000 com 6 e 5.000 com 6), com entrada, prêmio do 1º, lugares ocupados e total, e a tabela de blinds.
2. **Dado** saldo suficiente, **quando** ela toca em "Entrar", **então** a entrada sai da carteira uma única vez, a lista mostra seu lugar e o botão vira "Sair da fila".
3. **Dado** o toque repetido, dois aparelhos ou a conexão perdida antes da resposta, **quando** o pedido chega de novo, **então** existe uma só cobrança e um só lugar.
4. **Dado** saldo menor que a entrada, **quando** ela vê a partida, **então** não pode entrar e vê quanto falta e quando vem a próxima recarga.
5. **Dado** a pessoa na fila, **quando** toca em "Sair da fila" antes de encher, **então** recebe a entrada inteira de volta, uma única vez, e o lugar fica livre.
6. **Dado** a pessoa na fila ou jogando um Sit & Go, **quando** tenta entrar em outro, **então** é recusada, com o caminho para o atual.
7. **Dado** a pessoa na fila, **quando** nenhum aparelho dela tem o site aberto por 2 min seguidos, **então** sai da fila com devolução. Se voltar antes, continua no lugar.
8. **Dado** uma convidada, **quando** abre "Sit & Go", **então** vê as partidas e o convite para entrar na conta, e o servidor recusa seu pedido de entrar na fila.

**Início**

9. **Dado** uma partida com uma vaga, **quando** ela é preenchida, **então** a saída com devolução acaba, os jogadores são chamados à mesa, a primeira mão começa em 10 s, e uma nova partida vazia do mesmo tipo aparece na lista.
10. **Dado** a pessoa na fila em outra página do site, **quando** a partida enche, **então** vai sozinha para a mesa. Se está sentada em outra mesa, vê um aviso com som e o botão "Ir para o Sit & Go", sem sair de onde está.
11. **Dado** dois pedidos simultâneos pela última vaga, **quando** chegam, **então** um entra e o outro vê que encheu, sem cobrança.

**Partida**

12. **Dado** a partida começando, **quando** sai a primeira mão, **então** todos têm 1.500 fichas de torneio e os blinds são 10/20.
13. **Dado** o fim dos 5 min de um nível no meio de uma mão, **quando** a mão termina, **então** só a próxima usa os blinds novos.
14. **Dado** o nível 200/400 terminado, **quando** passam mais 5 min, **então** os blinds dobram, e assim por diante até o fim.
15. **Dado** a mesa do torneio, **quando** alguém olha para ela, **então** vê os blinds atuais, o próximo nível, quanto falta para ele, quantos restam e os prêmios.
16. **Dado** um jogador que perde todas as fichas, **quando** a mão acaba, **então** é eliminado, sem poder pegar mais fichas.
17. **Dado** só um jogador com fichas, **quando** a mão acaba, **então** ele vence e a partida termina.

**Classificação e prêmio**

18. **Dado** partidas de 2, 3, 4, 5 e 6 jogadores, **quando** terminam, **então** pagam 100% ao 1º (2 ou 3), 65% e 35% (4 ou 5) e 50%, 30% e 20% (6), e a soma é exatamente a das entradas.
19. **Dado** dois eliminados na mesma mão com fichas diferentes no início dela, **quando** ela acaba, **então** quem tinha mais fica à frente.
20. **Dado** dois eliminados na mesma mão com fichas iguais no início dela, restando um jogador numa partida de 6, **quando** ela acaba, **então** os dois ficam em 2º e repartem por igual a soma dos prêmios de 2º e 3º.
21. **Dado** um eliminado em posição premiada, **quando** a mão acaba, **então** o prêmio entra na carteira na hora, uma única vez, sem esperar o fim da partida.

**Ausência**

22. **Dado** um jogador que esgota o tempo em 2 mãos seguidas, **quando** começa a mão seguinte, **então** está "ausente": recebe cartas, paga blinds e, na sua vez, passa ou desiste em 1 s.
23. **Dado** um jogador ausente com fichas, **quando** toca em "Voltar ao jogo", **então** decide de novo a partir da próxima vez dele.
24. **Dado** a partida em andamento, **quando** alguém escolhe "Sair da mesa" e confirma, depois de ler que não há devolução e que as fichas continuam pagando blinds, **então** fica ausente na hora, pode voltar enquanto tiver fichas e só entra em outro Sit & Go depois de eliminado.
25. **Dado** todos os que restam ausentes, **quando** a mão em andamento termina, **então** a partida e o relógio dos blinds param, e seguem quando qualquer um deles volta ao jogo.

**Resultado**

26. **Dado** um jogador eliminado, **quando** a mão acaba e o desfecho foi mostrado, **então** vê sua posição, o prêmio se houver, o pódio e a classificação, com os lugares em disputa como "jogando", que se completam sozinhos.
27. **Dado** um eliminado com a partida em andamento, **quando** toca em "Assistir", **então** vê a mesa sem poder agir e sem receber carta fechada de ninguém.
28. **Dado** a partida terminada, **quando** o vencedor vê o resultado, **então** a tela diz que venceu, com o prêmio já na carteira.
29. **Dado** uma partida já jogada, **quando** a pessoa toca no movimento dela na Carteira, **então** abre o resultado. Quem não jogou não consegue abrir.

**Queda e desligamento**

30. **Dado** uma mão em andamento, **quando** o servidor cai e volta, **então** a mão é anulada, as fichas voltam ao início dela, o relógio dos blinds não contou o tempo parado, e a próxima mão começa 30 s depois da volta.
31. **Dado** o servidor cai no instante de uma entrada, devolução, eliminação ou prêmio, **quando** volta, **então** a operação aconteceu por inteiro ou não aconteceu, e repetir não duplica.
32. **Dado** o Sit & Go desligado, **quando** alguém usa o site, **então** não vê a aba nem as partidas, e o servidor recusa esses pedidos. O resto funciona como antes.
33. **Dado** filas e partidas abertas, **quando** o servidor sobe com o Sit & Go ou as contas desligados, **então** quem estava na fila recebe a entrada de volta, e cada partida em andamento é cancelada, com o prêmio ainda não pago repartido por igual entre os que não foram eliminados.

### Casos de borda

- **Alguém da fila está desconectado há menos de 2 min quando enche**: a partida começa, e valem as regras de tempo e ausência.
- **O servidor reinicia com gente na fila**: a fila e as entradas continuam, e o prazo de 2 min recomeça na volta.
- **O servidor cai durante a contagem de 10 s**: a partida começa 30 s depois da volta, com todos os jogadores.
- **"Sair da fila" chega junto com a última vaga**: vale o que o servidor processar primeiro. Se a partida encheu, a saída é recusada com o motivo.
- **Empate entre lugar premiado e não premiado**: repartem só o prêmio do lugar premiado e ocupam a mesma posição.
- **Eliminados empatados em 2º**: o próximo na classificação é o 4º; não existe 3º.
- **Blind maior que as fichas do jogador**: ele aposta o que tem, com as regras de all-in da entrega 1.
- **Ausente vence um pote ou a partida**: vale normalmente, e o prêmio entra na carteira mesmo sem a pessoa conectada.
- **Dois jogadores, um ausente**: a partida segue até o ausente perder as fichas.
- **Cancelamento depois de prêmio pago**: o prêmio pago não é desfeito; só o restante é repartido.
- **Sair da conta ou sessão vencida na fila ou jogando**: vale como perda de conexão.
- **Apagar a conta ou mudar o apelido na fila ou jogando**: recusado, com o caminho para a partida. Depois de eliminada, a pessoa pode.
- **Conta apagada depois de jogar**: aparece como "Conta apagada" no resultado.
- **Mudança do cardápio, dos blinds ou dos prêmios na configuração**: partidas com alguém na fila ou em andamento seguem com os valores de quando receberam o primeiro jogador.
- **Combinar jogadas com um amigo**: não há como impedir por completo. As fichas não têm valor real.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Ligar e desligar**

- **RF-001**: O sistema DEVE ter uma configuração própria que liga ou desliga o Sit & Go sem nova entrega, desligada por padrão. Ele só funciona com as contas também ligadas.
- **RF-002**: Com ele desligado, a aba, as partidas e os avisos NÃO DEVEM aparecer, e o servidor DEVE recusar esses pedidos. Movimentos antigos continuam na Carteira.
- **RF-003**: Ao subir com o Sit & Go ou as contas desligados, o servidor DEVE devolver as entradas de quem está na fila e cancelar as partidas em andamento. No cancelamento, o prêmio ainda não pago é repartido por igual entre os não eliminados; a sobra vai para quem tem mais fichas de torneio e, no empate, para quem está mais perto à esquerda do dealer.

**Lista e fila**

- **RF-004**: O sistema DEVE manter sempre exatamente uma partida aberta de cada tipo do cardápio. O inicial é: entrada 500 com 2 lugares, 1.000 com 4, 1.000 com 6 e 5.000 com 6.
- **RF-005**: Cada linha DEVE mostrar entrada, prêmio do 1º, lugares ocupados e total, sem apelidos. Com a tela aberta, mudanças DEVEM aparecer em até 5 s, sem recarregar.
- **RF-006**: Só contas DEVEM poder entrar na fila. Convidados e bots são recusados em qualquer pedido.
- **RF-007**: Ocupar um lugar e debitar a entrada DEVEM ser uma operação só, assim como deixar a fila e receber a devolução. Cada uma acontece no máximo uma vez.
- **RF-008**: Uma conta DEVE estar em no máximo um Sit & Go por vez, somando fila e partida, até ser eliminada ou a partida acabar. Isso não limita as outras mesas, nem conta nos limites delas.
- **RF-009**: Quem está na fila DEVE poder sair, com a entrada inteira de volta, até a última vaga ser preenchida.
- **RF-010**: Quem está na fila e fica 2 min seguidos sem nenhuma página do site aberta e conectada, em nenhum aparelho, DEVE sair com devolução.

**Início**

- **RF-011**: Preenchida a última vaga, a partida DEVE ficar definida, sem entradas nem saídas, e a primeira mão começar depois de 10 s, com a contagem visível na mesa.
- **RF-012**: Quem está em qualquer página fora de uma mesa DEVE ser levado à mesa do torneio. Quem está sentado em outra mesa DEVE receber aviso visível, com som (respeitando o som desligado), e o botão "Ir para o Sit & Go".
- **RF-013**: Os lugares DEVEM seguir a ordem de entrada na fila, e o primeiro dealer DEVE ser sorteado pelo servidor.

**Partida**

- **RF-014**: Todos DEVEM começar com 1.500 fichas de torneio. NÃO DEVE existir recompra, fichas extras nem entrada depois do início.
- **RF-015**: Os blinds DEVEM ser 10/20, 15/30, 25/50, 50/100, 75/150, 100/200, 150/300 e 200/400, com 5 min cada, contados a partir da primeira mão. Depois disso, dobram a cada 5 min. O nível de uma mão é o do momento em que ela começa e não muda durante ela.
- **RF-016**: O relógio dos blinds DEVE parar com o servidor fora do ar, na espera depois da volta e na pausa por ausência de todos.
- **RF-017**: Ações, tempo por jogada, reserva, rotação do dealer, pausa entre mãos e reações DEVEM ser os da mesa comum.
- **RF-018**: A mesa DEVE mostrar os blinds atuais, os próximos, o tempo até eles, os jogadores restantes e os prêmios. NÃO DEVE oferecer convite, bots, novo stack, remover jogador ou fechar a mesa, e o servidor DEVE recusar esses pedidos. "Placar" dá lugar à classificação.

**Ausência**

- **RF-019**: Quem esgota o tempo em 2 mãos seguidas, ou escolhe "Sair da mesa", DEVE ficar ausente: continua recebendo cartas e pagando blinds e, na sua vez, passa se puder, senão desiste, em 1 s.
- **RF-020**: Perder a conexão, sozinho, NÃO DEVE deixar o jogador ausente: o tempo normal corre até o limite de RF-019.
- **RF-021**: O ausente com fichas DEVE poder voltar com "Voltar ao jogo", de qualquer aparelho com a conta aberta.
- **RF-022**: Com todos os que restam ausentes, a partida DEVE pausar ao fim da mão, sem prazo, e seguir quando um deles voltar ao jogo.

**Classificação e prêmio**

- **RF-023**: Quem termina uma mão sem fichas DEVE ser eliminado. A posição é o número de jogadores que ficam à frente mais um. Entre eliminados na mesma mão, fica à frente quem começou a mão com mais fichas; com fichas iguais, dividem a posição.
- **RF-024**: O prêmio total DEVE ser a soma das entradas, sem taxa: 2 ou 3 jogadores, 100% ao 1º; 4 ou 5, 65% e 35%; 6, 50%, 30% e 20%.
- **RF-025**: Prêmios DEVEM ser inteiros, arredondados para baixo, com a sobra para o 1º lugar. Empatados repartem por igual a soma dos prêmios das posições que ocupam, e a sobra dessa divisão vai a quem está mais perto à esquerda do dealer.
- **RF-026**: O prêmio DEVE entrar na carteira na hora em que a posição é definida, uma única vez, com a pessoa conectada ou não.

**Resultado e Carteira**

- **RF-027**: Ao ser eliminado ou vencer, depois de ver o desfecho da mão, o jogador DEVE ver o resultado: posição, prêmio, pódio, classificação e, com a partida terminada, quem venceu e com que mão, se ela foi mostrada. A tela DEVE ter textos próprios para campeão, premiado, eliminado sem prêmio, empate e partida cancelada.
- **RF-028**: Com a partida em andamento, o resultado DEVE se atualizar sozinho e oferecer "Assistir" aos eliminados. Quem assiste não age e não recebe carta fechada.
- **RF-029**: A tela DEVE oferecer "Jogar outro", que leva à lista, e "Voltar às mesas".
- **RF-030**: A Carteira DEVE ter os movimentos "Entrada no Sit & Go", "Devolução do Sit & Go" e "Prêmio do Sit & Go". Nas partidas que começaram, eles levam ao resultado, que só quem jogou pode abrir.
- **RF-031**: A Carteira DEVE mostrar como fichas em jogo a entrada de um Sit & Go em que a pessoa está na fila ou não foi eliminada, com o caminho para ele. Fichas de torneio NÃO DEVEM aparecer como fichas da carteira.
- **RF-032**: Mudar o apelido e apagar a conta DEVEM ser recusados a quem está na fila ou numa partida sem ter sido eliminado.

**Falhas e conservação**

- **RF-033**: Fila, partida, fichas, nível e tempo dos blinds, dealer, ausentes, eliminações e prêmios DEVEM sobreviver à queda do servidor, retomando da última mão completa, com 30 s de espera antes da próxima.
- **RF-034**: Durante a partida, a soma das fichas de torneio DEVE ser sempre 1.500 vezes o número de jogadores.
- **RF-035**: Em cada partida, entradas menos devoluções e prêmios DEVE ser igual ao prêmio ainda não pago, e zero ao terminar ou cancelar. A conservação de RF-039 da entrega 6 passa a incluir esse valor.
- **RF-036**: Nenhuma mensagem, erro ou registro novo DEVE conter carta que o destinatário não possa ver, nem saldo de outra pessoa.

**Geral**

- **RF-037**: Cardápio, fichas iniciais, níveis e duração dos blinds, tabela de prêmios, contagem de início, prazo de desconexão na fila, tempo de ação do ausente e espera depois de queda DEVEM ser configuráveis no servidor. A partida usa os valores de quando recebeu o primeiro jogador.
- **RF-038**: As telas DEVEM funcionar no celular e no computador, com textos em pt-BR, nomes acessíveis nos controles e estados de carregando, erro e saldo insuficiente. Elas DEVEM dizer que as fichas são fictícias.

### Entidades-chave

- **Tournament**: uma partida de Sit & Go: `buy_in`, `seats`, `status` (`waiting`, `starting`, `running`, `paused`, `finished`, `cancelled`), `starting_stack`, `blind_levels`, `current_level`, `level_elapsed`, `prize_pool`, `started_at`, `finished_at`. Tem jogadores e, depois de cheia, uma mesa.
- **TournamentPlayer**: uma `Account` numa partida: `seat`, `stack`, `away`, `position`, `prize`, `eliminated_at`.
- **BlindLevel**: um nível: `small_blind`, `big_blind`, `duration`.
- **PayoutTable**: a divisão do prêmio por número de jogadores: `players`, `percentages`.
- **WalletEntry**: a da entrega 6, com os tipos novos `tournament_buy_in`, `tournament_refund` e `tournament_prize`, ligados a um `Tournament`.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Critérios do roadmap (entrega 7):

- [x] Pagar a entrada debita a carteira uma única vez, e sair da fila antes de começar devolve.
- [x] A partida começa sozinha quando enche e não aceita bots nem convidados.
- [x] Os blinds sobem a cada 5 min, na mão seguinte, conforme a tabela.
- [x] Prêmios com 2, 3, 4, 5 e 6 jogadores seguem a tabela e somam exatamente a soma das entradas.
- [x] Jogador ausente continua pagando blinds até ser eliminado ou voltar.
- [x] Eliminações na mesma mão geram a classificação de RF-023, com e sem empate.
- [x] A tela de resultado mostra posição, prêmio e classificação, e o prêmio já está na carteira.
- [x] Derrubar o servidor no meio retoma a partida sem criar nem perder fichas.

Decisões desta spec, cada uma com teste automático:

- [x] Sem nada configurado, o Sit & Go fica desligado, e ligar sem as contas não o ativa.
- [x] Subir desligado devolve as filas e cancela as partidas, repartindo por igual o prêmio não pago, inclusive com um prêmio já pago antes.
- [x] O cardápio tem as quatro partidas, e outra do mesmo tipo abre quando uma enche.
- [x] Pedidos simultâneos de entrar, sair e ocupar a última vaga geram um lançamento cada, sem lugar a mais nem saldo negativo.
- [x] Uma conta não entra em dois Sit & Go ao mesmo tempo, e pode esperar jogando em outra mesa.
- [x] Desconectada por 2 min na fila, a pessoa sai com devolução; antes disso, mantém o lugar.
- [x] A primeira mão começa 10 s depois de encher, com a ida automática à mesa ou o aviso para quem joga em outra.
- [x] Depois de 200/400 os blinds dobram a cada 5 min.
- [x] Ausente age em 1 s, "Sair da mesa" deixa ausente e "Voltar ao jogo" devolve o controle.
- [x] Com todos ausentes, a partida e o relógio param, e seguem quando alguém volta.
- [x] Sobras de prêmio e de empate vão a quem RF-025 define, com a soma exata.
- [x] Quem assiste não recebe carta fechada e não consegue agir.
- [x] O movimento da Carteira abre o resultado para quem jogou e é recusado aos demais.
- [x] Queda do servidor em entrada, devolução, eliminação e prêmio deixa a operação inteira ou nenhuma.
- [x] Teste de conservação com muitas partidas: fichas de torneio constantes e entradas iguais a prêmios mais devoluções.

Entrega:

- [x] Teste de ponta a ponta com duas contas: entram no Sit & Go de 2 lugares, jogam até o fim e conferem resultado e Carteira.
- [x] Sem regressão: os testes das entregas 1 a 6.1 continuam passando.
- [ ] CI verde.

**Condições para ligar em produção** (não impedem o merge):

- [ ] As contas estão ligadas, com as condições da entrega 6 cumpridas.
- [ ] A resposta do advogado registrada em `docs/` cobre torneio com entrada e prêmio em fichas fictícias.

---

## Esclarecimentos

### Sessão 2026-12-23 (no `/specify`)

- P: Quais partidas ficam na lista? → R: lista fixa variada, sempre uma aberta de cada tipo.
- P: Qual o cardápio inicial? → R: 500 com 2 lugares, 1.000 com 4, 1.000 com 6 e 5.000 com 6.
- P: Quem está na fila e perde a conexão? → R: sai após 2 min, com devolução.
- P: Como é a espera? → R: navega livre pelo site; ao encher vai para a mesa, ou recebe aviso se joga em outra.
- P: Quantos ao mesmo tempo? → R: um Sit & Go, somando fila e partida; outras mesas pode.
- P: E se o servidor cair no meio? → R: retoma da última mão completa, com o relógio parado e 30 s de espera.
- P: Empate de fichas na mesma eliminação? → R: dividem lugar e prêmio.
- P: E a sobra da divisão? → R: para o 1º lugar; num empate, para quem está mais perto à esquerda do dealer.
- P: Quanto a mesa espera pelo ausente? → R: após 2 mãos esgotadas, age em 1 s.
- P: Abandonar a partida? → R: pode, e conta como ausente, sem devolução.
- P: Blinds depois de 200/400? → R: dobram a cada 5 min.
- P: Todos os que restam ausentes? → R: pausa até alguém voltar, sem prazo.
- P: O que vê o eliminado? → R: o resultado, com opção de assistir.
- P: Quanto tempo até a primeira mão? → R: 10 s.
- P: Como chega à produção? → R: chave própria, desligada por padrão, que exige as contas.
- P: Desligar com partida em andamento? → R: cancela e reparte por igual o prêmio não pago entre os que ainda jogavam; eliminados sem prêmio não recebem. A fila recebe devolução.
- P: Ver o resultado depois? → R: pelo movimento da Carteira, só quem jogou.
- P: O que é DONE? → R: critérios do roadmap, um teste por decisão, ponta a ponta com duas contas, sem regressão e CI verde.

**Premissas derivadas dessas respostas, não perguntadas**: a convidada vê a lista com o convite para entrar na conta (cenário 8); a lista não mostra apelidos, como em "Mesas abertas" (RF-005); lugares por ordem de entrada e primeiro dealer sorteado (RF-013); a sobra do cancelamento vai para quem tem mais fichas (RF-003); mudar apelido e apagar a conta são recusados durante a fila e a partida, como na mesa "Só contas" (RF-032); a configuração não muda partidas já iniciadas ou com fila (RF-037).

**Consequência aceita**: como a pausa não tem prazo, uma partida abandonada por todos mantém o prêmio não pago guardado até alguém voltar ou o Sit & Go ser desligado.

**Divergência do design**: o prêmio do 1º nas partidas de 4 lugares é 65%, não 50%. A spec vale.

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
