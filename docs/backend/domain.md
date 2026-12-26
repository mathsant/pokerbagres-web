# Domínio do back-end

As regras de cada parte do jogo e onde elas estão no código. Os valores citados são os padrões; quase todos mudam por [variável de ambiente](configuration.md).

## Motor (`internal/poker`)

Joga **uma mão** de Texas Hold'em No-Limit, de 2 a 9 jogadores. Não sabe o que é mesa, pessoa ou tempo.

```go
h, err := poker.NewHand(poker.HandConfig{Stacks: stacks, Dealer: 0, SmallBlind: 25, BigBlind: 50, Deck: deck})
legal, ok := h.Legal()                                        // o que a pessoa da vez pode fazer
err = h.Apply(seat, poker.Action{Type: poker.Raise, Amount: 200})
v := h.View(seat)                                             // só o que aquele lugar pode ver
r, done := h.Result()                                         // potes, vencedores e fichas finais
```

- **Lugares vazios** são pilhas com zero fichas.
- **`Apply` é atômico**: com erro, nada muda. Erros: `ErrNotYourTurn`, `ErrActionNotAllowed`, `ErrAmountTooLow`, `ErrAmountTooHigh` e `ErrHandFinished`.
- **Valores são totais.** Aumentar com `Amount` 200 é "aumentar **para** 200" na rodada, não "mais 200".
- **Ações**: `fold`, `check`, `call`, `bet`, `raise` e `all_in`.
- **Rodadas**: `preflop`, `flop`, `turn`, `river` e `finished`. Uma carta é queimada antes de cada uma.
- **Dois jogadores**: o dealer paga o small blind e age primeiro antes do flop.
- **Aposta sem resposta** volta para quem apostou e aparece como `refund`.
- **Potes paralelos** são formados pelas contribuições. Cada um tem os seus elegíveis e vencedores.
- **All-in de todos**: as cartas são expostas e o board sai até o fim.
- **Cartas** usam a forma curta: valor e naipe, como `As`, `Td` e `7c`.

A avaliação (`eval`) devolve a categoria, os valores que desempatam e as cinco cartas. Categorias, da menor para a maior: `high_card`, `one_pair`, `two_pair`, `three_of_a_kind`, `straight`, `flush`, `full_house`, `four_of_a_kind` e `straight_flush`. O royal flush é um `straight_flush` até o ás.

O embaralhamento é da mesa: `CryptoShuffle`, com `crypto/rand`.

## Mesa (`internal/table`)

### Tipos

| | Privada | Pública | De carteira | Torneio |
|---|---|---|---|---|
| Quem entra | Quem tem o link | Qualquer pessoa | Só contas | Quem veio da fila ou confirmou a partida |
| Fichas | Da mesa | Da mesa ou da carteira | Da carteira | Do torneio |
| Bots | Sim | Sim, com fichas da mesa | Não | Não |
| Quem criou pode remover e fechar | Sim | Não | Só se for privada | Não |
| Fecha sozinha | 30 min sem ninguém conectado | 5 min sem ninguém presente | Como a privada ou a pública | No fim da partida |

`ChipKind` diz de quem são as fichas: `table`, `wallet` ou `tournament`. Uma mesa nunca muda de tipo.

O código do convite tem 8 caracteres do alfabeto Crockford, sem I, L, O e U. Minúsculas e hífens são aceitos.

### Fases

```mermaid
stateDiagram-v2
  [*] --> waiting
  waiting --> playing: dois podem jogar, um deles pessoa
  playing --> showdown_pause: a mão acabou
  showdown_pause --> waiting: passou a pausa
  waiting --> closed
  playing --> closed
  showdown_pause --> closed
```

A pausa depois da mão é de 3 s quando todos desistiram e de 7,5 s no showdown, com mais 2,5 s por rodada que saiu de uma vez depois de um all-in. Com as mãos reveladas, vale sempre a pausa do showdown.

### Situação de cada pessoa

| Situação | Significado |
|---|---|
| `active` | Joga a próxima mão |
| `sitting_out` | Está de fora: o tempo acabou em 2 mãos seguidas |
| `busted` | Sem fichas; pode pegar mais |
| `waiting` | Sem lugar ainda, na espera pelo lugar de um bot |
| `left` | Saiu |
| `removed` | Foi removida e não pode voltar |

Quem sai durante uma mão desiste quando chegar a sua vez, e o lugar fica livre no fim dela.

### Relógio

1. **Carência**, 2,5 s: só depois de cartas novas, para dar tempo de vê-las. Já se pode agir.
2. **Vez**, 20 s.
3. **Reserva**, 30 s por pessoa e por mão.

Ao acabar tudo, a mesa passa se for possível e, se não, desiste pela pessoa.

### Lançamentos

Cada entrada e saída de fichas é um lançamento `buy_in` ou `cash_out`. A soma das entradas menos a das saídas é igual às fichas nos lugares. O placar sai daí: entradas, pilha e saldo de cada pessoa.

### Quem criou

Na mesa privada, quem criou pode adicionar e tirar bots, remover pessoas e fechar a mesa, mesmo depois de sair do lugar.

Na pública, quem está sentado há mais tempo cuida dos bots e ninguém remove nem fecha. Se essa pessoa sair, o papel passa para a próxima.

### Mesas públicas

- A lista mostra só mesas com alguém sentado e conectado: primeiro as que têm lugar, depois as com mais gente, depois as mais novas.
- Cada pessoa ocupa lugar em uma só. O navegador e a conta contam como a mesma pessoa.
- Limites: 1 mesa aberta por pessoa e 5 por endereço.
- Quem fica ausente por 5 min perde o lugar. Ausente é estar desconectado, de fora ou sem fichas.
- Nome da mesa e apelidos passam por um filtro de termos. Ele ignora acentos, letras repetidas, números no lugar de letras e palavras soletradas, e só compara palavras inteiras.

### Mesas de carteira

- A entrada vai de 40 a 100 big blinds e sai da carteira na mesma transação que dá o lugar.
- Quem volta em até 30 min traz pelo menos a pilha com que saiu. Assim, ninguém guarda o lucro e recomeça com pouco.
- Fechar espera o fim da mão, para não anular um pote que alguém está ganhando ou perdendo.
- Quem é removido durante uma mão joga ela até o fim.
- Na privada, a ausência tira o lugar depois de 30 min.

### Revelar as mãos

Escolha feita ao criar, só em mesa privada com fichas da mesa. No fim de cada mão, `revealed` traz as cartas de todos que as receberam, mesmo de quem desistiu ou já saiu. Durante a mão, nada muda.

### Sem reentrada

Escolha feita ao criar, em mesa privada, pública ou de carteira: a mesa joga uma partida só, como um campeonato. O código está em `internal/table/match.go`, e o relógio dos blinds, que o Sit & Go também usa, em `blindsclock.go`.

- **Antes do início**, senta-se e sai-se como em qualquer mesa. Todos levam 100 big blinds, também na de carteira.
- **Início**: quem cuida da mesa começa, com ao menos 2 jogadores, um deles pessoa. A pública começa sozinha 10 s depois de encher.
- **Depois do início** ninguém entra, pega mais fichas ou adiciona bot.
- **Blinds** sobem a cada 5 min, entre as mãos. O relógio para enquanto a partida está pausada.
- **Quem fica sem fichas**, sai ou é removido está eliminado, com uma posição, e pode assistir. A pilha de quem sai deixa o jogo; na mesa de carteira, volta à carteira.
- **Na mesma mão**, quem saiu com fichas fica à frente de quem zerou. Entre os que saíram vale a pilha final; entre os que zeraram, as fichas no início da mão. Iguais dividem a posição.
- **Ausentes** continuam pagando blinds, com 1 s por vez. Se todas as pessoas que restam estiverem ausentes, a partida pausa.
- **Fim**: vence quem fica sozinho. Se só restarem bots, a pilha decide. A mesa mostra o resultado e fecha. Fechada antes disso, não há campeão.

A partida é salva com cada mão. Um reinício anula a mão em curso e mantém posições, pilhas e o tempo do nível.

### Resenha da noite

Ao fechar, a mesa privada com ao menos `RECAP_MIN_HANDS` mãos terminadas mostra seis prêmios. O código está em `internal/table/recap.go`.

| Prêmio | Quem ganha |
|---|---|
| `shark` | Maior saldo, se positivo |
| `catfish` | Menor saldo, se negativo |
| `atm` | Mais vezes pegou fichas de novo |
| `all_in_king` | All-in em mais mãos |
| `biggest_pot` | Vencedores do maior pote |
| `bad_beat` | Mão mais forte que perdeu no showdown sem levar parte do pote |

- Quem empata nos quatro primeiros divide o prêmio. Nos dois últimos, vale a primeira mão. Prêmio sem dono não aparece.
- Bots também ganham. Mão anulada não conta.
- Só entram cartas abertas no showdown, mesmo em mesa que revela as mãos.
- O registro é salvo junto com cada mão, por isso resiste a um reinício. Ele guarda ids, que não saem do servidor: os apelidos entram na hora de montar a resenha.

### Tempo de jogo e mãos ganhas

Valem em todas as mesas (`playtime.go`).

- **O tempo** conta do começo da primeira mão até a mesa fechar, sem parar em esperas e pausas. Em torneio e na mesa sem reentrada, para quando a partida acaba.
- **Ganhar uma mão** é levar parte de algum pote, com ou sem showdown, e soma 1 por mão, mesmo com dois potes. Aposta devolvida não é pote.
- **Reinício**: a mesa salva ao começar a primeira mão, além de ao fim de cada uma. Uma mão anulada não conta para ninguém, mas o tempo segue do começo dela.
- **Mesa que já tinha mãos jogadas** quando isso foi criado não mostra nenhum dos dois, porque faltaria uma parte.

### Reações

`clap`, `laugh`, `surprise`, `cry`, `fire` e `fish`, com 3 s entre duas da mesma pessoa. Não são guardadas nem repetidas.

## Bots (`internal/bot`)

O bot estima a chance de vencer com simulações de Monte Carlo sobre a visão do próprio lugar e decide conforme o nível:

| Nível | Simulações | Erro na conta | Aposta com mão forte | Blefe |
|---|---|---|---|---|
| `easy` | 40 | ±16% | 40% | 3% |
| `medium` | 140 | ±6% | 60% | 5% |
| `hard` | 320 | ±2% | 85% | 6% |

- Age entre 1 e 4 s depois da carência.
- Entra com 100 big blinds e, ao zerar, compra de novo sozinho.
- Bots nunca jogam sem uma pessoa na mão.
- Mudar o nível ou tirar um bot durante a mão vale a partir da próxima.
- Com a mesa cheia, uma pessoa pode esperar pelo lugar de um bot. Sai o que sentou por último.

## Contas (`internal/account`)

### Convidados

Todo navegador que cria uma mesa ou senta como convidado recebe um id aleatório em um cookie assinado. É ele que devolve o lugar depois de um recarregamento.

### Entradas

- **Google**: OpenID Connect com `state`, `nonce` e PKCE. Se o e-mail verificado já tiver conta, com e-mail também comprovado, o Google é ligado a ela.
- **E-mail e senha**: senha de 8 a 128 caracteres, fora da lista de senhas comuns.

Há uma conta por e-mail. O apelido, de 1 a 12 caracteres, é único entre as contas, sem diferença de maiúsculas ou acentos, e passa pelo filtro de termos.

### Códigos por e-mail

Têm 6 números, valem 15 min e aceitam 5 tentativas. Servem para `signup`, `reset_password` e `create_password`. O banco guarda só um HMAC. Depois do código certo, há 30 min para escolher o apelido.

Com `EMAIL_CONFIRMATION=false`, o cadastro vai direto ao apelido, a conta fica com `email_verified = false` e não há como recuperar a senha.

### Limites

| O quê | Limite |
|---|---|
| Senhas erradas seguidas, por e-mail | 5, e então 15 min de bloqueio |
| Códigos por e-mail | 5 por hora, com 1 min entre dois |
| Códigos por endereço | 20 por hora |
| Contas novas por endereço | 5 em 24 h |
| Mesas privadas por endereço | 20 por hora |

Ficam na memória e recomeçam junto com o servidor.

### Apagar a conta

É recusado para quem está em uma mesa de carteira ou em um Sit & Go. O e-mail, o apelido, a senha e a ligação com o Google são apagados, o saldo é zerado e a pessoa sai das ligas. As linhas do extrato e dos resultados ficam, sem dados pessoais.

### Presença

`Presence` sabe quais contas têm uma página aberta, pela conexão `/ws/me`, e acorda essas páginas quando algo muda. O Sit & Go e as ligas usam isso.

## Carteira (`internal/wallet`)

O saldo é o `balance_after` do último lançamento da conta. Os lançamentos nunca mudam: um trigger recusa `UPDATE` e `DELETE`.

| Tipo | Sinal | Quando |
|---|---|---|
| `welcome` | + | Conta criada: 15.000 |
| `refill` | + | Recarga: 15.000 a cada 4 h, sem acumular |
| `table_buy_in` | − | Entrou ou comprou em uma mesa |
| `table_cash_out` | + | Saiu de uma mesa com fichas |
| `tournament_buy_in` | − | Entrou na fila de um Sit & Go |
| `tournament_refund` | + | Saiu da fila, ou a partida foi cancelada |
| `tournament_prize` | + | Terminou em posição premiada |
| `account_closed` | − ou 0 | Conta apagada |

`Post` é o único caminho para gravar. Cada lançamento tem uma chave de idempotência única, então repetir a gravação não move fichas de novo. Transações que envolvem várias contas as bloqueiam em ordem crescente, para não haver deadlock.

As fichas não têm valor real: não há compra, venda, transferência, saque nem prêmio.

## Sit & Go (`internal/tournament` e `lobby`)

- **Filas**: há sempre uma aberta de cada opção do menu: 500 para 2 lugares, 1.000 para 4, 1.000 para 6 e 5.000 para 6.
- **Um de cada vez** por conta, contando a fila.
- **Entrar** desconta a entrada, e **sair** antes do início devolve tudo.
- **Quem fecha todas as páginas** por 2 min sai da fila, com a entrada de volta.
- **O último lugar** inicia a partida e abre outra fila igual. A primeira mão sai em 10 s.
- **Fichas**: 1.500 para cada um.
- **Blinds**: 10/20, 15/30, 25/50, 50/100, 75/150, 100/200, 150/300 e 200/400, e depois dobram. O nível dura 5 min e só muda entre as mãos.
- **Prêmios**, em % da soma das entradas: 100 com 2 ou 3 jogadores; 65/35 com 4 ou 5; 50/30/20 com 6. O que não divide vai para o primeiro.
- **Ausentes** continuam recebendo cartas e pagando blinds, com 1 s por vez. Se todos estiverem ausentes, a partida e o relógio dos blinds param.
- **Eliminados na mesma mão**: fica na frente quem a começou com mais fichas. Com pilhas iguais, dividem a posição e os prêmios.
- **Mão vencedora**: aparece no resultado só se foi mostrada.
- **Cancelamento**, quando o recurso é desligado: o que falta pagar é dividido por igual entre quem ainda joga.

Situações: `waiting`, `starting`, `running`, `paused`, `finished` e `cancelled`.

## Ligas (`internal/league`)

Uma partida de liga é um torneio sem entrada, com a mesma estrutura do Sit & Go. Não usa a carteira.

- **Limites**: 30 membros por liga e 10 ligas por conta.
- **Convite** por código. Remover alguém troca o código.
- **Temporada**: de 1 a 30 partidas, uma temporada por vez. Pode acabar antes, se não houver partida em andamento.
- **Marcar partida**: até 1 ano à frente, com precisão de minuto. São 6 lugares.
- **Início**: na hora marcada, se todos que confirmaram estiverem com uma página aberta. Senão, espera até 10 min e começa com quem veio, se houver ao menos 2. Com menos, a partida é `missed`.
- **Servidor parado**: uma partida atrasada mais de 1 h não começa.
- **Pontos**: 1 por adversário que ficou atrás, e mais 3 para quem vence.
- **Desempate**: número de vitórias, depois de segundos lugares, e assim por diante. Empate em tudo divide a posição.
- **Todos ausentes**: diferente do Sit & Go, a partida continua, e os blinds a terminam.

Só quem organiza marca, cancela, remove e abre temporada. Se essa pessoa sair, a liga passa para o membro mais antigo.

O agendador é uma goroutine que dorme até a próxima partida, por no máximo 1 min. Com uma partida esperando gente, olha a cada segundo. As transações bloqueiam as contas, em ordem crescente, e depois a liga.
