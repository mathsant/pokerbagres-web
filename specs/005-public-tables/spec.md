# Especificação de Feature: Mesas públicas

**Branch**: `feat/public-tables`
**Criado em**: 2026-12-23
**Status**: Rascunho
**Entrada**: descrição original do usuário: "próxima spec - public-tables" (texto completo em `docs/roadmap.md`, entrega 5, "Texto para o /specify")

## Contexto

Nem sempre o grupo está completo, e jogar com outras pessoas ajuda a encher a mesa. Esta entrega deixa quem cria uma mesa abri-la a qualquer pessoa e mostra essas mesas no Início, para sentar sem convite e sem conta. O jogo em si não muda: tudo o que as entregas 2, 3 e 4 definem (`specs/002-private-table`, `specs/003-table-bots`, `specs/004-table-experience`) vale na mesa pública, menos o que esta spec altera.

Três princípios guiam a entrega:

- **Desligada até segunda ordem.** As mesas públicas só abrem em produção depois da resposta de um advogado sobre as regras de idade do ECA Digital. Até lá ficam desligadas por configuração, e ligar é uma decisão registrada, não um efeito do deploy.
- **Ninguém manda em desconhecidos.** Quem cria a mesa pública cuida dos bots, mas não expulsa pessoas nem encerra o jogo delas.
- **A lista mostra mesas vivas.** Quem escolhe uma mesa na lista encontra alguém lá e um lugar de verdade.

**Fica fora**: busca e filtros além de "Só com lugar vago"; ranking público; denúncia com moderação humana; votação para expulsar; espectadores; mudar uma mesa de privada para pública, ou o contrário, depois de criada; "Só contas", login e verificação de idade.

**Depende de**: entregas 2, 3 e 4. Se o advogado exigir conta ou verificação de idade, a ordem com a entrega 6 é revista.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Matheus quer jogar, mas o grupo não apareceu. Cria uma mesa de 6 lugares, escolhe "Qualquer pessoa", põe 3 bots e senta. A mesa passa a aparecer em "Mesas abertas". Uma pessoa que ele não conhece abre o site, vê a mesa com lugar, toca em "Sentar", escolhe um apelido e entra na próxima mão. Outras chegam, e os bots cedem os lugares. Matheus vai embora, e quem está sentado há mais tempo passa a cuidar dos bots. Alguém larga o celular e, 5 minutos depois, o lugar vaga. Quando a última pessoa sai, a mesa some da lista e fecha sozinha.

### Cenários de aceitação

**Criar**

1. **Dado** as mesas públicas ligadas, **quando** a pessoa abre "Criar mesa", **então** vê "Quem pode entrar" com "Só com o link" (já escolhida) e "Qualquer pessoa".
2. **Dado** "Qualquer pessoa" escolhida, **quando** ela cria a mesa, **então** recebe link e código como na mesa privada, e eles também servem para entrar.
3. **Dado** uma pessoa com uma mesa pública aberta criada por ela, **quando** tenta criar outra, **então** é recusada com uma mensagem clara, e ainda pode criar mesa privada.
4. **Dado** 5 mesas públicas abertas criadas do mesmo endereço de internet, **quando** outra pessoa nesse endereço tenta criar mais uma, **então** é recusada com uma mensagem clara, e ainda pode criar mesa privada.

**Achar e sentar**

5. **Dado** uma mesa pública com pelo menos uma pessoa sentada e conectada, **quando** alguém abre o Início, **então** a vê em "Mesas abertas", com nome, blinds, total de lugares, pessoas e bots.
6. **Dado** uma mesa pública recém-criada em que ninguém sentou, **quando** alguém abre o Início, **então** ela não aparece.
7. **Dado** a lista aberta, **quando** um lugar ocupa ou vaga, ou uma mesa entra ou sai da lista, **então** a tela mostra a mudança em até 5 s, sem recarregar.
8. **Dado** uma mesa com todos os lugares ocupados, sendo parte por bots que podem ceder o lugar, **quando** aparece na lista, **então** tem "Sentar" e passa no filtro "Só com lugar vago".
9. **Dado** uma mesa em que mais ninguém consegue sentar, **quando** aparece na lista, **então** mostra "Cheia" no lugar de "Sentar", e some com o filtro ligado.
10. **Dado** uma mesa da lista com lugar, **quando** a pessoa toca em "Sentar", **então** vai para "Entrar na mesa", cujo texto não diz que alguém a chamou, escolhe um apelido e senta com 100 big blinds, como na mesa privada.
11. **Dado** a mesa encheu ou fechou depois que a lista foi mostrada, **quando** a pessoa toca em "Sentar", **então** vê "Mesa cheia" ou que a mesa fechou, com o caminho de volta ao Início.
12. **Dado** nenhuma mesa para mostrar, **quando** a pessoa abre o Início, **então** vê um aviso de que não há mesas abertas e o convite a criar uma. Se foi o filtro que escondeu todas, o aviso diz isso.

**Um lugar por pessoa**

13. **Dado** uma pessoa sentada numa mesa pública, **quando** tenta sentar de novo na mesma mesa, em outra aba, **então** volta ao lugar que já tem.
14. **Dado** uma pessoa sentada (ou esperando o lugar de um bot) numa mesa pública, **quando** tenta sentar em outra mesa pública, **então** é recusada, com o nome da mesa em que está e o caminho para voltar a ela. Mesas privadas não contam.

**Apelidos e nomes**

15. **Dado** uma mesa pública, **quando** alguém tenta sentar com um apelido bloqueado, **então** é recusado com "Escolha outro apelido", sem repetir a palavra.
16. **Dado** "Qualquer pessoa" escolhida, **quando** a mesa tem um nome bloqueado, **então** a criação é recusada com "Escolha outro nome para a mesa".
17. **Dado** uma mesa privada, **quando** alguém usa o mesmo apelido ou nome, **então** nada muda em relação à entrega 2.

**Quem cuida dos bots**

18. **Dado** a mesa pública, **quando** quem cuida dos bots está nela, **então** adiciona, muda o nível e remove bots como a criadora da mesa privada, mas não vê "Remover" nas pessoas nem "Fechar mesa", e o servidor recusa esses pedidos.
19. **Dado** quem cuida dos bots sai da mesa ou perde o lugar por ausência, **quando** há outras pessoas sentadas, **então** a que está sentada há mais tempo passa a cuidar deles, vê um aviso disso, e o controle não volta a quem saiu.
20. **Dado** quem cuida dos bots só perde a conexão, **quando** ainda tem o lugar, **então** o controle continua com ele.

**Ausentes e mesa vazia**

21. **Dado** uma pessoa "de fora", sem fichas ou desconectada numa mesa pública, **quando** completa 5 min seguidos assim, **então** sai da mesa como em "Sair da mesa": o lugar vaga e a pilha final fica no placar. Se ainda está com a página aberta, vê o motivo e pode sentar de novo, se houver lugar.
22. **Dado** essa pessoa voltou ao jogo antes dos 5 min, **quando** fica ausente outra vez, **então** a contagem recomeça do zero.
23. **Dado** uma mesa pública sem nenhuma pessoa sentada e conectada, **quando** se passam 5 min, **então** ela fecha sozinha, mesmo com bots.

**Desligar**

24. **Dado** as mesas públicas desligadas, **quando** alguém usa o site, **então** não vê "Mesas abertas" nem "Qualquer pessoa", e o servidor recusa listar e criar mesa pública. As mesas privadas funcionam como antes.
25. **Dado** mesas públicas abertas, **quando** o servidor sobe com elas desligadas, **então** todas fecham: a mão em andamento é anulada, quem voltar à mesa vê o placar final, e o convite deixa de funcionar.

### Casos de borda

- **Criador que nunca senta**: se outra pessoa senta pelo link antes dele, ela passa a cuidar dos bots. Se ninguém senta em 5 min, a mesa fecha.
- **Quem cuida dos bots sai e não há mais ninguém sentado**: a próxima pessoa a sentar passa a cuidar deles.
- **Criador saiu, mas a mesa continua com outras pessoas**: ela ainda conta no limite dele até fechar.
- **Quem já está numa mesa pública cria outra**: se o limite deixar, a mesa é criada, mas é preciso sair da primeira para sentar nela.
- **Pessoa ativa sozinha, esperando jogadores**: não está ausente e mantém o lugar. A mesa continua na lista.
- **Quem alterna entre ausências** (sem fichas, depois desconectado): a contagem é uma só e segue até a pessoa voltar a estar conectada, com fichas e no jogo.
- **Os 5 min de ausência acabam durante uma mão**: vale a regra de "Sair da mesa": desiste na sua vez, e o lugar vaga ao fim da mão.
- **Última pessoa cai**: a mesa some da lista na hora. Se ela volta antes de 5 min, retoma o lugar, e a mesa reaparece.
- **Duas pessoas disputam o último lugar**: uma senta, a outra vê "Mesa cheia".
- **Dois pedidos de criação ao mesmo tempo**: só passam os que cabem no limite.
- **Servidor cai e volta, com as mesas ligadas**: as mesas públicas voltam como as privadas, com quem cuida dos bots. As contagens de 5 min recomeçam.
- **Outro navegador ou aba anônima**: conta como outra pessoa. O limite por endereço é a proteção contra criação em massa. Não há proteção contra a mesma pessoa sentar com dois navegadores.
- **Alguém perturba**: dá para silenciar as reações dele (entrega 4) ou trocar de mesa. Não há expulsão.
- **Palavra comum que contém um termo bloqueado**: é aceita.
- **Apelido igual a nome de bot ou de alguém sentado**: recusado, como nas entregas 2 e 3.
- **A lista falha ao carregar**: o Início mostra o erro só nessa seção, com "Tentar de novo". Criar mesa e entrar por convite continuam funcionando.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Ligar e desligar**

- **RF-001**: O sistema DEVE ter uma configuração que liga ou desliga as mesas públicas sem nova entrega. O padrão, sem nada configurado, DEVE ser desligada.
- **RF-002**: Com ela desligada, "Mesas abertas" e "Qualquer pessoa" NÃO DEVEM aparecer, e o servidor DEVE recusar listar e criar mesa pública.
- **RF-003**: Ao subir com ela desligada, o servidor DEVE fechar toda mesa pública aberta, anulando a mão em andamento e guardando o placar final, como no fechamento da entrega 2.
- **RF-004**: A configuração NÃO DEVE mudar nada nas mesas privadas.

**Criar**

- **RF-005**: Com as mesas públicas ligadas, "Criar mesa" DEVE oferecer "Só com o link" (padrão) e "Qualquer pessoa". O acesso não muda depois de criada a mesa.
- **RF-006**: A mesa pública DEVE usar sempre fichas da mesa, com os mesmos blinds, lugares, stack inicial e bots da mesa privada, e ter link e código que também funcionam.
- **RF-007**: Cada pessoa DEVE ter no máximo 1 mesa pública aberta criada por ela, e cada endereço de internet, no máximo 5. O excesso é recusado com mensagem que diz o motivo.
- **RF-008**: O endereço de quem criou DEVE ser guardado só para o limite, apagado quando a mesa fecha, e nunca mostrado a ninguém nem escrito em registros.

**Lista**

- **RF-009**: O Início DEVE mostrar em "Mesas abertas" toda mesa pública aberta com pelo menos uma pessoa sentada e conectada, e nenhuma outra. Mesas privadas NÃO DEVEM aparecer nunca.
- **RF-010**: Cada linha DEVE mostrar nome, blinds, total de lugares, número de pessoas e número de bots, distinguindo pessoas de bots. A lista NÃO DEVE trazer apelidos nem cartas.
- **RF-011**: A linha DEVE ter "Sentar" quando uma pessoa consegue sentar, em lugar vago ou no de um bot que cede o lugar (RF-021 da entrega 3), e "Cheia" quando não.
- **RF-012**: "Só com lugar vago" DEVE esconder as mesas "Cheia" e só elas. Começa desligado.
- **RF-013**: A lista DEVE vir com as mesas em que dá para sentar primeiro; entre elas, as com mais pessoas; no empate, as mais novas.
- **RF-014**: Com o Início aberto, a lista DEVE refletir qualquer mudança em até 5 s, sem recarregar.
- **RF-015**: A lista DEVE ter estados próprios para carregando, vazia, vazia por causa do filtro e erro.

**Sentar**

- **RF-016**: "Sentar" DEVE levar a "Entrar na mesa", com as regras da entrega 2. Numa mesa pública, o texto NÃO DEVE dizer que alguém convidou a pessoa.
- **RF-017**: Uma pessoa DEVE ocupar no máximo um lugar por mesa e estar em no máximo uma mesa pública por vez, contando a espera pelo lugar de um bot. A recusa DEVE dar o caminho para a mesa em que ela está.

**Filtro de palavras**

- **RF-018**: O servidor DEVE recusar apelidos em mesa pública e nomes de mesa pública que contenham um termo de uma lista de bloqueio, que PODE ser ajustada sem nova entrega. Mesas privadas não passam pelo filtro.
- **RF-019**: A comparação DEVE ignorar maiúsculas, acentos, letras repetidas, separadores entre as letras e trocas comuns de letra por número ou símbolo (como 4 e @ por "a"). Um termo só bloqueia como palavra inteira ou quando é o texto todo, para não recusar palavras comuns que o contêm.

**Quem cuida dos bots**

- **RF-020**: Numa mesa pública, uma pessoa (`host`) DEVE cuidar dos bots, com os poderes de RF-003 a RF-008 da entrega 3. No início é quem criou a mesa.
- **RF-021**: O servidor DEVE recusar, em mesa pública, pedidos para remover uma pessoa ou fechar a mesa, venham de quem vierem, e a tela NÃO DEVE oferecer essas opções.
- **RF-022**: Quando o `host` deixa o lugar, o controle DEVE passar à pessoa sentada há mais tempo, que é avisada, e não volta sozinho. Sem ninguém sentado, ou se o criador ainda não sentou, passa à próxima pessoa que sentar. Perder a conexão sem perder o lugar não transfere.

**Ausência e fechamento**

- **RF-023**: Numa mesa pública, quem fica 5 min seguidos ausente ("de fora", sem fichas ou desconectado, em qualquer combinação) DEVE sair da mesa, com o efeito de "Sair da mesa" (RF-031 da entrega 2), e ver o motivo se ainda está na página. Pode sentar de novo com stack novo, na mesma linha do placar.
- **RF-024**: Uma mesa pública sem nenhuma pessoa sentada e conectada por 5 min DEVE fechar sozinha. Bots não contam.
- **RF-025**: Nas mesas privadas, a ausência sem limite e o fechamento em 30 min NÃO DEVEM mudar.

**Geral**

- **RF-026**: Os limites de mesas, o tempo de ausência e o tempo de fechamento da mesa pública DEVEM ser configuráveis no servidor, separados dos da mesa privada.
- **RF-027**: As fichas DEVEM se conservar e o placar DEVE somar zero com saídas por ausência e com o fechamento das mesas ao desligar.
- **RF-028**: Nenhuma mensagem, erro ou registro novo DEVE conter carta que o destinatário não possa ver.
- **RF-029**: O acesso da mesa e o `host` atual DEVEM ser salvos com o estado da mesa e sobreviver à queda do servidor.
- **RF-030**: As telas novas DEVEM funcionar no celular e no computador, com os textos em pt-BR e nomes acessíveis nos controles.

### Entidades-chave

- **Table**: a das entregas 2 e 3, com `visibility` (`private`, `public`), `creator` (quem criou, para o limite), `host` (quem cuida dos bots agora; na mesa privada, é sempre quem criou) e `creator_address` (só na pública, enquanto está aberta).
- **PublicTableListing**: visão calculada de uma mesa na lista: `name`, `blinds`, `seat_count`, `people_count`, `bot_count`, `can_sit`, e o necessário para chegar a "Entrar na mesa". Não é guardada.
- **TablePlayer**: o da entrega 2, com `seated_at` (para saber quem está sentado há mais tempo) e `absent_since` (início da ausência atual, se houver).
- **BlockedTerm**: termo da lista de bloqueio de apelidos e nomes.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Critérios do roadmap (entrega 5):

- [x] Com a configuração ligada, uma mesa "Qualquer pessoa" aparece na lista, e alguém sem convite senta nela.
- [x] Com a configuração desligada, a lista e a opção não aparecem, e o servidor recusa o pedido.
- [x] "Só com lugar vago" filtra certo, e a lista se atualiza em até 5 s quando um lugar ocupa ou vaga.
- [x] Apelido bloqueado pelo filtro é recusado com mensagem clara.
- [x] Uma sessão não ocupa dois lugares na mesma mesa.
- [x] Mesa pública vazia fecha sozinha no tempo configurado.

Decisões desta spec, cada uma com teste automático:

- [x] Sem nada configurado, as mesas públicas ficam desligadas, e subir desligado fecha as que estavam abertas, com o placar final.
- [x] A lista só mostra mesas públicas com pessoa sentada e conectada, e nunca uma mesa privada.
- [x] Mesa ocupada por bots que cedem o lugar aparece com "Sentar" e passa no filtro.
- [x] Os limites de 1 mesa por pessoa e 5 por endereço valem também com pedidos simultâneos.
- [x] Uma pessoa não senta em duas mesas públicas ao mesmo tempo.
- [x] Nome de mesa pública bloqueado é recusado; palavra comum que contém um termo é aceita; a mesa privada não passa pelo filtro.
- [x] Em mesa pública, remover pessoa e fechar a mesa são recusados, até para o `host`.
- [x] O controle dos bots passa a quem está sentado há mais tempo quando o `host` sai, e não quando ele só cai.
- [x] Ausente por 5 min perde o lugar, e a conservação de fichas continua valendo (testado com relógio controlado).

Entrega:

- [x] Teste de ponta a ponta com duas pessoas: uma cria a mesa pública e senta, a outra a acha na lista, senta sem convite, e as duas jogam uma mão.
- [x] Mesas privadas sem regressão: os testes das entregas 2 a 4 continuam passando.
- [ ] CI verde.

**Condição para ligar em produção** (não impede o merge):

- [ ] A resposta do advogado sobre o ECA Digital está registrada em `docs/` antes de ligar a configuração em produção.

---

## Esclarecimentos

### Sessão 2026-12-23 (no `/specify`)

- P: Que poderes tem quem criou a mesa pública? → R: só os bots; não remove pessoas nem fecha a mesa.
- P: E quando quem criou sai? → R: o controle passa à pessoa sentada há mais tempo e não volta. Só desconectar não transfere.
- P: Quando a mesa aparece na lista? → R: com pelo menos uma pessoa sentada e conectada.
- P: O que acontece com quem fica ausente? → R: perde o lugar após 5 min "de fora", sem fichas ou desconectado.
- P: Quando a mesa pública fecha? → R: 5 min sem ninguém conectado, separado dos 30 min da privada.
- P: Quantas mesas públicas abertas? → R: 1 por pessoa e 5 por endereço de internet.
- P: Onde vale o filtro de palavras? → R: apelido e nome da mesa, só nas mesas públicas.
- P: Como a lista mostra uma mesa cheia com bots? → R: bot conta como vaga; "Cheia" só quando ninguém consegue sentar.
- P: E as mesas abertas quando se desliga a configuração? → R: fecham quando o servidor sobe desligado.
- P: Dá para estar em várias mesas públicas? → R: não, uma por vez; privadas não contam.
- P: O que é DONE? → R: critérios do roadmap, um teste para cada decisão, ponta a ponta com duas pessoas, sem regressão e CI verde. A resposta do advogado bloqueia só ligar em produção.

**Premissas derivadas dessas respostas, não perguntadas**: a lista se atualiza em até 5 s; a ordem da lista (RF-013); o controle passa a quem sentar se o criador ainda não sentou (RF-022); "sem ninguém conectado" conta só quem está sentado (RF-024); o endereço é apagado quando a mesa fecha (RF-008); o filtro compara palavras inteiras (RF-019).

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
