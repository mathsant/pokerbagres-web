# Especificação de Feature: Mesa privada por link

**Branch**: `feat/private-table`
**Criado em**: 2026-12-22
**Status**: Rascunho
**Entrada**: descrição original do usuário: "Mesa privada por link" (texto completo em `docs/roadmap.md`, entrega 2, "Texto para o /specify")

## Contexto

Primeira entrega jogável do PokerBagres. Um grupo de amigos joga uma noite inteira de Texas Hold'em No-Limit numa mesa criada por um deles e compartilhada por link, sem conta, só com fichas da mesa. As regras de cada mão já existem no motor da entrega 1 (`specs/001-poker-engine`); esta entrega cuida de tudo em volta: criar e entrar na mesa, mãos seguidas, tempo, ausência, reconexão, novo stack, placar, fechamento e o primeiro deploy.

**Fica fora**: bots e o botão "Adicionar bot" (entrega 3); animações, sons, reações e "Últimas mãos" (entrega 4); lista de mesas abertas e a opção "Qualquer pessoa" (entrega 5); login, "Só contas", carteira e o botão "entrar com Google" (entrega 6).

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Matheus abre o site, toca em "Criar mesa", dá um nome, escolhe os blinds e o número de lugares e recebe um link. Manda o link no grupo e vai para a mesa, escolhendo seu apelido como qualquer convidado. Os amigos abrem o link, escolhem um apelido e sentam, cada um com 100 big blinds. As mãos seguem uma atrás da outra, com o dealer girando. Quem perde tudo pega outro stack; no fim da noite, o placar mostra quanto cada um ganhou ou perdeu. A conexão do celular cai e volta sem custar a mão nem as fichas.

### Cenários de aceitação

**Criar e entrar**

1. **Dado** a tela inicial, **quando** a pessoa cria uma mesa com nome, blinds (10/20, 25/50, 50/100 ou 100/200) e lugares (2 a 6), **então** recebe o link e o código de convite, pode copiá-los e pode ir para a mesa; ela passa a ser a criadora (`host`) dessa mesa.
2. **Dado** a mesa recém-criada, **quando** a criadora toca em "Ir para a mesa", **então** passa pela mesma tela "Entrar na mesa" dos convidados para escolher o apelido.
3. **Dado** um link ou código válido, **quando** a pessoa o abre (ou cola o código no Início), **então** vê o nome da mesa, os blinds, os lugares ocupados e o total, os jogadores sentados e as fichas iniciais, e pode escolher um apelido.
4. **Dado** a tela "Entrar na mesa" com lugar vago, **quando** a pessoa informa um apelido válido e toca em "Sentar na mesa", **então** recebe uma identidade de convidado guardada no navegador e senta no primeiro lugar livre com 100 big blinds.
5. **Dado** uma mão em andamento, **quando** alguém senta, **então** fica no lugar sem cartas e entra na próxima mão, sem pagar blind extra (paga blind só se a posição cair nele).
6. **Dado** todos os lugares ocupados, **quando** alguém abre o link, **então** vê o aviso "Mesa cheia" com o número de lugares e não senta.
7. **Dado** um apelido já usado por alguém sentado (ignorando maiúsculas, acentos e espaços nas pontas), **quando** a pessoa tenta sentar com ele, **então** é recusada com "Já tem alguém com esse apelido".
8. **Dado** um link ou código que não existe ou de mesa fechada, **quando** a pessoa o abre, **então** vê que o convite é inválido ou a mesa foi fechada, com o caminho de volta ao Início.

**Mãos seguidas**

9. **Dado** pelo menos 2 jogadores sentados, com fichas e não "de fora", **quando** não há mão em andamento, **então** uma mão começa sozinha, com o dealer no próximo jogador ativo à esquerda do anterior.
10. **Dado** o fim de uma mão (showdown ou todos desistiram), **quando** o resultado aparece, **então** ele fica visível por uma pausa (inicial 3 s) e a próxima mão começa sozinha, sem botão "Próxima mão".
11. **Dado** menos de 2 jogadores aptos, **quando** uma mão terminaria de começar, **então** ela não começa e a mesa mostra que está esperando jogadores, com o convite à mão.

**Tempo e ausência**

12. **Dado** a vez de um jogador, **quando** ela começa, **então** ele tem 20 s; esgotados, passa a gastar a reserva de 30 s, que é cheia no início de cada mão.
13. **Dado** que o tempo e a reserva acabaram, **quando** o relógio zera, **então** o jogador passa se puder, senão desiste.
14. **Dado** um jogador que deixou o tempo acabar em 2 mãos seguidas, **quando** a próxima mão vai começar, **então** ele fica "de fora": mantém o lugar e a pilha, não recebe cartas nem paga blinds, e vê "Voltar ao jogo".
15. **Dado** um jogador "de fora", **quando** toca em "Voltar ao jogo", **então** entra na próxima mão.

**Conexão e falhas**

16. **Dado** um jogador sentado, **quando** fecha a aba ou perde a conexão e volta pelo mesmo navegador, **então** volta ao mesmo lugar e vê a mesa como ela está, com suas cartas, a vez e o tempo restante. Enquanto está fora, o relógio dele corre normalmente.
17. **Dado** uma ação enviada duas vezes, fora da vez ou baseada num estado que já mudou, **quando** chega ao servidor, **então** é recusada e o estado não muda.
18. **Dado** uma mão em andamento, **quando** o servidor cai e volta, **então** a mão é anulada, as pilhas voltam ao que eram no início dela, os jogadores continuam nos mesmos lugares e uma nova mão começa quando houver jogadores aptos.

**Novo stack e placar**

19. **Dado** um jogador que ficou sem fichas, **quando** a mão termina, **então** ele fica sem cartas nas próximas mãos e vê o botão para pegar outro stack de 100 big blinds; ao tocar, entra na próxima mão. Não há limite de vezes.
20. **Dado** a mesa aberta, **quando** alguém toca em "Placar" no topo, **então** vê, para cada pessoa que jogou na mesa (inclusive quem já saiu): apelido, stacks pegos, pilha atual e saldo da noite (pilha atual menos o total recebido), ordenado pelo saldo.
21. **Dado** qualquer sequência de mãos, novos stacks, saídas e quedas, **quando** o placar é calculado, **então** a soma dos saldos de todos é zero.

**Sair, remover e fechar**

22. **Dado** um jogador sentado, **quando** toca em "Sair da mesa", **então** se está numa mão desiste dela na sua vez (sem esperar o relógio), o lugar vaga ao fim da mão e a pilha final fica no placar. Se voltar pelo link no mesmo navegador, senta com um stack novo e continua na mesma linha do placar.
23. **Dado** a criadora na mesa, **quando** remove um jogador, **então** ele sai como no cenário 22 e esse navegador não consegue mais sentar nessa mesa.
24. **Dado** a criadora na mesa, **quando** fecha a mesa, **então** a mão em andamento é anulada (pilhas voltam ao início dela), todos veem que a mesa foi fechada com o placar final, as fichas da mesa deixam de existir e o link deixa de funcionar.
25. **Dado** uma mesa sem nenhum jogador conectado, **quando** se passam 30 min, **então** ela fecha sozinha, como no cenário 24.

**Lugar vazio**

26. **Dado** um lugar vago na mesa, **quando** é exibido, **então** mostra "Lugar vago"; tocar nele copia o link de convite.

### Casos de borda

- **Criadora perde a identidade** (troca de navegador ou apaga dados): perde os poderes de criadora; a mesa segue e fecha por inatividade.
- **Criadora sai da mesa**: continua sendo a criadora e pode fechar a mesa ou remover jogadores ao voltar pelo mesmo navegador.
- **Todos desconectam no meio da mão**: o relógio segue; as ações automáticas terminam a mão, quem esgotar o tempo 2 mãos seguidas fica "de fora", e a mesa fecha após 30 min sem ninguém conectado.
- **Jogador sem fichas e "de fora" ao mesmo tempo**: precisa pegar outro stack para voltar; o botão de novo stack já o traz de volta.
- **Mesmo navegador em duas abas**: é o mesmo jogador; as duas abas veem o mesmo estado e uma ação repetida pela outra aba é recusada.
- **Removido abre em aba anônima**: entra como pessoa nova; aceitável entre amigos, sem proteção extra.
- **Queda do servidor entre mãos**: nada se perde, porque o estado foi salvo ao fim da última mão.
- **Queda do servidor durante a pausa do showdown**: a mão já foi acertada e salva; ela não é refeita.
- **Mesa com 2 lugares e um jogador sai**: a mesa espera; o lugar vago mostra o convite.
- **Apelido**: de 1 a 12 caracteres depois de tirar espaços nas pontas; vazio é recusado.
- **Nome da mesa**: de 1 a 24 caracteres.
- **Mensagens de erro e registros** nunca contêm cartas fechadas.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Criar e convidar**

- **RF-001**: O sistema DEVE permitir criar uma mesa com nome (1 a 24 caracteres), blinds escolhidos entre 10/20, 25/50, 50/100 e 100/200, e de 2 a 6 lugares. O único modo de acesso nesta entrega é "Só com o link".
- **RF-002**: Ao criar, o sistema DEVE gerar um link e um código de convite difíceis de adivinhar por tentativa, e permitir copiá-los.
- **RF-003**: O navegador que criou a mesa DEVE ser reconhecido como criador (`host`) dela enquanto mantiver sua identidade de convidado.
- **RF-004**: O Início DEVE aceitar o link ou o código colados e levar à tela "Entrar na mesa".

**Entrar e sentar**

- **RF-005**: Quem abre um convite válido DEVE ver nome da mesa, blinds, lugares ocupados e total, jogadores sentados e fichas iniciais.
- **RF-006**: Para sentar, o sistema DEVE exigir um apelido de 1 a 12 caracteres (sem espaços nas pontas), recusando um igual ao de alguém sentado, comparando sem diferenciar maiúsculas, acentos e espaços nas pontas.
- **RF-007**: Ao sentar, o sistema DEVE dar ao navegador uma identidade de convidado (`guest`), sem conta, que o reconhece nas visitas seguintes à mesma mesa.
- **RF-008**: O jogador DEVE sentar no primeiro lugar livre, com pilha de 100 big blinds.
- **RF-009**: Com a mesa cheia, o sistema DEVE recusar sentar e mostrar "Mesa cheia".
- **RF-010**: Convite inexistente ou de mesa fechada DEVE mostrar a situação e o caminho de volta ao Início.
- **RF-011**: Um navegador removido pela criadora NÃO DEVE conseguir sentar de novo naquela mesa.

**Mãos seguidas**

- **RF-012**: Uma mão DEVE começar sozinha sempre que houver pelo menos 2 jogadores aptos (sentados, com fichas e não "de fora") e nenhuma mão em andamento.
- **RF-013**: O dealer DEVE avançar a cada mão para o próximo jogador apto à esquerda do anterior; as regras de blinds e heads-up são as do motor (entrega 1).
- **RF-014**: Quem senta durante uma mão DEVE entrar só na próxima, sem blind extra.
- **RF-015**: Depois do fim de uma mão, o resultado DEVE ficar visível por uma pausa (inicial 3 s) antes de a próxima começar.
- **RF-016**: Com menos de 2 jogadores aptos, a mesa DEVE indicar que está esperando jogadores.
- **RF-017**: Os blinds NÃO DEVEM mudar durante a vida da mesa.

**Tempo e ausência**

- **RF-018**: Cada vez DEVE ter 20 s; depois deles, o jogador gasta uma reserva de 30 s, cheia no início de cada mão. O tempo restante (vez e reserva) DEVE ser mostrado a todos.
- **RF-019**: Com tempo e reserva esgotados, o sistema DEVE passar pelo jogador se passar for válido, senão desistir.
- **RF-020**: Quem esgotar o tempo em 2 mãos seguidas DEVE ficar "de fora" (`sitting_out`) a partir da mão seguinte: mantém lugar e pilha, não recebe cartas e não paga blinds.
- **RF-021**: Um jogador "de fora" DEVE poder voltar com "Voltar ao jogo", entrando na próxima mão. Agir a tempo zera a contagem de mãos esgotadas.

**Conexão, ações e falhas**

- **RF-022**: Ao reconectar pelo mesmo navegador, o jogador DEVE voltar ao seu lugar e receber o estado completo da mesa como está, sem perder a vez se o tempo ainda não acabou.
- **RF-023**: O sistema DEVE recusar, sem mudar o estado, ação fora da vez, ação repetida e ação baseada num estado que já mudou.
- **RF-024**: O estado da mesa (jogadores, lugares, pilhas, lançamentos do placar, dealer, criadora, removidos) DEVE ser salvo ao fim de cada mão e a cada mudança entre mãos (sentar, sair, novo stack, voltar ao jogo).
- **RF-025**: Se o servidor cair durante uma mão, ao voltar a mão DEVE ser anulada e as pilhas voltarem ao início dela; a mesa continua com os mesmos jogadores e lugares.

**Novo stack e placar**

- **RF-026**: Um jogador sem fichas DEVE poder pegar outro stack de 100 big blinds, quantas vezes quiser, entrando na próxima mão. Cada stack recebido (o inicial e os seguintes) é um lançamento (`buy_in`) registrado para aquela pessoa na mesa.
- **RF-027**: O placar (`scoreboard`) DEVE mostrar, para cada pessoa que jogou na mesa, inclusive quem saiu: apelido, número de stacks recebidos, pilha atual (zero para quem saiu, que fica com a pilha final registrada) e saldo = pilha atual ou final − soma dos stacks recebidos; ordenado pelo saldo.
- **RF-028**: A soma dos saldos de todas as pessoas no placar DEVE ser sempre zero.
- **RF-029**: O placar DEVE ser aberto por um botão "Placar" no topo da mesa, no celular e no computador.
- **RF-030**: Uma pessoa que sai e volta pelo mesmo navegador DEVE continuar na mesma linha do placar, com um novo lançamento de stack.

**Sair, remover e fechar**

- **RF-031**: "Sair da mesa" DEVE desistir da mão em andamento na vez do jogador, sem esperar o relógio, liberar o lugar ao fim da mão e manter a pilha final no placar.
- **RF-032**: A criadora DEVE poder remover um jogador, com o mesmo efeito de RF-031, e bloquear aquele navegador na mesa (RF-011).
- **RF-033**: A criadora DEVE poder fechar a mesa. A mão em andamento é anulada como em RF-025.
- **RF-034**: Uma mesa sem nenhum jogador conectado por 30 min DEVE fechar sozinha.
- **RF-035**: Ao fechar, todos os conectados DEVEM ver que a mesa foi fechada e o placar final; as fichas da mesa deixam de existir e o convite deixa de funcionar.

**Mesa na tela**

- **RF-036**: A mesa DEVE seguir o layout de `design/screens/table.md` em pé no celular e deitada no computador, com os estados de vez, reserva, desistiu, all-in, showdown e lugar vazio, sem animação: cada mudança aparece direto no estado novo.
- **RF-037**: O lugar vago DEVE mostrar "Lugar vago"; tocar nele copia o link de convite.
- **RF-038**: Os botões de ação DEVEM vir das ações válidas informadas pelo servidor; o navegador não aplica nenhuma regra de poker.
- **RF-039**: Os textos da interface DEVEM estar em pt-BR.

**Segurança das cartas e das fichas**

- **RF-040**: Toda mensagem com estado da mesa DEVE ser montada para cada jogador e NÃO DEVE conter carta fechada de outro jogador; o mesmo vale para mensagens de erro e registros do servidor.
- **RF-041**: As fichas da mesa DEVEM se conservar: em qualquer momento, a soma das pilhas e do pote é igual à soma dos stacks recebidos menos as pilhas finais de quem saiu.
- **RF-042**: Tempos, pausa, stack inicial em big blinds, opções de blinds, limites de lugares, mãos até ficar "de fora" e tempo de fechamento por inatividade DEVEM ser configuráveis no servidor, sem nova entrega.

**Deploy**

- **RF-043**: O site DEVE ter um ambiente de teste e um de produção; a produção sai da branch principal depois do CI verde. A escolha de provedor, domínio e backup do banco é registrada na pesquisa do plano.

### Entidades-chave

- **Table**: uma mesa privada. Atributos: `name`, `blinds` (`small_blind`, `big_blind`), `seat_count`, `invite_code`, `host` (identidade de convidado da criadora), `status` (`open`, `closed`), `dealer_seat`, `banned` (identidades removidas), `created_at`, `closed_at`. Tem lugares, pessoas e lançamentos.
- **Guest**: identidade de convidado guardada no navegador, sem conta. Uma por navegador.
- **TablePlayer**: uma pessoa numa mesa (um `Guest` numa `Table`). Atributos: `nickname`, `seat` (ou nenhum, se saiu), `stack`, `status` (`active`, `sitting_out`, `busted`, `left`), `timeouts_in_a_row`, `connected`. É a linha do placar.
- **BuyIn**: um stack recebido por um `TablePlayer`: valor e momento. O inicial e cada novo stack.
- **Scoreboard**: visão calculada dos `TablePlayer` e `BuyIn`: stacks recebidos, pilha atual ou final, saldo.
- **Hand**: a mão em andamento, conduzida pelo motor da entrega 1; só o seu início fica salvo, para anular em caso de queda.
- **ActionClock**: o relógio da vez: tempo da vez e reserva restantes do jogador da vez.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Critérios do roadmap (entrega 2):

- [ ] Duas a seis pessoas, em aparelhos diferentes, criam e entram numa mesa pelo link e jogam pelo menos 50 mãos seguidas sem erro.
- [ ] Teste de vazamento para cada tipo de mensagem com estado da mesa, incluindo erros.
- [ ] Ação fora da vez, repetida ou baseada em estado antigo é recusada e não muda o estado.
- [ ] Fechar a aba e voltar devolve o jogador ao mesmo lugar com o estado completo.
- [ ] Derrubar o servidor no meio de uma mão e religar volta as pilhas ao início dela.
- [ ] Esgotar o tempo passa ou desiste. Depois de 2 mãos esgotando o tempo, o jogador fica "de fora" até voltar.
- [ ] Quem zera pega outro stack, e o placar soma certo, com teste de conservação com muitas mãos e muitos stacks.
- [ ] A mesa funciona em pé no celular e deitada no computador, conforme `design/screens/table.md`.
- [ ] CI verde com as etapas da entrega 2. Deploy no ambiente de teste e em produção, jogado por pelo menos duas pessoas.
- [ ] Seção "Comandos úteis" do `CLAUDE.md` atualizada com comandos que funcionam.

Decisões desta spec, cada uma com teste automático:

- [ ] A criadora fecha a mesa: a mão em andamento é anulada, todos veem o placar final e o convite deixa de funcionar.
- [ ] A criadora remove um jogador, e aquele navegador não consegue sentar de novo na mesa.
- [ ] Mesa cheia recusa quem tenta sentar, com o aviso "Mesa cheia".
- [ ] Apelido repetido (sem diferenciar maiúsculas, acentos e espaços nas pontas) é recusado.
- [ ] Mesa sem ninguém conectado por 30 min fecha sozinha (testado com relógio controlado, sem esperar).

---

## Esclarecimentos

### Sessão 2026-12-22 (no `/specify`)

- P: Como a criadora entra na mesa, se "Criar mesa" não tem apelido? → R: ao tocar "Ir para a mesa", passa pela tela "Entrar na mesa", como todos.
- P: A criadora tem poderes extras? → R: fechar a mesa e remover jogador.
- P: Quando a mesa fecha? → R: quando a criadora fecha, ou sozinha após um tempo sem ninguém conectado.
- P: Quanto tempo sem ninguém até fechar? → R: 30 min, configurável.
- P: Mesa cheia? → R: aviso "Mesa cheia"; sem espectador nem fila.
- P: Como é o novo stack? → R: botão para quem zerou, sem limite, entra na próxima mão.
- P: Onde fica o placar? → R: painel aberto por "Placar" no topo da mesa, com quem já saiu.
- P: O que o lugar vazio mostra sem bots? → R: "Lugar vago"; tocar copia o convite.
- P: Quem está "de fora" paga blinds? → R: não; mantém lugar e pilha e volta com "Voltar ao jogo".
- P: O que "Sair da mesa" faz? → R: libera o lugar; a pilha final fica no placar; voltando pelo mesmo navegador, recebe stack novo na mesma linha do placar.
- P: Removido pode voltar? → R: não, aquele navegador fica bloqueado na mesa.
- P: Quem senta entre mãos paga blind extra? → R: não; entra direto na próxima mão.
- P: A reserva de 30 s é por mão ou pela noite? → R: por mão.
- P: Quem entra escolhe o lugar? → R: não; senta no primeiro lugar livre.
- P: Apelido repetido? → R: recusado, sem diferenciar maiúsculas, acentos e espaços nas pontas.
- P: Como começa a próxima mão? → R: sozinha, depois de uma pausa (inicial 3 s) mostrando o resultado.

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
