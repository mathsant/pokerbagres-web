# Pesquisa: Sit & Go

Decisões tomadas sem perguntas, a pedido do usuário, a partir da spec e das entregas 2 a 6.

## T1. A partida é uma mesa em modo torneio

**Decisão**: `internal/table` ganha um estado opcional de torneio. A fila e os cancelamentos ficam em `internal/tournament/lobby`, e as regras puras em `internal/tournament`.
**Justificativa**: relógio, reconexão, visão por jogador e gravação já existem e estão testados.
**Dependências**: `table` importa `tournament` (puro); `lobby` importa os dois. Sem ciclo.
**Alternativa**: outra goroutine só de torneio. Repetiria quase tudo da mesa.

## T2. `tournaments` guarda os valores com que a partida foi aberta

**Decisão**: a estrutura (fichas, níveis, prêmios, prazos) é gravada em JSON quando entra o primeiro jogador.
**Justificativa**: RF-037. Uma mudança de configuração não altera partida com gente.
**Cardápio mudou**: partida vazia fora do cardápio é cancelada ao subir; com gente, segue na lista até encher ou esvaziar.

## T3. Entrar, sair e encher são transações

**Decisão**: trava a conta, depois a partida; grava o lugar e o lançamento juntos. Quem ocupa a última vaga cria a mesa e a próxima partida do tipo na mesma transação.
**Idempotência**: cada inscrição tem um id, usado em `tournament:buy_in:<id>`, `tournament:refund:<id>` e `tournament:prize:<id>`. Repetir "Entrar" já inscrito responde o estado atual, sem cobrar.
**Uma por conta**: índice único parcial das inscrições sem fim.

## T4. O lugar do torneio não usa `table_players.account_id`

**Decisão**: a coluna fica nula, e a ligação com a conta está em `tournament_players`.
**Justificativa**: o índice único de `account_id` garante uma mesa "Só contas" por conta, e a spec permite estar nela e num Sit & Go. A Carteira e o limite das mesas continuam certos sem mudança.
**Cuidado**: apagar a conta também anonimiza as linhas dessas mesas.

## T5. O prêmio é lançado na gravação do fim da mão

**Decisão**: eliminação, posição e prêmio vão na mesma transação de `SaveBetweenHands`. Sem resposta do banco, a mesa repete a gravação e não começa outra mão, como na "Só contas".

## T6. O relógio dos blinds soma só o tempo jogado

**Decisão**: a mesa guarda o tempo acumulado, gravado ao fim de cada mão, e o instante em que voltou a contar. O nível de uma mão é calculado no começo dela.
**Efeito**: numa queda, o relógio volta ao da última mão completa, junto com as fichas.

## T7. Ausente é o "de fora" que continua jogando

**Decisão**: reusa `sitting_out`. No torneio ele recebe cartas, e a vez dele dura 1 s.
**Detalhe**: a folga para ver cartas novas (`DEAL_GRACE`) vem antes desse 1 s, como em toda vez de pessoa ou bot; sem ela a animação ficaria para trás.

## T8. Eliminado continua no lugar

**Decisão**: o lugar mostra "Eliminado" até o fim, e a conexão recebe a visão de espectador. É assim que "Assistir" funciona, só para quem jogou.

## T9. Presença e aviso por `/ws/me`

**Decisão**: com o Sit & Go ligado, cada página com conta aberta mantém um WebSocket. Ele recebe a situação da pessoa (nenhuma, fila ou partida) a cada mudança. Sem nenhum por 2 min, a pessoa sai da fila.
**Alternativa**: perguntar por HTTP. Navegadores seguram os timers de abas escondidas em até 1 min, e a primeira mão começa em 10 s.
**Quem navega**: a página vai para a mesa quando vê a fila virar partida. Ao abrir o site com a partida já em andamento, só mostra o caminho.

## T10. Cancelar ao subir desligado

**Decisão**: antes de carregar as mesas, cada partida aberta é encerrada numa transação própria. O que falta pagar é dividido pelos não eliminados com o lançamento de devolução.

## T11. O resultado usa o código da mesa

**Decisão**: `/sit-and-go/:code`. O código já é difícil de adivinhar, e o servidor só responde a quem jogou. A mão vencedora é gravada só se foi mostrada.

## Telas cobertas e divergências

- `sit-and-go.md`, `sit-and-go-result.md`, `table.md`, `wallet.md`.
- O 1º lugar leva 65% nas partidas de 4 e 5, não 50%.
- Não estão no design: saldo insuficiente, erro, convidada, barra do torneio na mesa, ausente, pausa, contagem, assistir, empate, campeão, sem prêmio e cancelada.
- O pódio mostra só as posições premiadas; empatados aparecem no mesmo degrau.
