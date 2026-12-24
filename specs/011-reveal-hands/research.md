# Pesquisa: Revelar as mãos no fim

## H1. Onde fica a decisão de revelar

- **Decisão**: o motor ganha `Hand.DealtHands()`, que devolve `nil` até a mão terminar. A mesa chama só se `revealHands` estiver ligado.
- **Justificativa**: `Hand.View` continua igual, então os bots (RF-013) e as mesas sem a opção (RF-015) não mudam. A trava do "só depois do fim" fica no motor, no ponto mais interno.
- **Alternativas**: uma opção em `HandConfig` que muda `View` e `HandResult.Shown`. Mudaria também a pausa, o aviso do resultado e a mão vencedora do Sit & Go, que leem `Shown`.

## H2. Campo próprio, com todas as mãos

- **Decisão**: `result.revealed`, com a mão de todos que receberam cartas, inclusive as do showdown, e o apelido de cada um.
- **Justificativa**: `seats` não serve, porque quem sai perde o lugar no fim da mão e outra pessoa pode sentar nele durante a pausa. O apelido vem junto pela mesma razão. Repetir as mãos do showdown deixa o front com uma fonte só.
- **Alternativas**: só as mãos que faltam; o front teria de juntar as duas listas e adivinhar nomes.

## H3. Nome da mão

- **Decisão**: o servidor avalia com `eval.Evaluate` quando a mesa tem 3 cartas ou mais; antes disso, `rank` é nulo.
- **Justificativa**: a spec pede o nome só a partir do flop (RF-008).

## H4. Pausa

- **Decisão**: quando todos desistem e a opção está ligada, vale `SHOWDOWN_PAUSE`.
- **Justificativa**: RF-011. Nenhuma configuração nova.

## H5. Quando as cartas abrem na tela

- **Decisão**: as mãos do showdown abrem como hoje. As que faltam viram no quadro que mostra o resultado, depois da última carta da mesa.
- **Justificativa**: RF-010. O quadro já existe, então a cena não fica mais longa e continua cabendo na pausa.

## H6. Espaço na mesa

- **Decisão**: o nome da mão fica numa etiqueta fora das cartas, no lugar da etiqueta da última ação: acima da placa no computador; no celular, acima das cartas nos três lugares de cima e abaixo da placa nos dois de baixo, para não cobrir as cartas da mesa. Na própria mão do jogador, fica na barra dele.
- **Justificativa**: no celular as cartas abertas ficam logo acima da placa, e a etiqueta "Desistiu" as cobriria. Ela passa a fazer parte da etiqueta nova, o que também distingue quem desistiu sem depender da cor (RF-009).

## H7. Convite e criação

- **Decisão**: `revealHands` no pedido de criar, no convite e no estado da mesa. O servidor recusa com `reveal_not_allowed` em mesa pública ou da carteira, e o banco tem a mesma regra.
- **Justificativa**: RF-002. Mesas de torneio são criadas por outro caminho, que não tem a opção.

## Telas do design

Cobre `create-table`, `join-table` e `table`. O design não tem a opção, os avisos nem as mãos de quem desistiu; a spec vence.
