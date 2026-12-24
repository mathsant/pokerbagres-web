# Especificação de Feature: Experiência da mesa

**Branch**: `feat/table-experience`
**Criado em**: 2026-12-23
**Status**: Rascunho
**Entrada**: descrição original do usuário: "rode o /specify para a spec de table-experience" (texto completo em `docs/roadmap.md`, entrega 4, "Texto para o /specify")

## Contexto

A mesa das entregas 2 e 3 funciona, mas é estática: cada mudança aparece de uma vez. Boa parte da graça de uma noite com amigos está no clima da mesa. Esta entrega traz o movimento e os sons do protótipo, reações rápidas entre jogadores e a lista das últimas mãos.

Quatro princípios guiam a entrega:

- **O jogo vem antes do enfeite.** A tela sempre termina no estado real da mesa, com ou sem animação.
- **A animação não tira tempo de ninguém.** Quem está na vez pode agir na hora, e o relógio só começa depois do tempo reservado para as cartas novas.
- **Reação não vira perturbação.** A lista é fechada, há limite de envio e dá para silenciar alguém.
- **Nada de carta que o jogador não viu.** Vale para as animações e para as últimas mãos.

**Referência**: animações, durações, curvas e estados estão em `design/design-system.md` (seção Movimento) e `design/screens/table.md`; sons, em `docs/brief/reference/prototype.html`. Esta spec diz o comportamento e não repete esses valores.

**Fica fora**: temas de mesa e baralho; chat de texto livre; bots que reagem; mostrar as cartas por vontade própria; controle de volume; mudança nas regras do poker ou no tempo por jogada e na reserva (20 s e 30 s). Há duas exceções de ritmo, decididas nesta spec: a pausa entre mãos (RF-012) e a folga antes do relógio (RF-009).

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Rafa entra na mesa pelo celular. As cartas saem do dealer, uma por jogador, e as dele viram. Os botões já estão na tela, e o relógio começa quando a distribuição acaba. Bia aposta, e as fichas dela vão para a frente. Rafa vai de all-in, e Bia paga. As cartas dos dois abrem, a mesa vira rua por rua, a mão vencedora brilha e o pote vai para Rafa. Bia manda um 😭, que aparece sobre a placa dela para todos. Depois, Rafa abre "Últimas mãos" para rever o que Bia tinha. Tarde da noite, toca em "Som", e a mesa fica muda, inclusive quando ele volta no dia seguinte.

### Cenários de aceitação

**Mão animada**

1. **Dado** uma mão que começa, **quando** as cartas são distribuídas, **então** elas saem do botão do dealer, uma por jogador em duas voltas, e só as do próprio jogador viram.
2. **Dado** um jogador que aposta, paga, aumenta ou põe blind, **quando** a ação chega, **então** as fichas vão da frente dele até o lugar da aposta, em pilhas por valor.
3. **Dado** o fim de uma rodada de apostas, **quando** há apostas na mesa, **então** elas vão juntas ao pote antes de aparecerem as próximas cartas comunitárias, que chegam viradas e giram uma a uma.
4. **Dado** um jogador que desiste, **quando** a ação chega, **então** as cartas dele vão ao centro e somem, a placa fica apagada e a etiqueta "Desistiu" fica até o fim da mão.
5. **Dado** um jogador em all-in, **quando** a ação chega, **então** a placa mostra "All-in" no lugar da pilha, com etiqueta em destaque até o fim da mão.
6. **Dado** uma ação qualquer, **quando** ela chega, **então** a etiqueta da última ação aparece na placa de quem agiu e some quando a rodada termina, exceto "Desistiu" e "All-in".

**Fim da mão**

7. **Dado** um showdown, **quando** a mão termina, **então** as cartas dos adversários ainda na mão abrem uma pessoa por vez, as cinco cartas da mão vencedora ganham destaque, o aviso diz quem levou, quanto e com qual mão, e o pote vai para cada vencedor.
8. **Dado** um all-in em que ninguém mais pode apostar, **quando** faltam cartas da mesa, **então** as cartas dos jogadores abrem primeiro e as da mesa viram rua por rua, sem que aviso, pilhas ou destaque revelem o resultado antes da última carta.
9. **Dado** mais de um pote ou empate, **quando** o pote é pago, **então** cada vencedor recebe a sua pilha, com todas saindo ao mesmo tempo.
10. **Dado** que todos menos um desistiram, **quando** a mão termina, **então** o pote vai ao vencedor sem abrir nenhuma carta.
11. **Dado** o fim de uma mão, **quando** o servidor espera para começar a próxima, **então** a pausa cobre a animação do final e o tempo de ler o resultado: curta quando todos desistiram, maior no showdown e maior ainda quando faltavam cartas da mesa.

**Vez e relógio**

12. **Dado** cartas novas na mesa (distribuição, flop, turn ou river), **quando** chega a primeira vez depois delas, **então** os botões aparecem na hora, o relógio aparece cheio e só começa a correr depois da folga.
13. **Dado** a folga em andamento, **quando** o jogador age, **então** a ação vale na hora e a animação pula para o final.
14. **Dado** a vez de um jogador sem cartas novas, **quando** a vez chega, **então** o relógio corre na hora, como hoje.
15. **Dado** a vez de qualquer jogador, **quando** o tempo passa, **então** a placa dele mostra o destaque da vez e o relógio esvazia continuamente, mudando de cor na reserva, sempre conforme o tempo do servidor.

**Estado final certo**

16. **Dado** uma animação em andamento, **quando** chega um novo estado da mesa, **então** a animação anterior termina na hora e a tela segue a partir do estado novo.
17. **Dado** a aba escondida, **quando** a pessoa volta, **então** vê direto o estado atual, sem repetir as animações que perdeu.
18. **Dado** "reduzir movimento" ligado no aparelho, **quando** a mão acontece, **então** nada se desloca nem gira, mas a ordem dos acontecimentos, as pausas e o relógio continuam.
19. **Dado** uma pessoa que entra ou reconecta no meio de uma mão, **quando** a mesa aparece, **então** mostra o estado atual, sem animar o que já aconteceu.

**Sons**

20. **Dado** o som ligado, **quando** acontece um evento, **então** toca o som dele: carta, ficha, passar, sua vez e vitória.
21. **Dado** uma pessoa que acabou de abrir a página, **quando** ainda não tocou nela, **então** nenhum som toca e nenhum erro aparece; os sons começam depois do primeiro toque.
22. **Dado** a mesa aberta, **quando** a pessoa toca em "Som", **então** o botão vira "Mudo", tudo se cala na hora, e a escolha vale nas próximas visitas naquele aparelho.
23. **Dado** a aba escondida e o som ligado, **quando** chega a vez da pessoa, **então** toca só o som "sua vez".

**Reações**

24. **Dado** uma pessoa sentada, **quando** toca no botão de reações e escolhe uma das seis, **então** ela aparece por alguns segundos sobre a placa de quem mandou, para todos na mesa.
25. **Dado** uma reação enviada, **quando** ainda não se passaram 3 s, **então** o botão fica desativado, e um pedido mandado direto ao servidor é recusado sem chegar a ninguém.
26. **Dado** a placa de outra pessoa, **quando** alguém toca nela, **então** pode escolher "Silenciar reações" ou, se já silenciou, "Voltar a mostrar reações". Para a criadora, a opção aparece junto de "Remover".
27. **Dado** alguém silenciado, **quando** manda uma reação, **então** quem silenciou não a vê, os outros veem, e quem mandou não é avisado.

**Últimas mãos**

28. **Dado** mãos terminadas com a página aberta, **quando** a pessoa abre "Últimas mãos", **então** vê até 20, da mais nova para a mais antiga, cada uma com quem levou, quanto e com qual mão, o ganho ou perda dela, as cartas dela, as da mesa e as abertas no showdown.
29. **Dado** uma mão em que todos desistiram, **quando** ela aparece na lista, **então** nenhuma carta de outro jogador é mostrada.
30. **Dado** nenhuma mão terminada, **quando** a lista é aberta, **então** mostra "As mãos aparecem aqui quando terminam."
31. **Dado** a página recarregada, **quando** a lista é aberta, **então** começa vazia.

### Casos de borda

- **Várias ações em sequência rápida**: cada estado novo encerra a animação anterior; elas não se acumulam em fila nem deixam a tela para trás.
- **Mesa fecha ou jogador é removido no meio de uma animação**: a animação para e o aviso aparece na hora.
- **Girar o celular ou mudar o tamanho da janela durante uma animação**: a tela vai para o estado final na nova composição.
- **Aposta que ninguém pode cobrir**: volta para o jogador antes de o pote ser pago, e as frases do resultado não a contam como ganho.
- **Mais cartas novas durante a folga** (alguém agiu e abriu outra rua): a folga recomeça para as cartas novas.
- **Folga e bot**: o tempo de pensar do bot também só começa depois da folga.
- **Folga e jogador desconectado**: vale a mesma folga; depois segue a regra do tempo da entrega 2.
- **Pessoa que pegou outro stack ou voltou ao jogo na pausa**: a pausa não muda.
- **Resultado e pilhas durante a animação do final**: a pilha do vencedor só sobe quando o pote chega. Se a animação for interrompida, aparece direto o valor final.
- **Duas reações da mesma pessoa**: a nova substitui a anterior.
- **Reação com "reduzir movimento"**: aparece e some sem deslocamento.
- **Quem reconecta**: não recebe as reações antigas.
- **Quem espera o lugar de um bot**: vê reações, mas não manda, porque ainda não tem placa.
- **Desistiu, "de fora" ou sem fichas**: continua podendo reagir, porque está sentado.
- **Pessoa silenciada que muda de lugar ou volta à mesa**: continua silenciada. Outra pessoa que senta no lugar dela, não.
- **Mesma pessoa em duas abas**: o limite de reações é um só; cada aba tem a sua lista de últimas mãos.
- **Mão anulada**: não entra em "Últimas mãos".
- **Mão que terminou com a pessoa desconectada**: pode faltar na lista; nenhum dado é inventado.
- **Mão em que a pessoa não jogou**: aparece sem cartas dela e sem ganho ou perda.
- **Aparelho sem suporte a som**: a mesa funciona normalmente, em silêncio.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Animações**

- **RF-001**: A mesa DEVE animar: distribuição, blinds e apostas, apostas indo ao pote, cartas comunitárias, desistência, abertura de cartas no showdown, pote indo aos vencedores e mudança do botão do dealer, com as durações e curvas da seção Movimento de `design/design-system.md`. Quando protótipo e artboard divergem, vale o protótipo.
- **RF-002**: Apostas e potes DEVEM aparecer como pilhas de fichas por valor, com o total em número.
- **RF-003**: A placa DEVE mostrar a etiqueta da última ação, que some no fim da rodada, exceto "Desistiu" e "All-in", que ficam até o fim da mão.
- **RF-004**: No showdown, as cinco cartas da mão vencedora DEVEM ganhar destaque, e as outras cartas abertas, escurecer.
- **RF-005**: Quando as cartas da mesa que faltam saem de uma vez por all-in, elas DEVEM aparecer rua por rua depois das cartas dos jogadores, e nem aviso, nem pilhas, nem destaque, nem texto para leitor de tela DEVEM antecipar o resultado.
- **RF-006**: As animações DEVEM existir nas duas composições, celular em pé e computador deitado.

**Vez e tempos**

- **RF-007**: Os botões de ação DEVEM aparecer assim que a vez chega, sem esperar animação, e agir DEVE funcionar durante qualquer animação.
- **RF-008**: Quando o jogador age durante uma animação, ela DEVE ir direto ao final.
- **RF-009**: Depois de cartas novas (distribuição, flop, turn ou river), o servidor DEVE esperar uma folga antes de começar a contar o tempo da primeira vez. Valor inicial: 2,5 s, suficiente para a distribuição com 6 jogadores. A folga não consome a reserva, e as ações são aceitas durante ela.
- **RF-010**: O tempo de pensar do bot (1 a 4 s) DEVE começar depois da folga.
- **RF-011**: O relógio DEVE seguir o tempo informado pelo servidor, aparecer na placa de quem está na vez, ficar cheio durante a folga e mudar de cor na reserva.
- **RF-012**: A pausa entre mãos DEVE depender do final da mão. Valores iniciais: 3 s quando todos desistiram; 7,5 s no showdown; mais 2,5 s por rua que faltava virar no all-in (até 15 s). Em todos os casos, a pausa DEVE cobrir a animação inteira do final. Na mesa que revela as mãos, a pausa quando todos desistem é a do showdown (`specs/011-reveal-hands`, RF-011).
- **RF-013**: O tempo por jogada (20 s), a reserva (30 s) e a regra do fim do tempo NÃO DEVEM mudar.
- **RF-014**: A folga e as pausas DEVEM ser configuráveis no servidor.

**Estado final**

- **RF-015**: A tela DEVE sempre terminar no último estado recebido do servidor, mesmo com animação interrompida, aba escondida, mudança de composição ou "reduzir movimento".
- **RF-016**: Um estado novo da mão (ação, rua, resultado ou mão seguinte) DEVE encerrar as animações em andamento, sem fila de estados atrasados. Uma mudança que não mexe na mão (alguém conectou, pegou outro stack) aparece na hora e não corta a animação.
- **RF-017**: Com "reduzir movimento", a mesa NÃO DEVE deslocar, girar ou ampliar elementos, e DEVE manter a ordem dos acontecimentos, as pausas e o relógio.
- **RF-018**: Ao entrar, reconectar ou voltar à aba, a tela DEVE mostrar o estado atual sem animar o passado.

**Sons**

- **RF-019**: A mesa DEVE tocar os cinco sons do protótipo: carta (distribuir, virar, desistir), ficha (aposta e pote), passar, sua vez e vitória (quando o próprio jogador ganha).
- **RF-020**: O botão "Som"/"Mudo" DEVE estar à vista na mesa, no celular e no computador, calar tudo na hora e guardar a escolha no aparelho. O padrão é ligado.
- **RF-021**: Nenhum som DEVE ser tentado antes do primeiro toque da pessoa na página.
- **RF-022**: Com a aba escondida, só o som "sua vez" DEVE tocar, se não estiver no mudo.
- **RF-023**: "Reduzir movimento" NÃO DEVE mudar os sons. Reações não têm som.

**Reações**

- **RF-024**: DEVEM existir exatamente seis reações: 👏 "Palmas", 😂 "Risada", 😮 "Surpresa", 😭 "Choro", 🔥 "Fogo" e 🐟 "Peixe". O servidor DEVE recusar qualquer outra.
- **RF-025**: Só quem está sentado DEVE poder reagir. A reação aparece para todos na mesa, inclusive quem mandou, sobre a placa dele, por 2,5 s.
- **RF-026**: O servidor DEVE aceitar no máximo 1 reação a cada 3 s por pessoa (valor configurável) e recusar o excesso sem mudar o estado da mesa. O botão DEVE ficar desativado nesse intervalo.
- **RF-027**: Cada pessoa DEVE poder silenciar e voltar a mostrar as reações de outra, tocando na placa dela. Vale só para quem silenciou, naquela mesa, resiste a recarregar a página no mesmo aparelho e não é avisado a ninguém.
- **RF-028**: Reações NÃO DEVEM atrasar o jogo, cobrir os botões de ação nem ser guardadas.

**Últimas mãos**

- **RF-029**: "Últimas mãos" DEVE mostrar até 20 mãos terminadas enquanto a página esteve aberta, da mais nova para a mais antiga. A lista vive só na página: recarregar ou fechar apaga.
- **RF-030**: Cada mão DEVE mostrar quem levou, quanto e com qual mão, o ganho ou perda do jogador na mão, as cartas dele, as da mesa e as abertas no showdown. Na mesa que revela as mãos, também as reveladas (`specs/011-reveal-hands`, RF-014).
- **RF-031**: A lista DEVE ser montada só com o que o jogador recebeu durante a mão, e NÃO DEVE conter carta que ele não viu.
- **RF-032**: A mão só DEVE entrar na lista depois que o resultado aparece na mesa, para não antecipá-lo.
- **RF-033**: "Últimas mãos" DEVE estar acessível no celular e no computador, e abrir a lista NÃO DEVE esconder que chegou a vez do jogador.

**Segurança e acessibilidade**

- **RF-034**: Nenhuma mensagem, erro ou registro novo DEVE conter carta que o destinatário não possa ver. Carta fechada de outro jogador é animada só como verso.
- **RF-035**: Botões e reações DEVEM ter nome acessível em pt-BR, e a reação recebida DEVE ser anunciada sem interromper o aviso da vez.
- **RF-036**: Todos os textos novos DEVEM estar em pt-BR.

### Entidades-chave

- **Reaction**: reação enviada por uma pessoa. Atributos: `kind` (`clap`, `laugh`, `surprise`, `cry`, `fire`, `fish`) e `seat` de quem mandou. É passageira: não é guardada.
- **MutedPlayer**: pessoa cujas reações alguém silenciou numa mesa. Pertence ao aparelho de quem silenciou.
- **SoundPreference**: `on` ou `muted`, guardada no aparelho.
- **HandSummary**: uma linha de "Últimas mãos". Atributos: `hand_seq`, `winners` (quem, quanto, com qual mão), `net` do jogador, `hole_cards` dele, `board` e `shown` (cartas abertas). Vive só na página.
- **DealGrace**: a folga entre cartas novas e o começo do relógio.
- **HandEndPause**: a pausa entre mãos, conforme o final (`folded`, `showdown`, `all_in_runout`).

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Critérios do roadmap (entrega 4):

- [x] Cada estado de `design/screens/table.md` tratado nesta spec tem a animação descrita, com os tempos do protótipo.
- [x] Com "reduzir movimento", aba escondida ou animação interrompida, a tela chega ao estado do servidor, com teste automático de cada caso.
- [x] Os botões aparecem e funcionam durante qualquer animação, com teste.
- [x] Os cinco sons tocam nos eventos previstos, e o mudo persiste entre visitas, com teste.
- [x] Reações chegam aos outros jogadores, e o servidor recusa as que passam do limite ou estão fora da lista, com teste.
- [x] "Últimas mãos" não mostra carta que o jogador não viu, com teste.

Escolhidos como primordiais:

- [ ] **Fluidez medida**: num celular intermediário real, na distribuição com 6 jogadores e no pagamento do pote, pelo menos 95% dos quadros levam até 20 ms. Aparelho, navegador e números ficam registrados na pasta da spec.
- [ ] **Comparação com o protótipo**: um roteiro escrito lista cada animação e cada som, e Matheus confere lado a lado, no celular e no computador, e aprova todos os itens.

Decisões desta spec, cada uma com teste automático:

- [x] A folga vale só depois de cartas novas, não consome a reserva, aceita ações e adia o bot.
- [x] A pausa entre mãos segue o final da mão, e a animação do final cabe nela em todos os casos, inclusive all-in antes do flop com 6 jogadores.
- [x] No all-in com cartas por virar, nada na tela nem no texto para leitor de tela antecipa o resultado.
- [x] Silenciar esconde as reações só para quem silenciou e resiste a recarregar.

Entrega:

- [ ] CI verde, sem regressão nos testes das entregas 1 a 3.

---

## Esclarecimentos

### Sessão 2026-12-23 (no `/specify`)

- P: A pausa de 3 s não comporta a animação do final. Como resolver? → R: pausa conforme o final da mão. É uma exceção registrada ao "sem mudar tempos".
- P: Quais reações existem? → R: seis emojis: 👏 😂 😮 😭 🔥 🐟.
- P: Qual o limite de envio? → R: 1 a cada 3 s por jogador.
- P: Como silenciar alguém? → R: por pessoa, tocando na placa; só para quem silenciou, naquela mesa, mesmo ao recarregar.
- P: O que "Últimas mãos" mostra? → R: resumo com as cartas abertas no showdown.
- P: Quantas mãos e por quanto tempo? → R: 20, só na aba aberta.
- P: Que sons tocam com a aba escondida? → R: só o da própria vez.
- P: E se a vez chega com cartas ainda em animação? → R: o servidor dá uma folga antes de começar o relógio. É a segunda exceção ao "sem mudar tempos".
- P: O que é primordial para o DONE, além do roadmap e do CI? → R: fluidez com número e comparação com o protótipo.

### Premissas

Escolhas feitas ao escrever, a corrigir se não servirem:

- **Valores iniciais** da folga (2,5 s) e das pausas (3 s, 7,5 s e mais 2,5 s por rua) vêm da soma dos tempos do protótipo, com folga para 6 jogadores.
- **Sem "Pular" nem meia velocidade** depois de desistir, que o protótipo tem: a mesa é compartilhada, e o ritmo é o do servidor.
- **Som ligado por padrão**, como no protótipo.
- **Mudança fora da mão não corta a animação** (RF-016), decidido no `/plan`: senão, alguém que pega outro stack durante a pausa cortaria o showdown de todos.
- **Sem botão "Próxima mão"**, que aparece no artboard: a próxima mão começa sozinha, como na entrega 2.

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
