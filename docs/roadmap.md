# Roadmap do PokerBagres

**Última atualização**: 2026-12-24

Plano das oito entregas até o MVP. Cada uma tem a sua spec, feita com o `/specify` a partir do texto da seção "Texto para o /specify". Uma entrega por vez: nenhuma adianta trabalho da seguinte.

Este documento diz **o quê** e **em que ordem**. Princípios ficam em `.specify/memory/constitution.md`, stack e pastas em `.specify/memory/architecture.md`, e telas em `design/`. Se algo aqui contradisser esses arquivos, eles valem mais.

## Entregas

| # | Branch | Entrega | Depende de | Tamanho | Status |
|---|---|---|---|---|---|
| 1 | `feat/poker-engine` | Motor de poker | — | M | em spec |
| 2 | `feat/private-table` | Mesa privada por link | 1 | G | em spec |
| 3 | `feat/table-bots` | Bots | 1, 2 | M | em spec |
| 4 | `feat/table-experience` | Fichas, cartas, animações, sons e reações | 2, 3 | G | em spec |
| 5 | `feat/public-tables` | Mesas públicas | 2, 3 | M | em implementação |
| 6 | `feat/accounts-wallet` | Conta, carteira e recarga | 2 | G | em implementação |
| 6.1 | `feat/email-password-login` | Entrada com e-mail e senha (`specs/007-email-password-login`) | 6 | M | em implementação |
| 7 | `feat/sit-and-go` | Sit & Go | 2, 6 | M | em implementação |
| 8 | `feat/leagues` | Ligas | 6, 7 | M | em implementação |
| — | `feat/landing-page` | Landing page, marca e ícones (`specs/010-landing-page`) | 2 | M | pronta |
| — | `feat/reveal-hands` | Revelar as mãos no fim, em mesa privada (`specs/011-reveal-hands`) | 2, 4 | P | em implementação |
| — | `feat/table-themes` | Temas da mesa: cenário, mesa e verso (`specs/012-table-themes`) | 2, 4 | M | implementada; falta medir a fluidez num celular real |
| — | `feat/typed-bet-amount` | Digitar o valor da aposta, além de arrastar | 2, 4 | P | implementada; falta testar num celular real |
| — | `feat/night-recap` | Resenha da noite no fim da mesa privada, com imagem para compartilhar (`specs/015-night-recap`) | 2, 3 | M | em implementação |
| — | `feat/no-rebuy-tables` | Mesa sem reentrada: blinds que sobem, posições e um campeão | 2, 3, 5, 6 | M | implementada; falta jogar uma partida num celular real |
| — | `feat/pot-identity` | Pote desenhado, separado da aposta do lugar de cima | 2, 4 | P | pronta |
| — | `feat/recap-3d-animations` | Show 3D da resenha: uma cena por prêmio (`specs/018-recap-3d-animations`) | 2, 3, 4 | M | implementada; falta medir a fluidez num celular real |
| — | `feat/table-comforts` | Volume com slider, relógio na parede, mãos ganhas e imagem baixada direto no computador (`specs/019-table-comforts`) | 2, 4, 7, 8 | M | implementada; falta conferir num celular real |

Status possíveis: não iniciada, em spec, em implementação, pronta. Ao mudar, atualize a tabela e a coluna "Feature" de `design/manifest.md`.

**Tamanho** é relativo entre as entregas, não prazo:

- **1, M**: regras fechadas na spec-001, pacote puro, sem rede nem tela. A dificuldade está nos potes laterais e na avaliação de mãos, e os dois são testáveis em milissegundos.
- **2, G**: é a primeira vez de quase tudo: goroutine da mesa, WebSocket, relógio, reconexão, sessão de convidado, banco, front e deploy.
- **3, M**: os bots usam a mesma visão que o jogador já recebe. O novo é a decisão por nível e a entrada e saída entre mãos.
- **4, G**: perspectiva, animação, som e reações no celular e no computador, sempre terminando no estado do servidor.
- **5, M**: lista de mesas abertas e entrada sem convite, reaproveitando a mesa da entrega 2. O bloqueio legal não é trabalho de código.
- **6, G**: login, livro de lançamentos idempotente, recarga e mesas pagas com a carteira. Erro aqui cria ou some com fichas de conta.
- **7, M**: reaproveita a mesa e a carteira. O novo é o relógio de blinds, a eliminação e o prêmio.
- **8, M**: reaproveita o Sit & Go. O novo é a temporada, a confirmação de presença e a pontuação.

## Marcos

| Marco | Fecha com | O que prova |
|---|---|---|
| Primeira noite de poker | Entrega 2 | Os amigos jogam uma noite inteira pelo link, cada um no seu aparelho, com placar e novo stack, sem carta vazada nem ficha perdida. Primeiro deploy. |
| Jogo completo entre amigos | Entrega 4 | Bots completam a mesa, e ela tem a experiência do protótipo: animação, som e reações. |
| MVP | Entrega 8 | Todas as formas de jogo do produto: mesa privada, mesa pública, carteira, Sit & Go e liga. |

## CI e deploy

**CI desde a entrega 1**, no GitHub Actions, rodando em todo pull request e em todo push na `main`. Começa pequeno e cresce com o código:

| Entrega | O CI passa a checar |
|---|---|
| 1 | `go test -race ./...`, `golangci-lint` (com `gofumpt`) e, se ainda não houver, um teste que falha se `internal/poker` importar rede, banco, relógio ou log |
| 2 | geração do `tygo` sem diff, `sqlc` sem diff, migrations com Up e Down num PostgreSQL de teste, lint, tipos e Vitest do front, Playwright do fluxo da mesa e build do binário com o front embutido |
| 3 em diante | os testes de cada entrega, sem etapa nova obrigatória |

**Primeiro deploy na entrega 2**, porque os amigos precisam de uma URL para a primeira noite. Um processo só e um PostgreSQL, como manda a arquitetura. O deploy entra na definição de pronto da entrega 2:

- a mesa é jogada de verdade por duas ou mais pessoas no site publicado, antes da noite;
- o deploy sai da branch principal, à mão, depois do CI verde;
- o provedor, o banco, os limites do plano gratuito e os passos estão em `docs/deploy.md`.

Um site no ar é acessível por qualquer pessoa, mesmo que as mesas sejam só por link. A mesa privada vai ao ar sem consulta ao advogado, por decisão registrada em `docs/deploy.md`. As mesas públicas e as contas também, por decisão registrada no mesmo arquivo.

## Valores iniciais

Todos ficam em configuração do servidor, não espalhados no código, para poder mudar sem nova entrega. A entrega indicada é a que cria o valor.

| Regra | Valor inicial | Entrega |
|---|---|---|
| Stack na mesa com convidados | 100 big blinds | 2 |
| Blinds na mesa com convidados | fixos, escolhidos ao criar (10/20, 25/50, 50/100 ou 100/200, conforme `design/screens/create-table.md`) | 2 |
| Lugares por mesa | 2 a 6 | 2 |
| Tempo por jogada | 20 s, mais 30 s de reserva | 2 |
| Fim do tempo | passa se puder, senão desiste | 2 |
| Ausência na mesa comum | após 2 mãos sem agir, fica de fora até voltar | 2 |
| Bots | 3 níveis, agem em 1 a 4 s | 3 |
| Conta nova | 15.000 fichas | 6 |
| Recarga | 15.000 fichas a cada 4 horas, sem acumular | 6 |
| Entrada na mesa só para contas | de 40 a 100 big blinds, paga pela carteira | 6 |
| Sit & Go: fichas de torneio | 1.500 | 7 |
| Sit & Go: subida dos blinds | a cada 5 min, níveis de `design/screens/sit-and-go.md` | 7 |
| Sit & Go: prêmio | 6 jogadores: 50/30/20%; 4 ou 5: 65/35%; 2 ou 3: tudo ao vencedor | 7 |
| Sit & Go: ausência | continua pagando blinds | 7 |
| Liga: pontos | 1 por adversário que terminou atrás, mais 3 ao vencedor | 8 |
| Liga: tamanho da partida | até 6 pessoas | 8 |

---

## 1. Motor de poker

### Objetivo

Ter um motor de Texas Hold'em No-Limit correto e repetível, que conduz uma mão do início ao acerto do pote. É a base de todas as outras entregas.

O jogador ainda não joga. Nada aparece na tela. O que muda é que toda regra de mão passa a existir, testada, num lugar só.

### Escopo

**Entra**: tudo de `docs/brief/spec-001-poker-engine.md`: 2 a 9 jogadores, blinds, heads-up, ações e limites, all-in curto que não reabre o aumento, rodadas com carta queimada, potes laterais, empates e fichas ímpares, avaliação de 7 cartas, visão por lugar e repetição com o mesmo baralho.

**Fica fora**: tempo por jogada, entrada e saída entre mãos, rotação do dealer, blinds que sobem, bots, gravação em banco, rede e tela.

### Dependências e telas

Não depende de nenhuma entrega. Não usa tela. `design/screens/table.md`, na seção "Dados exibidos", serve só para conferir se a visão por lugar traz tudo que a mesa vai precisar mostrar.

### Riscos

| Risco | Como reduzir |
|---|---|
| Pote lateral ou all-in curto errado | Os exemplos da spec-001 viram testes antes do código. 100 mil mãos aleatórias conferem a soma de fichas. Uma amostra de mãos é conferida contra `docs/brief/reference/engine.js`, sem portar o código. |
| Avaliador de mãos errado em casos raros (roda A-5, empate de kicker, naipe) | Testes em tabela por categoria e por desempate, e conferência em massa contra o motor de referência. |
| Visão vazar carta | A visão é feita com teste antes do código. Um teste percorre todas as fases da mão e procura cartas alheias. |
| Motor depender de relógio ou acaso escondido | Baralho por parâmetro e um teste que falha se o pacote importar rede, banco, relógio ou log. |

### Critérios de pronto

- [ ] Os seis exemplos da spec-001 são testes automáticos e passam.
- [ ] 100 mil mãos aleatórias, de 2 a 9 jogadores e com stacks variados, terminam sem travar, sem stack negativo e com a mesma soma de fichas.
- [ ] Um teste prova que a visão de um lugar não traz carta alheia antes do showdown, nem a de quem desistiu.
- [ ] Toda ação inválida é recusada com motivo e sem mudar o estado, com um teste por tipo.
- [ ] O mesmo baralho e as mesmas ações dão sempre o mesmo resultado.
- [ ] O pacote não importa rede, banco, relógio nem log, e um teste garante isso.
- [ ] O CI roda tudo com `-race` e está verde.

### Texto para o /specify

```text
Tipo feat, slug poker-engine. Use docs/brief/spec-001-poker-engine.md como descrição completa.

Queremos um motor de Texas Hold'em No-Limit que conduza uma mão do início ao acerto do pote, para 2 a 9 jogadores. Ele é a base de todas as formas de jogo do site: mesa entre amigos, bots, Sit & Go e liga. Por isso precisa estar certo antes de qualquer tela.

Por quê: um pote dividido errado uma única vez acaba com a confiança no jogo, e as regras de all-in e potes laterais são onde isso costuma acontecer. Cada mão precisa poder ser repetida igual a partir do mesmo baralho e das mesmas ações, para que qualquer erro possa ser reproduzido. O motor também precisa montar o que cada jogador pode ver, porque carta escondida que sai do servidor deixa de ser escondida.

Ficam fora: tempo por jogada, entrada e saída de jogadores entre mãos, rotação do dealer, blinds que sobem, bots e gravação.
```

---

## 2. Mesa privada por link

### Objetivo

Deixar um grupo de amigos jogar uma noite inteira numa mesa criada por um deles e compartilhada por link, sem conta.

O jogador passa a poder criar uma mesa e mandar o link no grupo. Os amigos entram só com um apelido e jogam mão atrás de mão, no celular ou no computador. Quem zera pede outro stack, e um placar mostra o resultado da noite.

### Escopo

**Entra**:

- Criar mesa com nome, blinds (quatro opções) e lugares (2 a 6). Só a opção "Só com o link".
- Link e código de convite, copiar convite.
- Entrar com apelido, recebendo cookie de convidado. Quem chega no meio de uma mão senta na próxima.
- Mãos contínuas: rotação do dealer, mão nova sozinha depois do showdown, entrada e saída entre mãos.
- Stack de 100 big blinds, blinds fixos. Quem zera pede outro stack.
- Placar da noite: quanto cada um ganhou ou perdeu somando todos os stacks pedidos.
- Tempo de 20 s mais 30 s de reserva. No fim, passa se puder, senão desiste. Ausente por 2 mãos fica de fora até voltar.
- Reconexão com estado completo, recusa de ação repetida ou antiga.
- Estado salvo ao fim de cada mão. Se o servidor cair no meio, a mão é anulada.
- Mesa com o layout do design (perspectiva, lugares, cartas, fichas, pote, barra de ações, relógio da vez), sem animação: cada mudança aparece direto no estado novo.
- Fechamento da mesa e descarte das fichas da mesa.
- Primeiro deploy.

**Fica fora**: bots e o botão "Adicionar bot" (3), animações, sons, reações e "Últimas mãos" (4), lista de mesas abertas e "Qualquer pessoa" (5), login, "Só contas" e o botão "entrar com Google" (6).

### Dependências e telas

Depende da entrega 1.

Telas:

- `design/screens/table.md`: estados de vez, reserva, desistiu, all-in, showdown e lugar vazio, sem os de bot;
- `design/screens/create-table.md`: sem controles de bot nem "Só contas";
- `design/screens/join-table.md`: sem o botão do Google;
- `design/screens/home.md`: só a abertura, com "Criar mesa" e "Recebeu um convite?";
- componentes de `design/components.md` e tokens de `design/tokens.css`.

**Lacunas do design a resolver na spec**:

- o placar da noite não tem tela;
- não está decidido o que o lugar vazio mostra sem bots;
- falta o texto de "pedir outro stack".

### Riscos

| Risco | Como reduzir |
|---|---|
| Condição de corrida no estado da mesa | Uma goroutine por mesa, comandos por channel e testes com `-race`. Nada lê o estado de fora. |
| Carta vazar por mensagem, log ou erro | Teste de vazamento para cada tipo de mensagem, feito antes do código. Logs só com dados públicos. |
| Rede ruim no celular: ação duplicada, mensagem perdida | `actionSeq` em toda ação, estado completo ao reconectar, Playwright com duas abas e queda de conexão simulada. |
| Queda do servidor no meio da mão | Gravação ao fim de cada mão, e a mão em curso anulada na volta, com teste que derruba e religa. |
| Relógio da vez difícil de testar | Relógio injetado na mesa e testes que avançam o tempo sem esperar. |
| Novo stack quebrar a conservação | Cada stack pedido é um lançamento da mesa, e o placar é calculado desses lançamentos. Teste de soma com muitas mãos e muitos pedidos. |
| Mesa em perspectiva ilegível em celular pequeno | Testar no protótipo e num celular real antes do deploy. Seguir as medidas de `table.md`. |

### Critérios de pronto

- [ ] Duas a seis pessoas, em aparelhos diferentes, criam e entram numa mesa pelo link e jogam pelo menos 50 mãos seguidas sem erro.
- [ ] Teste de vazamento para cada tipo de mensagem com estado da mesa, incluindo erros.
- [ ] Ação fora da vez, repetida ou com `actionSeq` antigo é recusada e não muda o estado.
- [ ] Fechar a aba e voltar devolve o jogador ao mesmo lugar com o estado completo.
- [ ] Derrubar o servidor no meio de uma mão e religar volta os stacks ao início dela.
- [ ] Esgotar o tempo passa ou desiste. Depois de 2 mãos ausente, o jogador fica de fora até voltar.
- [ ] Quem zera pede outro stack, e o placar soma certo, com teste de conservação.
- [ ] A mesa funciona em pé no celular e deitada no computador, conforme `table.md`.
- [ ] CI verde com as etapas da entrega 2. Deploy no ambiente de teste e em produção, jogado por pelo menos duas pessoas.
- [ ] Seção "Comandos úteis" do `CLAUDE.md` atualizada com comandos que funcionam.

### Texto para o /specify

```text
Tipo feat, slug private-table.

Queremos que um grupo de amigos jogue uma noite inteira de poker numa mesa criada por um deles. Quem cria escolhe o nome, os blinds e o número de lugares (2 a 6) e recebe um link para mandar no grupo. Quem abre o link escolhe um apelido e senta, sem conta.

As mãos seguem uma atrás da outra, com o dealer girando, e quem chega no meio de uma mão entra na seguinte. Cada um começa com 100 big blinds, e os blinds não mudam. Quem perde tudo pode pedir outro stack, e um placar mostra quanto cada um ganhou ou perdeu na noite, somando todos os stacks pedidos.

Cada jogada tem 20 segundos, mais uma reserva de 30. Se o tempo acabar, o jogador passa quando puder, senão desiste. Quem fica ausente por 2 mãos sai da mão até voltar. Quem perde a conexão volta ao mesmo lugar, vendo a mesa como ela está. Se o servidor cair no meio de uma mão, ela é anulada e as fichas voltam ao início dela.

As fichas da mesa só valem nela e somem quando ela fecha.

Por quê: é a primeira vez que o produto pode ser usado de verdade, e o uso principal é uma noite entre amigos, no celular ou no computador. A conexão no celular é instável, então sair e voltar não pode custar a mão nem as fichas. Nenhum jogador pode ver carta alheia nem ganhar ou perder ficha por erro. Os tempos e os valores devem poder mudar sem nova entrega.

Ficam fora: bots, animações, sons, reações, histórico de mãos, mesas públicas, contas e carteira.
```

---

## 3. Bots

### Objetivo

Completar mesas com bots de três níveis para que dê para jogar com poucas pessoas.

O jogador passa a poder adicionar, trocar o nível e remover bots na sua mesa. Também passa a poder jogar com só um amigo, ou sozinho contra bots, enquanto espera o resto do grupo.

### Escopo

**Entra**:

- Três níveis (Fácil, Médio, Difícil), sempre identificados com o selo "bot".
- Os bots agem em 1 a 4 s.
- Quem criou a mesa adiciona, troca o nível e remove bots. A mudança vale na próxima mão, com as etiquetas "Entra na próxima" e "Sai após a mão".
- "Bots para completar" e "Nível dos bots" em Criar mesa.
- Com a mesa cheia, um bot cede o lugar a uma pessoa ao fim da mão.
- Sem pessoas na mesa, ela pausa.
- Bots só em mesas com fichas da mesa.

**Fica fora**: bots em mesa só para contas, Sit & Go ou liga (nunca), bots que conversam ou reagem, e ajuste fino de estilo além dos três níveis.

### Dependências e telas

Depende das entregas 1 e 2.

Telas:

- `design/screens/table.md`: estado "Bot", lugar vazio com "Adicionar bot"/"Pôr bot", diálogo de nível e remoção, aviso "Adicione um bot para jogar";
- `design/screens/create-table.md`: controles de bot;
- comportamento de referência em `docs/brief/reference/prototype.html`.

**A decidir na spec**: o stack do bot que zera (o design diz que ele "entra com 5.000 fichas") e qual bot cede o lugar quando há mais de um.

### Riscos

| Risco | Como reduzir |
|---|---|
| Bot ver mais que um jogador | O bot recebe só a visão por lugar, com o mesmo teste de vazamento. |
| Bot travar ou atrasar a mesa | A decisão roda fora da goroutine da mesa, com prazo. Se não decidir a tempo, vale a regra do fim do tempo. |
| Níveis que não se distinguem | Simulação de milhares de mãos entre níveis: o mais forte tem de terminar à frente, e esse é um critério de pronto. |
| Testes lentos por causa da espera de 1 a 4 s | Relógio e sorteio injetados, então o teste não espera nem depende de acaso. |
| Troca de bot por pessoa no meio da mão | Toda entrada e saída acontece entre mãos, com teste de mesa cheia. |

### Critérios de pronto

- [ ] Os três níveis jogam mãos completas sem ação inválida em 100 mil mãos simuladas.
- [ ] Em simulação, Difícil termina à frente de Médio, e Médio à frente de Fácil.
- [ ] Teste prova que o bot recebe a mesma visão de um jogador.
- [ ] Só quem criou a mesa adiciona, troca ou remove bots, e a mudança vale na próxima mão.
- [ ] Com a mesa cheia, uma pessoa que pede lugar senta na próxima mão no lugar de um bot.
- [ ] Mesa sem pessoas pausa e volta quando alguém entra.
- [ ] Todo bot aparece com o selo "bot" em todas as telas.

### Texto para o /specify

```text
Tipo feat, slug table-bots.

Queremos bots para completar a mesa, em três níveis: Fácil, Médio e Difícil. Quem criou a mesa pode adicionar bots ao criá-la ou depois, mudar o nível e remover. Cada mudança vale a partir da próxima mão. Os bots demoram de 1 a 4 segundos para agir, para parecer uma pessoa pensando, e estão sempre identificados como bot.

Quando a mesa está cheia e uma pessoa quer sentar, um bot cede o lugar ao fim da mão. Se só restarem bots na mesa, ela pausa até alguém voltar. Bots só existem em mesas com fichas da mesa.

Por quê: um grupo de amigos raramente chega todo junto, e duas pessoas sozinhas não formam uma boa mesa. Ninguém pode ser enganado sobre estar jogando contra uma pessoa. O bot não pode saber mais do que um jogador saberia, e os níveis precisam ser de fato diferentes.

Ficam fora: bots em mesas só para contas, Sit & Go ou liga, que nunca terão bots.
```

---

## 4. Experiência da mesa

### Objetivo

Fazer a mesa ter o movimento, o som e a reação do protótipo, sem que nada disso atrase ou falseie o jogo.

O jogador passa a ver as cartas sendo distribuídas e as fichas indo ao pote, ouvir os sons da mesa (com botão de mudo), mandar reações aos amigos e rever as últimas mãos.

### Escopo

**Entra**:

- Animações de distribuir cartas, apostar, juntar ao pote, desistir, all-in, abrir cartas e pagar o vencedor.
- Pilhas de fichas por valor.
- Relógio da vez animado.
- Rótulo da última ação.
- Sons com botão "Som"/"Mudo".
- Reações entre jogadores.
- "Últimas mãos".
- Respeito a "reduzir movimento" e à aba escondida.

**Fica fora**: temas de mesa e baralho (depois do MVP), chat de texto livre, e qualquer mudança de regra ou de tempo do jogo.

### Dependências e telas

Depende da entrega 2, e da 3 para os estados de bot.

Referências:

- `design/screens/table.md`, todos os estados;
- `design/design-system.md`, seção Movimento;
- `design/tokens.css`;
- `design/components.md`: Chip, ChipStack, PlayingCard e PotDisplay;
- tempos e curvas de `docs/brief/reference/prototype.html`.

**A decidir na spec**: quais reações existem (o design não as mostra) e o limite de envio por jogador.

### Riscos

| Risco | Como reduzir |
|---|---|
| Animação mostrar estado diferente do servidor | Princípio 6: a tela é sempre o estado recebido, e a animação só enfeita a transição. Testes com aba escondida, animação interrompida e "reduzir movimento" terminam no estado certo. |
| Animação consumir o tempo do jogador | O relógio é do servidor. A barra de ações aparece assim que chega a vez, sem esperar animação. |
| Travamento em celular mais fraco | Animar só `transform` e `opacity`, e medir num celular intermediário real. |
| Navegador bloquear som | O som só começa depois do primeiro toque do jogador. O mudo fica salvo no aparelho. |
| Reações virarem spam ou meio de ofensa | Lista fechada de reações, limite por jogador no servidor e opção de silenciar alguém. |
| Histórico vazar carta | "Últimas mãos" é montado da visão do jogador, com o mesmo teste de vazamento. |

### Critérios de pronto

- [ ] Cada estado de `table.md` tem a animação descrita, com os tempos do protótipo.
- [ ] Com "reduzir movimento", aba escondida ou animação interrompida, a tela chega ao estado do servidor, com teste.
- [ ] A vez do jogador nunca espera o fim de uma animação.
- [ ] Sons tocam nos eventos previstos, e o mudo persiste entre visitas.
- [ ] Reações chegam aos outros jogadores e respeitam o limite.
- [ ] "Últimas mãos" não mostra carta que o jogador não viu, com teste.
- [ ] Animação fluida num celular intermediário, medida, sem quedas visíveis na distribuição e no pote.

### Texto para o /specify

```text
Tipo feat, slug table-experience.

Queremos que a mesa tenha a sensação de um jogo de verdade: cartas sendo distribuídas, fichas indo para o pote e voltando para quem ganhou, cartas abertas no showdown, destaque para all-in e para quem desistiu, e o relógio da vez correndo. A mesa ganha sons, com um botão para silenciar, e reações rápidas para mandar aos amigos. Também passa a mostrar as últimas mãos jogadas.

Por quê: a mesa da entrega 2 funciona, mas é estática, e a graça de uma noite com amigos está também no clima da mesa. Mas o jogo vem antes do enfeite. A tela sempre termina no estado real da mesa, mesmo se a animação for interrompida, se a aba ficar escondida ou se o jogador pedir menos movimento. A animação nunca tira tempo de quem está jogando. Reações não podem virar forma de perturbar os outros, e o histórico não pode mostrar carta que o jogador não viu.

Ficam fora: temas de mesa e baralho, chat de texto livre e qualquer mudança nas regras ou nos tempos.
```

---

## 5. Mesas públicas

### Objetivo

Deixar qualquer pessoa achar uma mesa aberta e sentar, sem convite e sem conta.

O jogador passa a poder criar uma mesa "Qualquer pessoa", ver a lista de mesas abertas no Início e sentar numa delas com um apelido.

> **Não abrir ao público antes de confirmar com um advogado as regras de idade do ECA Digital.** A entrega é feita e fica fechada ao público, atrás de uma configuração, até essa resposta. Se o advogado exigir conta ou verificação de idade, a ordem com a entrega 6 é revista nesse momento.
>
> **2026-12-24**: ligadas em produção sem a resposta, por decisão de Matheus registrada em `docs/deploy.md`.

### Escopo

**Entra**:

- Opção "Qualquer pessoa" em Criar mesa.
- Lista "Mesas abertas" no Início, com o filtro "Só com lugar vago".
- "Sentar" leva a Entrar na mesa.
- Sempre com fichas da mesa.
- Limites contra abuso: filtro de apelidos, número de mesas abertas por pessoa e fechamento de mesas paradas.
- Configuração que liga ou desliga as mesas públicas.

**Fica fora**: busca e filtros além de "Só com lugar vago", ranking público (depois do MVP), denúncia com moderação humana e mesa pública só para contas (entrega 6).

### Dependências e telas

Depende das entregas 2 e 3.

Telas:

- `design/screens/home.md`: seção "Mesas abertas";
- `design/screens/create-table.md`: opção "Qualquer pessoa";
- `design/screens/join-table.md`.

**A decidir na spec**:

- quem controla os bots numa mesa pública, já que ela não tem dono claro;
- o que acontece quando quem a criou sai.

### Riscos

| Risco | Como reduzir |
|---|---|
| Exigência legal sobre idade | Configuração desligada por padrão e consulta ao advogado. Abrir ao público é decisão registrada, não um efeito do deploy. |
| Apelido ofensivo ou abuso entre desconhecidos | Filtro de apelidos, reações em lista fechada (entrega 4) e silenciar jogador. |
| Uma pessoa ocupar vários lugares | Um lugar por sessão de convidado em cada mesa, com teste. |
| Lista cheia de mesas mortas | Mesa pública sem pessoas fecha depois de um tempo configurável. |
| Criação em massa de mesas | Limite de mesas abertas por sessão e por endereço. |

### Critérios de pronto

- [ ] Com a configuração ligada, uma mesa "Qualquer pessoa" aparece na lista, e alguém sem convite senta nela.
- [ ] Com a configuração desligada, a lista e a opção não aparecem, e o servidor recusa o pedido.
- [ ] "Só com lugar vago" filtra certo, e a lista se atualiza quando um lugar ocupa ou vaga.
- [ ] Apelido bloqueado pelo filtro é recusado com mensagem clara.
- [ ] Uma sessão não ocupa dois lugares na mesma mesa.
- [ ] Mesa pública vazia fecha sozinha no tempo configurado.
- [ ] A resposta do advogado está registrada antes de ligar a configuração em produção.

### Texto para o /specify

```text
Tipo feat, slug public-tables.

Queremos que quem cria uma mesa possa deixá-la aberta a qualquer pessoa, e que o Início mostre a lista dessas mesas, com quantos lugares estão ocupados e um filtro para ver só as que têm lugar vago. Quem não tem convite pode sentar numa delas só com um apelido, usando fichas da mesa, como na mesa privada.

Por quê: nem sempre o grupo está completo, e jogar com outras pessoas ajuda a encher a mesa. Mesas entre desconhecidos trazem riscos que a mesa entre amigos não tinha: apelidos ofensivos, alguém ocupando vários lugares, mesas abandonadas enchendo a lista e criação de mesas em massa. Além disso, as mesas públicas só podem ser abertas depois de confirmar com um advogado as regras de idade do ECA Digital. Até lá, elas precisam poder ficar desligadas sem nova entrega.

Ficam fora: busca avançada, ranking público e mesas públicas só para contas.
```

---

## 6. Conta, carteira e recarga

### Objetivo

Dar a quem quiser uma conta com carteira de fichas que dura entre as visitas, e mesas que só aceitam contas e usam essas fichas.

O jogador passa a poder entrar com Google, receber 15.000 fichas, coletar a recarga, ver o saldo e os movimentos, e criar ou sentar em mesas "Só contas" pagando a entrada pela carteira.

### Escopo

**Entra**:

- Login só com Google, sessão e "Sair da conta".
- "Já tenho conta: entrar com Google" em Entrar na mesa.
- Saldo na TopBar.
- 15.000 fichas para conta nova.
- Recarga de 15.000 a cada 4 horas, sem acumular.
- Tela Carteira com movimentos.
- Livro de lançamentos imutável com chave de idempotência.
- Opção "Só contas" em Criar mesa, para mesa privada ou pública.
- Entrada de 40 a 100 big blinds paga pela carteira. Ao sair, o stack volta à carteira.
- Sem bots nessas mesas.

**Fica fora**:

- Compra, venda, transferência, saque e prêmio. Nunca, pelo princípio 5.
- Outros provedores de login. A entrada com e-mail e senha veio depois, no complemento 6.1 (`specs/007-email-password-login`).
- Perfil público.
- Sit & Go e liga (7 e 8).
- Convidado que vira conta levando as fichas da mesa: as fichas não se misturam.

### Dependências e telas

Depende da entrega 2. Usa a 5 se a mesa "Só contas" pública for mantida.

Telas:

- `design/screens/wallet.md`;
- `design/components.md`: TopBar nas variantes conta e convidado;
- `design/screens/create-table.md`: "Só contas" e o aviso de que essas mesas não aceitam bots;
- `design/screens/join-table.md`: botão do Google.

### Riscos

| Risco | Como reduzir |
|---|---|
| Ficha criada ou perdida entre a carteira e a mesa | Entrada e saída da mesa são lançamentos com chave de idempotência. Teste de conservação: carteiras mais fichas em mesas é sempre igual ao total lançado. Na queda do servidor, a mão é anulada e o stack volta à carteira na saída. |
| Recarga coletada duas vezes (dois cliques, duas abas) | Chave de idempotência por janela de 4 horas, com teste de pedidos simultâneos. |
| Relógio da recarga | Hora do servidor em UTC, relógio injetado nos testes. |
| Segurança do login | Fluxo OpenID Connect com `state` e `nonce`, cookie `HttpOnly` e `SameSite`, e teste de sessão expirada. |
| Dados pessoais (LGPD) | Guardar só o necessário do Google (identificador, nome e e-mail), e dizer na spec como a conta é apagada. |
| Mistura entre fichas da mesa e da carteira | Tipos diferentes no código e teste de que mesa de convidado nunca escreve na carteira. |

### Critérios de pronto

- [ ] Entrar com Google cria a conta com 15.000 fichas, uma única vez.
- [ ] A recarga só pode ser coletada 4 horas depois da anterior, sem acumular, e cliques simultâneos geram um único lançamento.
- [ ] A Carteira mostra saldo e movimentos conforme `wallet.md`.
- [ ] Mesa "Só contas" cobra a entrada escolhida, entre 40 e 100 big blinds, e devolve o stack ao sair, inclusive depois de queda do servidor.
- [ ] Teste de conservação entre carteiras e mesas com muitas mãos, entradas e saídas.
- [ ] Mesa "Só contas" recusa bots e convidados.
- [ ] Nenhuma tela ou rota permite comprar, vender, transferir ou sacar fichas.

### Texto para o /specify

```text
Tipo feat, slug accounts-wallet.

Queremos que quem quiser possa criar uma conta, entrando só com Google, e ter uma carteira de fichas que continua entre as visitas. Toda conta nova recebe 15.000 fichas. A cada 4 horas o jogador pode coletar uma recarga de 15.000, sem acumular as que deixou de coletar. Uma tela mostra o saldo e cada movimento da carteira.

Quem tem conta também pode criar mesas que só aceitam contas. Nelas, cada um escolhe quanto levar, de 40 a 100 big blinds, pagando com a carteira, e o que sobrar volta para a carteira ao sair. Essas mesas não têm bots. Convidados continuam jogando as mesas comuns com fichas da mesa, que nunca se misturam com as da carteira.

Por quê: a carteira é o que dá sentido ao Sit & Go e à liga, e a recarga mantém todo mundo jogando sem precisar pagar. Como a ficha da carteira dura, um erro aqui cria ou some com fichas para sempre: nenhum clique duplo, queda de conexão ou queda do servidor pode mudar o saldo de forma errada. As fichas não têm valor real e não podem ser compradas, vendidas, transferidas, sacadas nem trocadas por prêmio. A conta guarda só os dados necessários e pode ser apagada.

Ficam fora: outros provedores de login, perfil público, Sit & Go e liga.
```

---

## 7. Sit & Go

### Objetivo

Oferecer torneios de uma mesa que começam quando enchem, com entrada e prêmio em fichas da carteira.

O jogador com conta passa a poder escolher um Sit & Go, pagar a entrada, esperar a mesa encher, jogar até ser eliminado ou vencer, e ver o resultado com o prêmio já na carteira.

### Escopo

**Entra**:

- Lista de Sit & Go com entrada, prêmio do 1º e lugares ocupados.
- Pagar a entrada pela carteira e sair da fila antes de começar, com devolução.
- Começa quando enche.
- 1.500 fichas de torneio, blinds que sobem a cada 5 min (aplicados na mão seguinte).
- Eliminação e classificação.
- Prêmio pela tabela de valores iniciais, a partir da soma das entradas.
- Ausente continua pagando blinds.
- Tela de resultado com pódio e classificação.
- Sem bots.

**Fica fora**: torneio de várias mesas (depois do MVP), recompra e add-on, Sit & Go com fichas da mesa, e taxa sobre a entrada.

### Dependências e telas

Depende das entregas 2 e 6.

Telas:

- `design/screens/sit-and-go.md`;
- `design/screens/sit-and-go-result.md`;
- `design/screens/table.md`, para a mesa do torneio.

**A decidir na spec**:

- as entradas oferecidas e quantos lugares tem cada Sit & Go (2 a 6);
- o que fazer se o servidor cair no meio do torneio;
- o arredondamento das fichas que sobram no prêmio.

### Riscos

| Risco | Como reduzir |
|---|---|
| Prêmio que não soma a entrada total | Prêmio em inteiros, com regra de sobra definida na spec. Teste de que os prêmios somam a soma das entradas em todas as faixas de jogadores. |
| Eliminações na mesma mão | A ordem segue o stack de cada um no início da mão, e o empate divide os lugares, conforme definido na spec. Teste para cada caso. |
| Subida de blinds no meio da mão | O nível muda só na mão seguinte. Relógio injetado nos testes. |
| Ausente travar o torneio | Fim do tempo passa ou desiste, e quem está ausente continua pagando blinds até sair por eliminação. |
| Entrada cobrada duas vezes ou não devolvida | Lançamentos de entrada, devolução e prêmio com chave de idempotência, ligados ao torneio. |
| Queda do servidor no meio do torneio | Estado salvo ao fim de cada mão, e o torneio retomado da última mão completa, com teste. |

### Critérios de pronto

- [ ] Pagar a entrada debita a carteira uma única vez. Sair da fila antes de começar devolve.
- [ ] O torneio começa sozinho quando enche e não aceita bots.
- [ ] Os blinds sobem a cada 5 min na mão seguinte, conforme a tabela.
- [ ] Prêmios com 2, 3, 4, 5 e 6 jogadores seguem a tabela e somam exatamente a soma das entradas.
- [ ] Jogador ausente continua pagando blinds até ser eliminado.
- [ ] Eliminações na mesma mão geram classificação conforme a spec, com teste.
- [ ] A tela de resultado mostra posição, prêmio e classificação, e o prêmio já está na carteira.
- [ ] Derrubar o servidor no meio retoma o torneio sem criar nem perder fichas.

### Texto para o /specify

```text
Tipo feat, slug sit-and-go.

Queremos torneios de uma mesa só, para quem tem conta, que começam sozinhos quando todos os lugares estão ocupados. O jogador escolhe um torneio, paga a entrada com fichas da carteira e espera, podendo desistir e receber a entrada de volta antes de começar. Todos começam com 1.500 fichas de torneio, e os blinds sobem a cada 5 minutos. Quem perde todas as fichas é eliminado, e o último que sobra vence.

O prêmio é a soma das entradas. Com 6 jogadores, os três primeiros levam 50%, 30% e 20%. Com 4 ou 5, os dois primeiros levam 65% e 35%. Com 2 ou 3, o vencedor leva tudo. Ao sair, o jogador vê sua posição, o prêmio, já na carteira, e a classificação.

Quem fica ausente continua na mesa pagando os blinds. Não há bots.

Por quê: o Sit & Go dá uma partida com começo, meio e fim, contra pessoas, e um motivo para juntar fichas na carteira. A soma dos prêmios tem de ser exatamente a soma das entradas. Ninguém pode pagar duas vezes nem perder a entrada por queda de conexão ou do servidor. Bots não entram porque o prêmio é em fichas da carteira.

Ficam fora: torneios de várias mesas, recompra e taxa sobre a entrada.
```

---

## 8. Ligas

### Objetivo

Deixar um grupo de amigos manter uma liga com temporada, partidas marcadas e ranking por pontos.

O jogador com conta passa a poder criar uma liga, convidar os amigos, marcar partidas, confirmar presença, jogar a partida e acompanhar o ranking e os vencedores da temporada.

### Escopo

**Entra**:

- Criar liga e convidar por link.
- Temporada com número de partidas.
- Partida marcada com data e hora, e confirmação "Vou jogar".
- Partida de até 6 pessoas, no formato do Sit & Go, com fichas de torneio e sem gastar fichas da carteira.
- Pontos: 1 por adversário que terminou atrás, mais 3 ao vencedor.
- Ranking da temporada e lista de vencedores.
- Sem bots.

**Fica fora**: ranking público entre ligas (depois do MVP), notificação por e-mail ou push, partidas com mais de uma mesa, e prêmio em fichas da carteira.

### Dependências e telas

Depende das entregas 6 e 7.

Telas:

- `design/screens/league.md`;
- `design/screens/table.md`, para a mesa da partida;
- `design/screens/sit-and-go-result.md`, como base do resultado da partida, a confirmar na spec.

**A decidir na spec**:

- quem pode criar partidas e encerrar a temporada;
- quando a partida começa, com os confirmados presentes ou na hora marcada;
- o desempate no ranking;
- o que acontece com quem confirmou e não apareceu.

### Riscos

| Risco | Como reduzir |
|---|---|
| Partida que não começa porque faltou alguém | Regra de início definida na spec (hora marcada com quem estiver presente, mínimo de 2). Teste de cada caso. |
| Pontuação errada ou empate sem regra | Pontuação como função pura, testada em tabela, com desempate definido. |
| Partida da liga tocar na carteira | A partida usa só fichas de torneio, com teste de que nenhum lançamento é criado na carteira. |
| Horário errado para quem está em outro fuso | Data em UTC no banco, exibida no fuso do aparelho em pt-BR. |
| Convite da liga cair em mãos erradas | Link de convite revogável pelo criador da liga. |

### Critérios de pronto

- [ ] Criar liga, convidar por link e aceitar o convite funcionam com contas.
- [ ] Marcar partida, confirmar presença e começar a partida seguem a regra da spec.
- [ ] A partida segue o formato do Sit & Go, sem bots e sem nenhum lançamento na carteira.
- [ ] Pontuação e desempate passam nos testes em tabela, incluindo partidas com 2 a 6 pessoas.
- [ ] O ranking e a lista de vencedores da tela `league.md` refletem as partidas jogadas.
- [ ] O MVP está completo: todas as entregas da tabela estão "pronta".

### Texto para o /specify

```text
Tipo feat, slug leagues.

Queremos que um grupo de amigos com conta crie uma liga, convide os outros por link e jogue uma temporada de partidas marcadas. Cada partida tem data e hora, e os membros confirmam se vão jogar. A partida reúne até 6 pessoas, com fichas de torneio no formato do Sit & Go, e não gasta fichas da carteira.

Ao fim de cada partida, cada jogador ganha 1 ponto por adversário que terminou atrás dele, e o vencedor ganha 3 pontos a mais. A liga mostra o ranking da temporada, as últimas posições de cada um e os vencedores das partidas.

Por quê: muitos grupos já fazem uma noite fixa de poker e querem saber quem é o melhor ao longo do tempo. Como a partida não custa fichas, ninguém fica de fora por saldo. A pontuação precisa ser clara e sem empate sem regra, e uma partida não pode ficar travada porque alguém confirmou e não apareceu. Bots não participam.

Ficam fora: ranking público entre ligas, notificações por e-mail ou celular e prêmios em fichas.
```

---

## Depois do MVP

Não entram em nenhuma das oito entregas. Cada uma, se vier, ganha a sua spec depois do MVP.

- **Torneio de várias mesas**: exige balancear e juntar mesas, e talvez rever a regra de um processo só.
- **Mesas de 7 a 9 lugares**: o motor já aceita, mas falta o layout da mesa para mais lugares no celular e no computador.
- **Temas** de mesa, baralho e fichas.
- **Ranking público**: depende da mesma consulta ao advogado das mesas públicas e de regras contra abuso.
- **Omaha**: nova variante no motor, com avaliação de mãos própria (duas cartas da mão e três da mesa).
