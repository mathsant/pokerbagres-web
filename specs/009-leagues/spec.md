# Especificação de Feature: Ligas

**Branch**: `feat/leagues`
**Criado em**: 2026-12-24
**Status**: Rascunho
**Entrada**: descrição original do usuário: "segue com o /specify da spec de leagues, vou me ausentar, ou seja, decida por mim as questoes da spec" (texto completo em `docs/roadmap.md`, entrega 8, "Texto para o /specify")

## Contexto

Muitos grupos fazem uma noite fixa de poker e querem saber quem é o melhor ao longo do tempo. A liga dá a esse grupo uma temporada de partidas marcadas, com ranking por pontos. Cada partida é um torneio de uma mesa no formato do Sit & Go, mas sem entrada e sem prêmio.

Quatro princípios guiam a entrega:

- **Ninguém fica de fora por saldo.** Nada da liga toca na carteira.
- **A partida não trava.** Quem confirmou e não apareceu não impede os outros de jogar, e quem se ausenta no meio também não.
- **Todo empate tem regra.** A pontuação e o desempate são públicos e sempre os mesmos.
- **Desligado até segunda ordem**, como as entregas 5 a 7.

**Fica fora**: ranking público entre ligas; aviso por e-mail ou celular; partida com mais de uma mesa; prêmio em fichas; bots e convidados; assistir a uma partida que não se jogou; mais de um organizador; editar uma partida marcada (cancela-se e marca-se outra).

**Depende de**: entregas 6 e 7.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Duda cria a "Liga dos Bagres", com 8 partidas, e manda o convite no grupo. Os amigos entram com suas contas. Duda marca a primeira para terça às 21h, e cinco tocam em "Vou jogar". Na terça, quatro estão com o site aberto às 21h, e um não aparece. Às 21h10 a partida começa com os quatro. No fim, o vencedor soma 6 pontos, o segundo 2, o terceiro 1 e o último 0, e o ranking muda na hora.

### Cenários de aceitação

**Liga e convite**

1. **Dado** uma conta aberta, **quando** a pessoa cria uma liga com nome e número de partidas, **então** vira membro e organizadora, com a temporada 1 aberta.
2. **Dado** o link de convite, **quando** alguém com conta o abre e aceita, **então** vira membro. Aceitar de novo não muda nada.
3. **Dado** o link de convite, **quando** alguém sem conta aberta o abre, **então** vê o nome da liga e o caminho para entrar, e volta ao convite depois.
4. **Dado** o convite trocado pela organizadora, **quando** alguém usa o antigo, **então** é recusado.
5. **Dado** um membro removido, **quando** usa o convite que já tinha, **então** é recusado, porque remover troca o convite.
6. **Dado** alguém que não é membro, **quando** tenta abrir a liga, **então** recebe a mesma resposta de uma liga que não existe.

**Partidas e presença**

7. **Dado** uma vaga na temporada, **quando** a organizadora marca uma partida no futuro, **então** todos a veem no horário do próprio aparelho.
8. **Dado** uma partida marcada, **quando** um membro toca em "Vou jogar", **então** o contador sobe; tocar de novo desfaz.
9. **Dado** 6 confirmados, **quando** o sétimo tenta confirmar, **então** é recusado com o motivo.
10. **Dado** um membro comum, **quando** tenta marcar, cancelar, remover, trocar o convite ou encerrar a temporada, **então** o servidor recusa.

**Início**

11. **Dado** todos os confirmados presentes (2 ou mais), **quando** chega a hora, **então** a partida começa.
12. **Dado** um confirmado ausente, **quando** ele chega dentro dos 10 min de tolerância, **então** a partida começa na chegada dele.
13. **Dado** um confirmado que não apareceu, **quando** acabam os 10 min, **então** a partida começa com os presentes, se forem 2 ou mais, e ele aparece como "faltou", sem pontos.
14. **Dado** menos de 2 presentes, **quando** acabam os 10 min, **então** a partida não acontece, não conta na temporada e a organizadora pode marcar outra.
15. **Dado** a partida começando, **quando** um jogador está em outra página do site, **então** vai para a mesa; se está sentado em outra mesa, recebe o aviso com som.

**Partida**

16. **Dado** a partida, **quando** ela começa, **então** segue as fichas, os blinds e a ausência do Sit & Go, sem bots, e nenhum lançamento é criado em carteira alguma.
17. **Dado** todos os que restam ausentes, **quando** a mão termina, **então** a partida segue sozinha até ter um vencedor, sem pausar.
18. **Dado** o servidor cai no meio, **quando** volta, **então** a partida retoma da última mão completa, como no Sit & Go.

**Pontos e ranking**

19. **Dado** partidas de 2 a 6 pessoas, **quando** terminam, **então** cada um ganha 1 ponto por adversário que terminou atrás, e o vencedor ganha 3 a mais.
20. **Dado** dois eliminados empatados na posição, **quando** os pontos são contados, **então** nenhum pontua pelo outro.
21. **Dado** dois membros com os mesmos pontos, **quando** o ranking é montado, **então** decide o número de vitórias, depois o de segundos lugares, de terceiros e assim por diante; se tudo for igual, dividem a posição.
22. **Dado** uma partida terminada, **quando** um membro abre a liga, **então** vê o ranking, as últimas 3 posições de cada um e o vencedor da partida.

**Temporada**

23. **Dado** a última partida da temporada terminada, **quando** alguém abre a liga, **então** vê a temporada encerrada, com o campeão, e a organizadora pode começar outra.
24. **Dado** a temporada em curso, sem partida sendo jogada, **quando** a organizadora a encerra, **então** as partidas marcadas são canceladas e vale o ranking do momento.

**Ligar e desligar**

25. **Dado** as ligas desligadas, **quando** alguém usa o site, **então** não vê a aba, e o servidor recusa esses pedidos.
26. **Dado** uma partida de liga em andamento, **quando** o servidor sobe com as ligas desligadas, **então** ela é cancelada, sem pontos, e deixa de contar.

### Casos de borda

- **Um só confirmado na hora**: a tolerância corre, e outros membros ainda podem confirmar e fazer a partida começar.
- **Ninguém confirmado**: a partida não acontece ao fim da tolerância.
- **O servidor estava fora do ar na hora marcada**: ao voltar, a tolerância recomeça. Se voltou mais de 1 h depois da hora, a partida não acontece.
- **Quem está presente mas não age**: joga como ausente, com as regras do Sit & Go.
- **Pessoa num Sit & Go na hora da partida**: joga os dois. A partida de liga não conta no limite de um Sit & Go por vez.
- **Partidas de duas ligas na mesma hora**: a pessoa pode estar nas duas, em mesas diferentes.
- **A organizadora sai ou apaga a conta**: o membro mais antigo passa a organizar. Se não sobra ninguém, a liga fica inacessível.
- **Membro sai ou é removido no meio de uma partida**: a partida segue e o resultado vale; os pontos dele continuam no ranking.
- **Quem saiu e volta**: retoma os pontos que tinha na temporada.
- **Membro que ainda não jogou**: aparece no ranking com 0 pontos.
- **Conta apagada**: aparece como "Conta apagada". Apagar a conta ou mudar o apelido durante a partida é recusado, como no Sit & Go.
- **Pedido repetido de marcar a mesma hora**: cria uma partida só.
- **Encerrar a temporada com partida em jogo**: recusado até ela terminar.
- **Mudança dos valores na configuração**: não muda os pontos de temporada já aberta nem uma partida em andamento.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Ligar e desligar**

- **RF-001**: O sistema DEVE ter uma configuração própria para as ligas, desligada por padrão, que só funciona com as contas ligadas e não depende do Sit & Go estar ligado.
- **RF-002**: Com ela desligada, a aba e os avisos NÃO DEVEM aparecer, o servidor DEVE recusar os pedidos e, ao subir, cancelar as partidas em andamento, sem pontos. Ligas, temporadas e resultados antigos ficam guardados.

**Liga e membros**

- **RF-003**: Uma conta DEVE poder criar uma liga com nome de 1 a 24 caracteres e uma temporada de 1 a 30 partidas. Convidados são recusados.
- **RF-004**: Quem cria DEVE ser o único organizador. Só ele marca e cancela partidas, remove membros, troca o convite e abre ou encerra temporadas.
- **RF-005**: Qualquer membro DEVE poder copiar o link de convite. Trocar o convite ou remover alguém DEVE invalidar o anterior na hora.
- **RF-006**: Uma liga DEVE ter até 30 membros, e uma conta, participar de até 10 ligas.
- **RF-007**: O membro DEVE poder sair da liga. A organização passa conforme os casos de borda.
- **RF-008**: Só membros DEVEM ver a liga. O convite mostra apenas o nome da liga e o número de membros. Nenhuma tela ou mensagem mostra e-mail, saldo ou identificador da conta.

**Partidas**

- **RF-009**: O organizador DEVE poder marcar partidas com data e hora no futuro, até 1 ano à frente. Jogadas, em jogo e marcadas NÃO DEVEM passar do número da temporada, nem haver duas marcadas para o mesmo instante na mesma liga.
- **RF-010**: A hora DEVE representar o mesmo instante para todos e ser exibida no fuso do aparelho.
- **RF-011**: O membro DEVE poder confirmar e desfazer a presença até a partida começar, com no máximo 6 confirmados. Os confirmados aparecem pelo apelido.
- **RF-012**: "Presente" DEVE ser quem tem alguma página do site aberta e conectada com a conta, em qualquer aparelho.
- **RF-013**: A partir da hora marcada, a partida DEVE começar assim que todos os confirmados estiverem presentes, com 2 ou mais. Passados 10 min, DEVE começar com os presentes, se forem 2 ou mais; senão, fica como não realizada. Nunca começa antes da hora.
- **RF-014**: Ao começar, os jogadores DEVEM ir para a mesa ou ser avisados como em RF-012 do Sit & Go, com a mesma contagem até a primeira mão. Ninguém entra depois.
- **RF-015**: A partida DEVE usar as fichas, os blinds, os tempos, a classificação e a retomada do Sit & Go, com lugares por ordem de confirmação e dealer sorteado. NÃO DEVE criar lançamento em carteira nem mostrar entrada ou prêmio.
- **RF-016**: Com todos os que restam ausentes, a partida de liga NÃO DEVE pausar: ausentes passam ou desistem, e os blinds sobem até haver um vencedor.
- **RF-017**: Partida de liga e Sit & Go NÃO DEVEM contar um no limite do outro.

**Pontos, ranking e temporada**

- **RF-018**: Cada jogador DEVE ganhar 1 ponto por adversário com posição pior que a sua, e o vencedor, 3 a mais. Quem faltou, e partidas canceladas ou não realizadas, não pontuam.
- **RF-019**: O ranking DEVE ordenar por pontos, vitórias e, em seguida, número de 2º, 3º, 4º, 5º e 6º lugares. Persistindo o empate, as pessoas dividem a posição.
- **RF-020**: O ranking DEVE ter os membros atuais e quem já jogou na temporada, com posição, vitórias, até 3 últimas posições (a mais recente primeiro) e pontos. A linha do leitor é destacada.
- **RF-021**: A liga DEVE mostrar partidas jogadas e o total, as próximas partidas e os vencedores da temporada com a data, cada um levando ao resultado. Uma última partida não realizada DEVE ser avisada.
- **RF-022**: A temporada DEVE terminar quando a última partida termina ou quando o organizador a encerra, sem partida em jogo. Encerrada, mostra o campeão (ou campeões, se empatados), e o organizador pode abrir a seguinte, do zero.
- **RF-023**: Os campeões das temporadas anteriores DEVEM continuar visíveis na liga.
- **RF-024**: O resultado de uma partida DEVE mostrar classificação, pontos e quem faltou, a qualquer membro e a quem jogou, e se atualizar sozinho enquanto ela acontece.

**Geral**

- **RF-025**: Tolerância, lugares da partida, limite de membros, de ligas por conta e pontos extras do vencedor DEVEM ser configuráveis no servidor. O formato da partida usa os valores do Sit & Go.
- **RF-026**: Com a liga aberta, mudanças DEVEM aparecer em até 5 s, sem recarregar.
- **RF-027**: As telas DEVEM funcionar no celular e no computador, em pt-BR, com nomes acessíveis e estados de carregando, vazio e erro.
- **RF-028**: Nenhuma mensagem, erro ou registro novo DEVE conter carta que o destinatário não possa ver.

### Entidades-chave

- **League**: `name`, `invite_code`, `organizer`.
- **LeagueMember**: uma `Account` numa `League`: `joined_at`, `left_at`.
- **LeagueSeason**: `number`, `matches` (total planejado), `win_bonus`, `started_at`, `ended_at`.
- **LeagueMatch**: `starts_at`, `status` (`scheduled`, `started`, `missed`, `cancelled`) e, depois de começar, um `Tournament`.
- **LeagueConfirmation**: um membro que confirmou uma partida: `confirmed_at`.
- **Tournament** e **TournamentPlayer**: os da entrega 7, agora também sem entrada.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Critérios do roadmap (entrega 8):

- [x] Criar liga, convidar por link e aceitar o convite funcionam com contas.
- [x] Marcar partida, confirmar presença e começar a partida seguem RF-009 a RF-014.
- [x] A partida segue o formato do Sit & Go, sem bots e sem nenhum lançamento na carteira.
- [x] Pontuação e desempate passam nos testes em tabela, com partidas de 2 a 6 pessoas.
- [x] O ranking e a lista de vencedores refletem as partidas jogadas.

Decisões desta spec, cada uma com teste automático:

- [x] Sem nada configurado, as ligas ficam desligadas; ligar sem as contas não as ativa; ligar sem o Sit & Go funciona.
- [x] Subir desligado cancela a partida em andamento, sem pontos e sem tocar na carteira.
- [x] Convite trocado e membro removido não entram com o link antigo.
- [x] Um membro comum e um estranho são recusados em cada ação do organizador.
- [x] Início com todos na hora, com atrasado, com faltoso, com menos de 2 e com servidor voltando dentro e fora de 1 h.
- [x] O sétimo confirmado é recusado, também com pedidos simultâneos.
- [x] Uma pessoa joga a partida da liga estando na fila de um Sit & Go.
- [x] Todos ausentes: a partida da liga chega a um vencedor sem ninguém agir.
- [x] A temporada termina na última partida e por decisão do organizador, e a próxima começa do zero.
- [x] A organização passa ao membro mais antigo quando o organizador sai ou apaga a conta.

Entrega:

- [x] Teste de ponta a ponta com duas contas: criar, convidar, marcar, confirmar, jogar e ver o ranking.
- [x] Sem regressão: os testes das entregas 1 a 7 continuam passando.
- [ ] CI verde.

**Condições para ligar em produção** (não impedem o merge):

- [ ] As contas estão ligadas, com as condições da entrega 6 cumpridas.

---

## Esclarecimentos

### Sessão 2026-12-24 (no `/specify`)

O usuário se ausentou e pediu que as questões fossem decididas por ele. **Todas as respostas abaixo são do agente** e merecem revisão.

- P: Quem marca partidas e encerra a temporada? → R: só o organizador, que é quem criou. Um papel só, fácil de explicar.
- P: Quando a partida começa? → R: na hora, se todos os confirmados estão presentes; senão, até 10 min depois, com quem estiver, mínimo de 2.
- P: O que acontece com quem confirmou e não apareceu? → R: não joga, não pontua e aparece como "faltou". Sem punição.
- P: Qual o desempate? → R: vitórias, depois 2º lugares, 3º e assim por diante; persistindo, dividem a posição.
- P: E uma partida com menos de 2 presentes? → R: não acontece nem conta; marca-se outra.
- P: Todos ausentes no meio? → R: não pausa como no Sit & Go. Sem prêmio em jogo, é melhor terminar do que segurar a temporada.
- P: Quantas partidas marcadas ao mesmo tempo? → R: quantas couberem na temporada.
- P: Quem pode convidar? → R: qualquer membro copia o link; só o organizador o troca.
- P: Uma pessoa num Sit & Go pode jogar a liga? → R: pode. Os limites são separados.
- P: Como chega à produção? → R: chave própria, desligada por padrão, que exige as contas.
- P: O que é DONE? → R: critérios do roadmap, um teste por decisão, ponta a ponta com duas contas, sem regressão e CI verde.

**Divergências e lacunas do design** (`league.md`): o design tem uma partida por vez, e a spec permite várias, então as seguintes aparecem abaixo da próxima. As telas de criar liga, convite, lista de ligas, sem liga, temporada encerrada, administração e resultado não existem no design; usam os componentes do catálogo.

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
