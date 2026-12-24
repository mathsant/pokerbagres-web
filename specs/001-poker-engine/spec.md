# Especificação de Feature: Motor de poker

**Branch**: `feat/poker-engine`
**Criado em**: 2026-12-22
**Status**: Rascunho
**Entrada**: descrição original do usuário: "poker-engine — primeira entrega, descrita em docs/brief/spec-001-poker-engine.md"

## Fluxo de execução (para o agente que preenche este documento)

1. Extraia o conceito principal da descrição do usuário.
2. Identifique atores, ações, dados e restrições envolvidos.
3. Para cada ambiguidade, pare e pergunte ao usuário. Use `[NEEDS CLARIFICATION: pergunta específica]` só se ele pedir para decidir depois.
4. Preencha as seções de Cenários de Usuário e Testes.
5. Gere Requisitos Funcionais — cada um deve ser testável.
6. Identifique Entidades-Chave, se o recurso envolve dados.
7. Pergunte ao usuário qual é a Definição de Pronto (DoD) — quais pontos são primordiais para isto estar DONE — e preencha essa seção com a resposta.
8. Rode o "Checklist de Revisão" abaixo antes de considerar a spec pronta.

**IMPORTANTE**: esta especificação descreve O QUÊ os usuários precisam e POR QUÊ. Evite detalhes de implementação (stack, APIs, estrutura de código) — isso é papel do `/plan`.

---

## Contexto

Motor de Texas Hold'em No-Limit que conduz **uma mão** do início ao acerto do pote, para 2 a 9 jogadores. É a base de todas as formas de jogo do site (mesa entre amigos, bots, Sit & Go e liga), por isso precisa estar certo antes de qualquer tela.

Por quê:
- um pote dividido errado uma única vez acaba com a confiança no jogo, e all-in e potes laterais são onde isso costuma acontecer;
- cada mão precisa poder ser repetida igual a partir do mesmo baralho e das mesmas ações, para que qualquer erro possa ser reproduzido;
- o motor monta o que cada jogador pode ver, porque carta escondida que sai do servidor deixa de ser escondida.

Os atores são quem conduz a mesa (o serviço que inicia a mão e repassa ações; nesta entrega, os testes) e os jogadores sentados, identificados pelo lugar (`seat`).

**Fora desta entrega**: tempo por jogada, entrada e saída de jogadores entre mãos, rotação do dealer, blinds que sobem, antes, bots, gravação em banco, rede e tela.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Quem conduz a mesa inicia uma mão informando os lugares ocupados com suas fichas, o lugar do dealer, os blinds e o baralho já embaralhado. O motor cobra os blinds, distribui as cartas e indica de quem é a vez e o que essa pessoa pode fazer. Cada ação recebida é aplicada ou recusada com motivo. A mão avança pelas rodadas até restar um jogador ou chegar ao showdown, e termina com o acerto de cada pote. A qualquer momento, o motor monta a visão de um lugar específico, com só o que aquele jogador pode ver.

### Cenários de aceitação

Exemplos do brief, que viram testes automáticos:

1. **Dado** três jogadores com 100, 300 e 1.000 fichas, todos all-in, o de 100 com a melhor mão e o de 300 com a segunda, **quando** a mão termina, **então** as pilhas finais são 300, 400 e 700.
2. **Dado** dois jogadores com o dealer no lugar 0, **quando** a mão começa, **então** o lugar 0 paga o small blind e age primeiro antes do flop; **e** em cada rodada depois do flop age por último.
3. **Dado** blinds 25/50, **quando** A aumenta para 200, B paga e C vai all-in com 230, **então** as ações permitidas a A são pagar 30 ou desistir, sem aumentar.
4. **Dado** K♠ 7♥ com a mesa K♦ 7♣ 2♠ J♥ 4♠, **quando** a mão é avaliada, **então** o resultado é dois pares, reis e setes.
5. **Dado** as cartas A♠ 2♦ 3♠ 4♠ 5♥ K♦ K♣, **quando** a mão é avaliada, **então** o resultado é sequência até o 5, não par de reis.
6. **Dado** dois vencedores empatados num pote de 101, **quando** o pote é dividido, **então** o primeiro à esquerda do dealer recebe 51 e o outro 50.

Demais cenários:

7. **Dado** uma mão em andamento, **quando** todos menos um desistem, **então** a mão termina na hora, o restante leva o pote e nenhuma carta é revelada.
8. **Dado** uma aposta que ninguém pagou por inteiro, **quando** a rodada fecha, **então** a parte não paga volta para quem apostou.
9. **Dado** que no máximo um jogador ainda pode apostar, **quando** a rodada fecha, **então** as cartas de quem disputa o pote ficam visíveis a todos e as cartas comunitárias que faltam são abertas sem novas apostas.
10. **Dado** que todos só pagaram o big blind antes do flop, **quando** chega a vez do big blind, **então** ele pode passar ou aumentar.
11. **Dado** um jogador com menos fichas que o blind, **quando** a mão começa, **então** ele entra all-in com o que tem, e o valor a pagar pelos outros continua sendo o big blind cheio.
12. **Dado** uma ação inválida de qualquer tipo, **quando** ela é enviada, **então** é recusada com motivo e o estado da mão fica idêntico ao de antes.
13. **Dado** a visão de um lugar em qualquer fase antes do showdown, **quando** ela é montada, **então** contém as cartas desse lugar e as comunitárias abertas, e nenhuma carta de outro jogador.
14. **Dado** o mesmo baralho e a mesma sequência de ações, **quando** a mão é jogada duas vezes, **então** os estados, visões e resultados são idênticos.

### Casos de borda

- Lugares vazios entre os ocupados: blinds e ordem pulam os vazios e quem não está na mão.
- Dealer informado num lugar vazio ou de jogador sem fichas: a mão é recusada.
- Menos de 2 ou mais de 9 jogadores com fichas, ou baralho que não tem as 52 cartas distintas: a mão é recusada.
- Heads-up em que o small blind (dealer) não cobre o blind: entra all-in com o que tem.
- All-in menor que o aumento mínimo seguido de outros all-in: só um aumento completo reabre a ação para quem já agiu.
- Várias camadas de pote com desistentes que contribuíram: o desistente conta no tamanho do pote, mas nunca vence.
- Empate entre três ou mais vencedores com fichas sobrando: uma ficha por vez, a partir do primeiro vencedor à esquerda do dealer.
- Empate exato de combinação com naipes diferentes: divide, naipe não desempata.
- Mão em que todos vão all-in já nos blinds: nenhuma rodada de apostas, todas as cartas abertas.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Início da mão**

- **RF-001**: O motor DEVE iniciar uma mão a partir de: lugares ocupados com suas fichas (2 a 9 jogadores com fichas, lugares fixos que podem ter vazios entre eles), lugar do dealer, valores de small e big blind e baralho ordenado recebido de quem inicia a mão.
- **RF-002**: O motor DEVE recusar o início, com motivo, quando o número de jogadores com fichas estiver fora de 2 a 9, quando o dealer não for um lugar ocupado por jogador com fichas, quando os blinds forem inválidos (não positivos ou small maior que big) ou quando o baralho não tiver exatamente as 52 cartas distintas.
- **RF-003**: Com 3 ou mais jogadores, o small blind DEVE ser o próximo jogador à esquerda do dealer e o big blind o seguinte, pulando lugares vazios.
- **RF-004**: Com 2 jogadores, o dealer DEVE pagar o small blind, agir primeiro antes do flop e por último nas rodadas seguintes.
- **RF-005**: Quem não tem fichas para o blind completo DEVE entrar all-in com o que tem; o valor a pagar pelos outros continua sendo o big blind cheio.
- **RF-006**: O motor DEVE distribuir duas cartas a cada jogador na ordem do baralho recebido, sem qualquer embaralhamento próprio.

**Ações**

- **RF-007**: O motor DEVE aceitar as ações desistir (`fold`), passar (`check`), pagar (`call`), apostar (`bet`), aumentar (`raise`) e all-in (`all_in`), só de quem está na vez.
- **RF-008**: A aposta mínima DEVE ser um big blind; o aumento mínimo DEVE ser igual ao último aumento completo da rodada (antes do flop, o big blind). Apostar ou aumentar o valor total da pilha equivale a all-in.
- **RF-009**: All-in menor que o aumento mínimo DEVE ser permitido, mas NÃO reabre o direito de aumentar para quem já agiu na rodada; esses só podem pagar ou desistir.
- **RF-010**: O big blind DEVE poder aumentar (ou passar) quando todos só pagaram antes do flop.
- **RF-011**: O motor DEVE informar a quem está na vez as ações permitidas, com o valor a pagar e os limites mínimo e máximo de aposta ou aumento.
- **RF-012**: Ação inválida (fora da vez, de quem desistiu ou está all-in, tipo não permitido no momento, valor abaixo do mínimo ou acima da pilha, ação após o fim da mão) DEVE ser recusada com um motivo identificável por tipo, e NÃO DEVE alterar nada no estado.

**Rodadas**

- **RF-013**: A mão DEVE seguir as rodadas antes do flop (`preflop`), flop com 3 cartas, turn e river, queimando uma carta antes de abrir cada uma.
- **RF-014**: Uma rodada DEVE fechar quando todos os jogadores que ainda podem apostar agiram e igualaram a maior aposta, ou estão all-in.
- **RF-015**: Se resta um só jogador na mão, ela DEVE terminar na hora: ele leva o pote e nenhuma carta é revelada. (Exceção: mesa com "Revelar as mãos no fim", `specs/011-reveal-hands`.)
- **RF-016**: Se no máximo um jogador ainda pode apostar e há disputa, as cartas de todos que disputam DEVEM ficar visíveis a todos e as cartas comunitárias que faltam DEVEM ser abertas sem novas apostas.

**Acerto**

- **RF-017**: A parte da maior aposta que ninguém pagou DEVE voltar para quem apostou.
- **RF-018**: O motor DEVE separar potes por nível de contribuição (pote principal e laterais). Quem desistiu contribui, mas não disputa.
- **RF-019**: No showdown, as cartas de todos os jogadores que chegaram até ele DEVEM ser reveladas; as de quem desistiu, nunca. (Mesma exceção do RF-015.)
- **RF-020**: A mão de cada jogador DEVE ser a melhor combinação de 5 entre suas 7 cartas, com as categorias padrão do Texas Hold'em. Ás vale 1 na sequência A-2-3-4-5. Naipes não desempatam.
- **RF-021**: Empate DEVE dividir o pote em partes iguais; as fichas que sobram vão, uma a uma, aos vencedores a partir do primeiro à esquerda do dealer.
- **RF-022**: O resultado DEVE trazer cada pote com seu valor, seus vencedores, o valor que cada um recebeu, a categoria da mão e as 5 cartas usadas.
- **RF-023**: A soma das fichas de todos os jogadores ao fim da mão DEVE ser igual à soma no início, e nenhuma pilha pode ficar negativa, em qualquer mão.

**Visão do jogador**

- **RF-024**: O motor DEVE montar a visão de um lugar específico com: as próprias cartas, as cartas comunitárias abertas, a fase da mão, o dealer e os blinds, cada jogador (lugar, pilha, aposta na rodada, se está na mão, se está all-in, última ação), o pote, de quem é a vez, as ações permitidas se for a vez desse lugar, o nome da própria melhor mão atual e o histórico público de ações da mão.
- **RF-025**: A visão NÃO DEVE conter carta de outro jogador, exceto as reveladas pelo RF-016 ou pelo RF-019. Carta de quem desistiu nunca aparece. (Mesma exceção do RF-015, só depois do fim da mão.)
- **RF-026**: Ao fim da mão, a visão DEVE incluir o resultado (RF-022).

**Repetição e isolamento**

- **RF-027**: O mesmo baralho e a mesma sequência de ações DEVEM produzir sempre os mesmos estados, visões e resultado.
- **RF-028**: O motor NÃO DEVE depender de rede, banco, relógio, acaso próprio nem registro de log.

### Entidades-chave *(se a feature envolve dados)*

- **Card**: uma carta, com valor (`rank`, 2 a A) e naipe (`suit`).
- **Deck**: as 52 cartas na ordem em que serão usadas, recebidas de fora.
- **Seat**: lugar fixo na mesa (índice), vazio ou com um jogador.
- **Player**: jogador num lugar, com pilha (`stack`), cartas próprias (`hole_cards`), aposta na rodada, total contribuído na mão, se desistiu, se está all-in e última ação.
- **Hand**: uma mão em andamento: jogadores, dealer, blinds, fase (`street`: `preflop`, `flop`, `turn`, `river`, `showdown`, `finished`), cartas comunitárias (`board`), vez, maior aposta, último aumento, histórico de ações.
- **Action**: pedido de um lugar, com tipo (`fold`, `check`, `call`, `bet`, `raise`, `all_in`) e valor quando houver.
- **LegalActions**: o que o jogador na vez pode fazer: tipos permitidos, valor a pagar, mínimo e máximo de aposta ou aumento.
- **Pot**: valor e lugares que o disputam.
- **HandRank**: categoria da mão (`high_card` a `straight_flush`), as 5 cartas usadas e os critérios de desempate.
- **HandResult**: por pote, os vencedores, o valor recebido por cada um, a categoria e as 5 cartas.
- **PlayerView**: o que um lugar específico pode ver da mão (RF-024 a RF-026).

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

- [x] Todos os exemplos do brief (cenários 1 a 6) são testes automáticos que passam.
- [x] 100 mil mãos aleatórias, de 2 a 9 jogadores e pilhas variadas, terminam sem travar, sem pilha negativa e com a soma de fichas igual à inicial.
- [x] Um teste percorre todas as fases da mão e prova que a visão de um jogador não contém carta alheia antes do showdown (exceto o caso do RF-016) nem carta de quem desistiu.
- [x] Cada tipo de ação inválida tem um teste que prova que ela é recusada com motivo e não altera o estado.
- [x] Um teste automático falha se o motor depender de rede, banco, relógio ou log.
- [x] Uma amostra de 1.000 mãos aleatórias, com o mesmo baralho e as mesmas ações, dá o mesmo resultado no motor e em `docs/brief/reference/engine.js`.
- [x] Um teste joga a mesma mão duas vezes, com o mesmo baralho e as mesmas ações, e prova que estados, visões e resultado são idênticos.
- [ ] CI no GitHub Actions roda os testes (com detector de corrida) e o lint em todo push e pull request, e está verde na branch da entrega.

---

## Esclarecimentos

*Preenchido pelo comando `/clarify`. Cada rodada adiciona uma subseção com data.*

### Sessão 2026-12-22 (`/specify`)

- P: No showdown, quem mostra as cartas? → R: todos que chegam ao showdown mostram; não há opção de esconder (RF-019).
- P: Com todos all-in, as cartas aparecem antes de abrir a mesa? → R: sim, ficam visíveis assim que as apostas travam (RF-016).
- P: O dealer pode ser um lugar vazio ("dealer morto")? → R: não; a mão é recusada se o dealer não for jogador com fichas (RF-002).
- P: A visão traz nome da própria mão, última ação de cada jogador e histórico? → R: sim, tudo, para a entrega 2 não precisar mexer no motor (RF-024).
- P: O que mais é primordial para o DONE? → R: conferência com `engine.js`, CI verde e teste de repetição, além dos 5 itens do brief.

---

## Checklist de Revisão

*Gate automatizado verificado pelo `/specify` e revisado por `/clarify` antes do `/plan`.*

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
