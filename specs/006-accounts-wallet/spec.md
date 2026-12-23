# Especificação de Feature: Conta, carteira e recarga

**Branch**: `feat/accounts-wallet`
**Criado em**: 2026-12-23
**Status**: Rascunho
**Entrada**: descrição original do usuário: "segue pra proxima spec: accounts-wallet" (texto completo em `docs/roadmap.md`, entrega 6, "Texto para o /specify")

## Contexto

Até aqui as fichas somem quando a mesa fecha. Esta entrega dá, a quem quiser, uma conta com uma carteira de fichas que dura entre as visitas, uma recarga grátis a cada 4 horas e mesas que só aceitam contas e usam essas fichas. A carteira é a base do Sit & Go e da liga. O que as entregas 2 a 5 definem (`specs/002-private-table` a `specs/005-public-tables`) continua valendo, menos o que esta spec altera na mesa "Só contas".

Quatro princípios guiam a entrega:

- **O saldo nunca erra.** A ficha da carteira dura, então um erro aqui também dura. Nenhum clique duplo, queda de conexão ou queda do servidor cria, perde ou repete fichas.
- **Dois tipos de ficha que não se misturam.** A da mesa some quando ela fecha. A da carteira pertence à conta e só entra nas mesas "Só contas".
- **Conta é opcional.** Convidados continuam jogando as mesas comuns como hoje.
- **Desligada até segunda ordem.** Contas e carteira guardam dados pessoais. Ligar em produção é uma decisão registrada, não um efeito do deploy.

**Fica fora**: comprar, vender, transferir, sacar ou trocar fichas por prêmio (nunca); outros provedores de login; perfil público; Sit & Go e liga; levar fichas da mesa para a carteira; completar a pilha antes de zerar; mudar o acesso de uma mesa depois de criada.

**Depende de**: entrega 2, e da 5 para a mesa "Só contas" pública.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Matheus entra com o Google, escolhe o apelido da conta e recebe 15.000 fichas. Cria uma mesa 50/100 "Só contas", leva 5.000 e manda o link. Os amigos entram com suas contas e escolhem quanto levar. Matheus sai com 8.200 fichas, que voltam à carteira. Na tela Carteira ele vê o saldo de 18.200, a entrada e a saída da mesa e quanto falta para a recarga. No dia seguinte, em outro aparelho, entra com o Google, encontra o mesmo saldo e coleta mais 15.000.

### Cenários de aceitação

**Conta**

1. **Dado** uma pessoa sem conta, **quando** entra com o Google pela primeira vez, **então** escolhe um apelido e, ao confirmar, a conta é criada com 15.000 fichas, uma única vez.
2. **Dado** essa primeira entrada, **quando** a pessoa desiste antes de confirmar o apelido, **então** nenhuma conta é criada e nenhum dado do Google fica guardado.
3. **Dado** uma conta existente, **quando** a pessoa entra com o mesmo Google em outro aparelho, **então** encontra o mesmo apelido, saldo e movimentos, sem novas fichas de boas-vindas.
4. **Dado** um apelido já usado por outra conta ou bloqueado pelo filtro, **quando** a pessoa o escolhe, **então** é recusado com o motivo, sem repetir a palavra bloqueada.
5. **Dado** a pessoa abriu um convite e tocou em "entrar com Google", **quando** termina de entrar, cancela ou o Google falha, **então** volta à mesma tela do convite, e no caso de falha vê o aviso e ainda pode jogar como convidada, se a mesa aceitar.
6. **Dado** uma conta aberta, **quando** a pessoa toca em "Sair da conta", **então** o navegador volta a ser de convidado e não mostra mais saldo nem movimentos.
7. **Dado** uma pessoa que não está numa mesa "Só contas", **quando** muda o apelido na Carteira, **então** o novo passa a valer. Sentada numa dessas mesas, a mudança é recusada.

**Recarga**

8. **Dado** uma conta recém-criada, **quando** a pessoa abre a Carteira, **então** vê a próxima recarga para 4 horas depois da criação.
9. **Dado** 4 horas desde a última coleta (ou desde a criação), **quando** ela toca em "Coletar 15.000", **então** o saldo sobe 15.000 e a espera recomeça desse momento.
10. **Dado** três dias sem visitar, **quando** ela volta, **então** pode coletar uma recarga só.
11. **Dado** a recarga disponível em duas abas, **quando** ela coleta nas duas ao mesmo tempo, **então** existe um único movimento, e as duas mostram o mesmo saldo.

**Carteira**

12. **Dado** uma conta aberta, **quando** a pessoa está em qualquer página fora da mesa, **então** vê o saldo no topo, que leva à Carteira. Convidados não veem saldo.
13. **Dado** a Carteira, **quando** ela abre, **então** mostra o saldo, a recarga e os movimentos do mais novo para o mais antigo, cada um com descrição, dia, valor e saldo depois dele.
14. **Dado** fichas numa mesa, **quando** a pessoa abre a Carteira, **então** vê que tem fichas em jogo e o caminho para a mesa. Elas não entram no saldo.

**Mesa "Só contas"**

15. **Dado** uma conta aberta, **quando** a pessoa escolhe "Só contas" em Criar mesa, **então** os controles de bot dão lugar ao aviso de que essas mesas usam a carteira e não aceitam bots, e ela escolhe se a mesa é só com o link ou aparece em "Mesas abertas".
16. **Dado** as mesas públicas desligadas, **quando** ela escolhe "Só contas", **então** a mesa só pode ser com o link.
17. **Dado** uma convidada, **quando** escolhe "Só contas" em Criar mesa ou abre o link de uma mesa assim, **então** é convidada a entrar com o Google, e o servidor recusa criar ou sentar sem conta.
18. **Dado** uma mesa "Só contas" com lugar, **quando** a pessoa escolhe quanto levar, de 40 a 100 big blinds, e senta, **então** o valor sai da carteira e vira a pilha dela, com o apelido da conta.
19. **Dado** um saldo entre 40 e 100 big blinds, **quando** ela escolhe quanto levar, **então** o máximo é o saldo. Com menos de 40, não senta e vê quanto falta e quando vem a próxima recarga.
20. **Dado** o toque em "Sentar" repetido, ou a conexão perdida antes da resposta, **quando** o pedido chega de novo, **então** a entrada é cobrada uma vez só.
21. **Dado** a pessoa sentada, **quando** sai da mesa, **então** a pilha volta à carteira ao fim da mão, uma única vez, como um movimento.
22. **Dado** a pessoa ficou sem fichas na mesa, **quando** escolhe de novo de 40 a 100 big blinds, **então** o valor sai da carteira e ela entra na próxima mão. Antes de zerar, não pode levar mais fichas.
23. **Dado** a pessoa saiu com fichas há menos de 30 min, **quando** volta à mesma mesa, **então** precisa levar pelo menos a pilha com que saiu, mesmo acima de 100 big blinds.
24. **Dado** a pessoa sentada numa mesa "Só contas", **quando** tenta sentar em outra, **então** é recusada, com o nome da mesa atual e o caminho para voltar a ela.
25. **Dado** a mesma conta em dois aparelhos, **quando** abre a mesa em que está sentada, **então** os dois mostram o mesmo lugar.
26. **Dado** a mesa "Só contas", **quando** alguém pede para adicionar um bot, **então** o servidor recusa.

**Ausência, fechamento e falhas**

27. **Dado** uma mesa "Só contas" privada, **quando** alguém fica 30 min seguidos "de fora", sem fichas ou desconectado, **então** sai da mesa e a pilha volta à carteira. Na pública, valem os 5 min da entrega 5.
28. **Dado** uma mão em andamento numa mesa "Só contas" privada, **quando** quem criou fecha a mesa, **então** todos são avisados, a mão termina normalmente e só depois a mesa fecha e cada pilha volta à sua carteira.
29. **Dado** a pessoa sentada, **quando** sai da conta ou a sessão vence, **então** vale a regra de perda de conexão: o lugar e as fichas ficam, e entrar de novo com o Google a devolve ao lugar.
30. **Dado** uma mão em andamento, **quando** o servidor cai e volta, **então** a mão é anulada, as pilhas voltam ao início dela e as carteiras não mudam. Quem sai depois recebe essa pilha.
31. **Dado** o servidor cai no instante em que alguém senta, sai ou coleta, **quando** ele volta, **então** a operação aconteceu por inteiro ou não aconteceu, e repetir o pedido não a duplica.

**Apagar a conta**

32. **Dado** uma pessoa fora de mesas "Só contas", **quando** pede para apagar a conta e confirma, depois de ler que o saldo se perde e não há volta, **então** identificador do Google, e-mail e apelido são apagados e todas as sessões terminam.
33. **Dado** uma pessoa sentada numa mesa "Só contas", **quando** pede para apagar a conta, **então** é recusada, com o caminho para sair da mesa antes.
34. **Dado** uma conta apagada, **quando** a mesma pessoa entra com o Google, **então** começa do zero, como conta nova, com 15.000 fichas.

**Desligar**

35. **Dado** as contas desligadas, **quando** alguém usa o site, **então** não vê entrada com Google, saldo, Carteira nem "Só contas", e o servidor recusa esses pedidos. O jogo de convidado funciona como antes.
36. **Dado** mesas "Só contas" abertas, **quando** o servidor sobe com as contas desligadas, **então** elas fecham, a mão em andamento é anulada e as pilhas voltam às carteiras, que ficam guardadas para quando religar. O mesmo vale para as "Só contas" públicas quando só as mesas públicas são desligadas.

### Casos de borda

- **Voltar em até 30 min sem saldo para a pilha com que saiu** (gastou em outra mesa): é recusado, com o horário em que poderá voltar com a entrada normal.
- **Saiu sem fichas, ou com menos de 40 big blinds**: volta com a entrada normal, de 40 a 100.
- **Saiu com 70 big blinds**: volta com 70 a 100.
- **A mesa enche enquanto a pessoa escolhe quanto levar**: vê "Mesa cheia" e nada é cobrado.
- **Pessoa removida por quem criou, com mão em andamento**: joga a mão até o fim, sai e recebe a pilha. Remover não pode servir para ganhar o pote.
- **Quem pede para sair no meio da mão**: desiste na sua vez, como na entrega 2. O que já apostou fica no pote.
- **Queda do servidor depois de pedir para fechar a mesa**: a mão é anulada, como em toda queda, e a mesa fecha.
- **Mesa fecha com pessoas desconectadas**: a pilha volta à carteira mesmo sem elas.
- **Entrar com o Google sentado como convidado numa mesa comum**: o lugar, o apelido e as fichas da mesa não mudam, e nada vai para a carteira.
- **Conta numa mesa comum**: joga com fichas da mesa. O campo de apelido vem com o da conta e pode ser trocado só naquela mesa.
- **Duas contas novas pedem o mesmo apelido ao mesmo tempo**: uma fica com ele, a outra escolhe outro.
- **Mudança do nome ou do e-mail no Google**: a conta é a mesma, reconhecida pelo identificador do Google.
- **Relógio do aparelho errado**: não muda quando a recarga pode ser coletada.
- **A Carteira falha ao carregar**: mostra o erro e "Tentar de novo", nunca um saldo zero que não é real.
- **Perder de propósito para um amigo**: não há como impedir por completo. As fichas não têm valor real, e nenhuma função de transferência existe.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Ligar e desligar**

- **RF-001**: O sistema DEVE ter uma configuração que liga ou desliga contas e carteira sem nova entrega. O padrão, sem nada configurado, DEVE ser desligada.
- **RF-002**: Com ela desligada, entrada com Google, saldo, Carteira e "Só contas" NÃO DEVEM aparecer, e o servidor DEVE recusar esses pedidos. Contas, saldos e movimentos continuam guardados.
- **RF-003**: Ao subir com as contas desligadas, o servidor DEVE fechar as mesas "Só contas" abertas, anulando a mão em andamento e devolvendo as pilhas às carteiras. Com só as mesas públicas desligadas, faz o mesmo com as "Só contas" públicas.

**Conta e sessão**

- **RF-004**: O sistema DEVE permitir criar e abrir conta só com o Google, a partir do topo das páginas e de "Já tenho conta: entrar com Google" em Entrar na mesa, voltando à página de origem no fim.
- **RF-005**: A conta DEVE ser criada só quando a pessoa confirma o apelido. Cada identidade do Google tem no máximo uma conta, mesmo com pedidos simultâneos.
- **RF-006**: O apelido da conta DEVE ter de 1 a 12 caracteres sem espaços nas pontas, ser único entre as contas (sem diferenciar maiúsculas e acentos) e passar pelo filtro de palavras da entrega 5.
- **RF-007**: O apelido DEVE poder ser mudado na Carteira, menos com a pessoa sentada numa mesa "Só contas". O placar de mesas já jogadas não muda.
- **RF-008**: A conta DEVE continuar aberta no navegador entre visitas, por 30 dias desde o último uso, e poder ser aberta em vários aparelhos. "Sair da conta" vale só para aquele navegador, na hora, também no servidor.
- **RF-009**: Uma tentativa de entrada forjada, repetida ou vencida DEVE ser recusada sem abrir sessão.

**Dados pessoais**

- **RF-010**: O sistema DEVE guardar do Google só o identificador e o e-mail. O nome e a foto do Google NÃO DEVEM ser guardados nem mostrados.
- **RF-011**: E-mail e identificador NÃO DEVEM aparecer para outros jogadores nem em registros do servidor.
- **RF-012**: Um aviso de privacidade em pt-BR DEVE dizer o que é guardado, para quê e como apagar, e estar acessível antes de entrar com o Google e na Carteira.
- **RF-013**: A pessoa DEVE poder apagar a conta na Carteira, com confirmação. Apagar remove na hora identificador, e-mail e apelido, e encerra todas as sessões. Os movimentos ficam sem ligação com a pessoa, com um lançamento final que zera o saldo. No placar das mesas, o apelido vira "Conta apagada".
- **RF-014**: O sistema DEVE recusar apagar uma conta sentada numa mesa "Só contas".

**Carteira e recarga**

- **RF-015**: Todo ganho ou gasto da carteira DEVE ser um lançamento que nunca é alterado nem removido. O saldo DEVE ser sempre a soma dos lançamentos e nunca ficar negativo.
- **RF-016**: Cada lançamento DEVE acontecer no máximo uma vez por operação, mesmo com pedido repetido, simultâneo ou reenviado depois de uma queda.
- **RF-017**: A conta nova DEVE receber 15.000 fichas, uma vez.
- **RF-018**: A pessoa DEVE poder coletar 15.000 fichas quando se passaram 4 horas desde a última coleta ou, na primeira, desde a criação da conta. Recargas não coletadas não se acumulam. Ter fichas em jogo não impede coletar.
- **RF-019**: O horário da recarga DEVE ser decidido pelo relógio do servidor. A tela mostra o tempo que falta e o horário local, e o botão aparece quando a espera acaba, sem recarregar.
- **RF-020**: A Carteira DEVE mostrar saldo, recarga, fichas em jogo com o caminho para a mesa e todos os movimentos, dos mais novos aos mais antigos, carregando os antigos aos poucos.
- **RF-021**: Os movimentos DEVEM ser: boas-vindas, recarga, entrada na mesa e saída da mesa, os dois últimos com o nome da mesa.
- **RF-022**: O saldo no topo e na Carteira DEVEM mudar juntos depois de uma coleta, uma entrada ou uma saída.
- **RF-023**: Nenhuma tela ou pedido ao servidor DEVE permitir comprar, vender, transferir ou sacar fichas. A Carteira DEVE dizer que as fichas são fictícias.

**Criar e entrar na mesa "Só contas"**

- **RF-024**: Quem tem conta DEVE poder criar uma mesa "Só contas", só com o link ou, com as mesas públicas ligadas, também em "Mesas abertas". Nome, blinds e lugares são os da mesa comum.
- **RF-025**: A mesa "Só contas" DEVE recusar convidados e bots, em qualquer pedido.
- **RF-026**: Em "Mesas abertas", a mesa "Só contas" DEVE ser identificada como tal. Os limites, a lista, o filtro e as regras de `host` da entrega 5 valem para ela, contando a conta como a pessoa.
- **RF-027**: Entrar na mesa "Só contas" DEVE mostrar o saldo e deixar escolher um valor inteiro de 40 a 100 big blinds, limitado pelo saldo. O apelido é o da conta, sem campo para mudar.
- **RF-028**: Sentar e debitar a carteira DEVEM ser uma operação só: ou as duas coisas acontecem, ou nenhuma. O mesmo vale para deixar o lugar e creditar a pilha.
- **RF-029**: Quem ficou sem fichas DEVE poder levar de novo de 40 a 100 big blinds, quantas vezes o saldo deixar. Com fichas na mesa, NÃO DEVE poder levar mais.
- **RF-030**: Quem volta à mesma mesa em até 30 min depois de sair com 40 big blinds ou mais DEVE levar pelo menos a pilha com que saiu. Se ela passa de 100 big blinds, leva exatamente ela. Vale também para saída por ausência.
- **RF-031**: Uma conta DEVE estar sentada em no máximo uma mesa "Só contas" por vez. Mesas comuns privadas não contam. Uma "Só contas" pública conta também no limite de uma mesa pública por vez.

**Jogar, sair e fechar**

- **RF-032**: O lugar na mesa "Só contas" DEVE pertencer à conta, não ao navegador. Sair da conta ou perder a sessão tem o efeito de perder a conexão.
- **RF-033**: Ao sair, ser removido, perder o lugar por ausência ou a mesa fechar, a pilha DEVE voltar à carteira ao fim da mão, uma única vez, com a pessoa conectada ou não.
- **RF-034**: Na "Só contas" privada, quem fica 30 min seguidos ausente DEVE sair da mesa. A contagem segue RF-023 da entrega 5. Na pública, valem os tempos da entrega 5.
- **RF-035**: Na "Só contas" privada, fechar a mesa ou remover uma pessoa DEVE esperar o fim da mão em andamento, que continua sem mudança. Depois do pedido de fechar, nenhuma mão nova começa.
- **RF-036**: Só uma queda ou reinício do servidor DEVE anular uma mão na mesa "Só contas". As pilhas voltam ao início da mão, sem lançamento na carteira.
- **RF-037**: O placar da mesa "Só contas" DEVE funcionar como o da mesa comum, com as entradas de cada um, e somar zero.

**Separação e conservação**

- **RF-038**: Mesas comuns DEVEM usar sempre fichas da mesa e NÃO DEVEM gerar lançamento na carteira, inclusive com contas sentadas.
- **RF-039**: Em qualquer momento, a soma dos saldos das carteiras com as fichas nas mesas "Só contas" DEVE ser igual ao total de boas-vindas e recargas menos os saldos encerrados ao apagar contas.
- **RF-040**: Nenhuma mensagem, erro ou registro novo DEVE conter carta que o destinatário não possa ver, nem o saldo da carteira de outra pessoa.

**Geral**

- **RF-041**: Valor de boas-vindas, valor e intervalo da recarga, mínimo e máximo da entrada, prazo para voltar com a mesma pilha, limite de ausência e duração da sessão DEVEM ser configuráveis no servidor.
- **RF-042**: As telas novas DEVEM funcionar no celular e no computador, com textos em pt-BR, nomes acessíveis nos controles e estados de carregando, vazio e erro.

### Entidades-chave

- **Account**: uma pessoa com conta: `google_subject` (identificador do Google), `email`, `nickname`, `created_at`. Tem sessões e lançamentos.
- **Session**: uma conta aberta num navegador: `account`, `last_used_at`, `expires_at`.
- **WalletEntry**: um lançamento imutável: `account`, `kind` (`welcome`, `refill`, `table_buy_in`, `table_cash_out`, `account_closed`), `amount` (com sinal), `balance_after`, `table` (se houver), `idempotency_key`, `created_at`.
- **Refill**: situação da recarga, calculada do último lançamento: `available`, `next_at`.
- **Table**: a das entregas anteriores, com `chip_kind` (`table`, `wallet`), separado de `visibility` (`private`, `public`), e `closing` (fechamento pedido, esperando o fim da mão).
- **TablePlayer**: o das entregas anteriores. Na mesa "Só contas", é uma `Account` em vez de um `Guest`, e guarda `left_at` e a pilha final, para a regra de volta em 30 min.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Critérios do roadmap (entrega 6):

- [x] Entrar com Google cria a conta com 15.000 fichas, uma única vez.
- [x] A recarga só pode ser coletada 4 horas depois da anterior, sem acumular, e cliques simultâneos geram um único lançamento.
- [x] A Carteira mostra saldo e movimentos conforme `design/screens/wallet.md`.
- [x] Mesa "Só contas" cobra a entrada escolhida, entre 40 e 100 big blinds, e devolve o stack ao sair, inclusive depois de queda do servidor.
- [x] Teste de conservação entre carteiras e mesas com muitas mãos, entradas e saídas.
- [x] Mesa "Só contas" recusa bots e convidados.
- [x] Nenhuma tela ou rota permite comprar, vender, transferir ou sacar fichas.

Decisões desta spec, cada uma com teste automático:

- [x] Sem nada configurado, as contas ficam desligadas, e subir desligado fecha as mesas "Só contas" e devolve as pilhas às carteiras.
- [x] Queda do servidor em cada passo entre carteira e mesa (sentar, novo stack, sair, fechar) deixa a operação inteira ou nenhuma, e repetir não duplica.
- [x] Pedidos simultâneos de criar conta, coletar, sentar e sair geram um único lançamento cada, e o saldo nunca fica negativo.
- [x] A primeira recarga só sai 4 horas depois da criação da conta (testado com relógio controlado).
- [x] Apelido repetido entre contas ou bloqueado é recusado, e não muda com a pessoa sentada numa mesa "Só contas".
- [x] A mesa "Só contas" pública aparece na lista identificada, e só pode ser criada com as mesas públicas ligadas.
- [x] Levar mais fichas é recusado enquanto a pilha não zera.
- [x] Voltar em até 30 min exige a pilha com que a pessoa saiu; depois disso, vale a entrada normal.
- [x] Uma conta não senta em duas mesas "Só contas" ao mesmo tempo.
- [x] Ausente por 30 min na "Só contas" privada sai da mesa, e a pilha volta à carteira.
- [x] Fechar a mesa ou remover alguém no meio de uma mão "Só contas" não anula nem altera a mão.
- [x] Sair da conta mantém o lugar, e entrar de novo, também em outro aparelho, devolve a pessoa a ele.
- [x] Conta sentada numa mesa comum não gera lançamento na carteira.
- [x] Apagar a conta remove identificador, e-mail e apelido, é recusado com a pessoa sentada, e a mesma pessoa pode começar do zero.
- [x] Entrada com Google forjada, repetida ou vencida é recusada, e sessão vencida não acessa a carteira.
- [x] E-mail, identificador do Google e saldo alheio não aparecem em mensagens a outros jogadores nem em registros.

Entrega:

- [x] Teste de ponta a ponta com duas contas e um Google simulado: entram, sentam numa mesa "Só contas", jogam uma mão, saem e conferem saldo e movimentos.
- [x] Convidados sem regressão: os testes das entregas 2 a 5 continuam passando.
- [ ] CI verde.

**Condições para ligar em produção** (não impedem o merge):

- [ ] A resposta do advogado sobre idade (ECA Digital) e dados pessoais (LGPD) está registrada em `docs/`.
- [ ] O aviso de privacidade está publicado, com o texto conferido.

---

## Esclarecimentos

### Sessão 2026-12-23 (no `/specify`)

- P: A mesa "Só contas" é privada ou pública? → R: as duas; a segunda escolha aparece ao marcar "Só contas".
- P: Quando levar mais fichas para a mesa? → R: só quando zerar.
- P: Sair com lucro e voltar com a entrada mínima? → R: em até 30 min, volta com pelo menos a pilha com que saiu.
- P: E quem fica ausente na "Só contas" privada? → R: sai após 30 min, e a pilha volta à carteira. Na pública, 5 min.
- P: Quantas mesas "Só contas" ao mesmo tempo? → R: uma.
- P: Fechar a mesa no meio de uma mão? → R: fecha ao fim da mão.
- P: Com que nome a conta aparece? → R: apelido fixo da conta, único entre as contas.
- P: E numa mesa comum? → R: o campo vem preenchido com o apelido da conta e pode ser trocado só ali.
- P: Quando mudar o apelido? → R: quando quiser, menos sentado numa mesa "Só contas".
- P: Quando sai a primeira recarga? → R: 4 horas depois de criar a conta.
- P: E quem apaga a conta e volta? → R: começa do zero, com 15.000 fichas.
- P: Apagar a conta sentado à mesa? → R: recusado; precisa sair antes.
- P: Sair da conta sentado à mesa? → R: conta como queda de conexão; o lugar fica.
- P: Como chega à produção? → R: desligado por padrão; ligar depende do aviso de privacidade e da resposta do advogado.
- P: O que é DONE? → R: critérios do roadmap, um teste para cada decisão, ponta a ponta com duas contas, sem regressão e CI verde.

**Premissas derivadas dessas respostas, não perguntadas**: remover alguém também espera o fim da mão, pelo mesmo motivo de fechar a mesa (RF-035); a conta só nasce ao confirmar o apelido (RF-005); o apelido da conta passa pelo filtro de palavras (RF-006); a sessão dura 30 dias desde o último uso (RF-008); o nome do Google não é guardado, embora o roadmap o previsse, porque nada o usa (RF-010); ao apagar a conta, os movimentos ficam anônimos e o saldo é encerrado com um lançamento (RF-013).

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
