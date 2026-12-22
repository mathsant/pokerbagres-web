# Entrega 1: motor de poker

Tipo `feat`, slug `poker-engine`.

## Objetivo

Motor de Texas Hold'em No-Limit que conduz uma mão do início ao acerto do pote. É a base de mesas, bots, Sit & Go e liga. Não inclui rede, banco, relógio, interface nem decisão de bots.

## Regras

**Participantes**
- De 2 a 9 jogadores com fichas, em lugares fixos que podem ter vazios entre eles.
- O lugar do dealer é informado por quem inicia a mão.

**Blinds e ordem**
- Com 3 ou mais: small blind é o próximo à esquerda do dealer, e big blind o seguinte.
- Com 2: o dealer paga o small blind, age primeiro antes do flop e por último depois.
- Quem não tem fichas para o blind completo entra all-in com o que tem. O valor a pagar pelos outros continua sendo o big blind cheio.
- O big blind pode aumentar quando todos só pagaram.

**Ações**
- Desistir, passar, pagar, apostar, aumentar e all-in.
- Aposta mínima: um big blind. Aumento mínimo: igual ao último aumento da rodada.
- All-in menor que o aumento mínimo é permitido, mas não reabre o aumento para quem já agiu.
- O motor informa as ações permitidas a quem está na vez, com o valor a pagar e os limites do aumento.
- Ação inválida é recusada com motivo e não altera nada.

**Rodadas**
- Antes do flop, flop com 3 cartas, turn e river, com uma carta queimada antes de cada uma.
- Se resta um jogador, a mão termina na hora, sem mostrar cartas.
- Se no máximo um jogador ainda pode apostar, as cartas que faltam são abertas sem novas apostas.

**Acerto**
- A parte da maior aposta que ninguém pagou volta para quem apostou.
- Potes separados por nível de contribuição. Quem desistiu contribui, mas não disputa.
- Empate divide o pote. Fichas que sobram vão, uma a uma, aos vencedores a partir da esquerda do dealer.
- Melhor combinação de 5 entre 7 cartas. Ás vale como 1 na sequência A-2-3-4-5. Naipes não desempatam.
- O resultado traz cada pote, seus vencedores, o valor recebido, a categoria da mão e as 5 cartas usadas.

**Visão do jogador**
- O motor monta a visão de um lugar específico: suas cartas, as da mesa e o que é público. Carta alheia só aparece no showdown, e nunca a de quem desistiu.

**Repetição**
- O mesmo baralho e as mesmas ações produzem sempre o mesmo resultado.

## Exemplos que precisam passar

| Situação | Resultado |
|---|---|
| Stacks 100, 300 e 1.000, todos all-in. O de 100 tem a melhor mão, e o de 300 a segunda | 300, 400 e 700 |
| Dois jogadores, dealer no lugar 0 | Lugar 0 paga o small e age primeiro antes do flop; depois do flop age por último |
| Blinds 25/50. A aumenta para 200, B paga, C vai all-in com 230 | A pode pagar 30 ou desistir, mas não aumentar |
| K♠ 7♥ com mesa K♦ 7♣ 2♠ J♥ 4♠ | Dois pares, reis e setes |
| A♠ 2♦ 3♠ 4♠ 5♥ K♦ K♣ | Sequência até o 5, não par de reis |
| Dois vencedores para um pote de 101 | 51 para o primeiro à esquerda do dealer e 50 para o outro |

## Definição de pronto

- [ ] Todos os exemplos acima são testes automáticos.
- [ ] 100 mil mãos aleatórias, de 2 a 9 jogadores e stacks variados, terminam sem travar, sem stack negativo e com a soma de fichas igual à inicial.
- [ ] Um teste prova que a visão de um jogador não contém carta alheia antes do showdown.
- [ ] Ação inválida não altera o estado, com teste para cada tipo.
- [ ] O pacote não importa rede, banco, relógio nem log.

## Fora desta entrega

Tempo por jogada, entrada e saída de jogadores entre mãos, rotação do dealer, blinds que sobem, bots e gravação em banco.
