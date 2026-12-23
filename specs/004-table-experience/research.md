# Pesquisa: Experiência da mesa

Decisões tomadas sem o usuário, que se ausentou e pediu para decidir conforme o que já estava definido.

### E1. Animar com GSAP

- **Decisão**: `gsap` 3.15.1 com o plugin `CustomEase`, que vem no pacote.
- **Por quê**: `architecture.md` já escolheu GSAP. Ele dá atraso, etapas e interrupção sem código próprio. A licença é gratuita para este uso.
- **Alternativas**: Web Animations API, como no protótipo (sem dependência, mas contraria a arquitetura e não existe no jsdom); só CSS (difícil interromper e encadear).

### E2. Cenas em quadros, calculadas por função pura

- **Decisão**: `planScene(prev, next)` devolve `Frame[]`. Cada quadro traz uma `TableStateMessage` completa para desenhar, duração, movimentos e sons. O último estado não é quadro: ao acabar (ou ser cortada) a cena, a tela desenha `next`.
- **Por quê**: o estado final não depende de a animação terminar. A função é testável sem navegador. Como o quadro esconde o resultado na própria visão, nada o antecipa, nem para o leitor de tela.
- **Alternativas**: animar o DOM por eventos, como no protótipo (estado espalhado, corte frágil); fila de eventos do servidor (muda o protocolo e cria atraso acumulado).

### E3. O que corta uma cena

- **Decisão**: outro momento da mão, ação do próprio jogador, aba escondida, socket fora do ar e mudança de tamanho. Um estado do **mesmo momento** (mesma mão, mesma quantidade de ações, mesma fase) refaz os quadros com os dados novos e segue no mesmo ponto.
- **Por quê**: durante a pausa chegam estados que não mexem na mão, como alguém que pega outro stack. Cortar o showdown por isso seria pior para todos.

### E4. Folga antes do relógio

- **Decisão**: `startTurn` soma `DealGrace` (2,5 s) quando é a primeira vez depois de cartas novas. A visão leva `graceRemainingMs`, e `turnRemainingMs` fica cheio até a folga acabar. O bot começa a pensar depois dela.
- **Conferência**: distribuição com 6 jogadores = 300 (blinds) + 1.630 + 500 (virar) = 2.430 ms. Flop = 300 + 400 + 620 + 740 = 2.060 ms.
- **Fora**: as pausas de 450 ms do protótipo antes dos blinds e depois de distribuir, que não caberiam.

### E5. Pausa conforme o final

- **Decisão**: `FoldPause` 3 s; `ShowdownPause` 7,5 s; mais `RunoutStreetPause` 2,5 s por rua que o motor virou depois da última ação. O servidor sabe quantas faltavam comparando as cartas da mesa antes e depois da ação.
- **Conferência**: showdown com 6 = 4.950 ms, sobra 2,5 s para ler. Cada rua do all-in leva até 2.460 ms. O pior caso, blinds em all-in com 6 jogadores, soma 14.080 ms em 15 s. Um teste do front confere que as cenas cabem.
- **Nota**: `SHOWDOWN_PAUSE` continua, com padrão novo. O Render usa os padrões, então nada muda lá.

### E6. Reações fora do `stateSeq`

- **Decisão**: `react` não confere `actionSeq` e não muda o estado: vira uma mensagem `reaction` para cada conexão. O limite fica no `Player`, então vale para todas as abas.
- **Por quê**: com `actionSeq`, uma reação falharia sempre que a mesa mudasse no mesmo instante, e ela não mexe no jogo.
- **Botão**: volta depois do intervalo contado da chegada da própria reação, que é sempre depois da hora registrada no servidor.

### E7. Identidade para silenciar

- **Decisão**: `playerId` em cada lugar: um resumo SHA-256 truncado do código da mesa com o id do convidado.
- **Por quê**: precisa seguir a pessoa se ela muda de lugar ou de apelido. O id do convidado não deve sair do servidor, e o resumo não permite voltar a ele nem ligar a pessoa entre mesas.

### E8. "Últimas mãos" montada no front

- **Decisão**: ao receber um resultado, a store guarda um `HandSummary` com o que veio na mensagem. A lista esconde a mão atual enquanto a cena não mostrou o resultado. O ganho ou perda vem pronto do servidor (`you.handNet`).
- **Por quê**: calcular o ganho no front exigiria saber as pilhas do começo da mão, que quem entrou no meio não tem.

### E9. Vazamento encontrado: quem senta no lugar de quem saiu

- **Achado**: a visão decidia de quem eram as cartas pelo **lugar**. Durante a pausa, quem senta no lugar de alguém que jogou a mão (por exemplo, no do bot que cedeu o lugar) recebia as cartas fechadas dele.
- **Decisão**: a mão guarda o convidado de cada lugar, e as cartas e o estado da mão só vão para ele. Entra nesta entrega porque RF-031 e RF-034 dependem disso.

### E10. Sons

- **Decisão**: os cinco sons do protótipo, sintetizados com Web Audio, sem arquivo. O `AudioContext` nasce no primeiro toque ou tecla. "Sua vez" toca na chegada do estado, fora da cena, por isso funciona com a aba escondida.

### E11. Onde ficam os controles

- **Decisão**: "Som"/"Mudo" no topo nas duas composições. Computador: "Últimas mãos" e "Reagir" embaixo à esquerda, junto das últimas ações. Celular: "Últimas mãos" no "Menu", e "Reagir" ao lado das próprias cartas, longe dos botões de ação.
- **Toque na placa**: para quem não é a criadora, abre o diálogo da pessoa com "Silenciar reações". Para a criadora, o diálogo de tirar da mesa ganha essa opção.

### E12. Fluidez

- **Decisão**: o `quickstart.md` traz um trecho para medir os quadros num celular real pelo `chrome://inspect`. Nada de medição no produto.

## Telas cobertas e divergências design × spec

Tela coberta: **Mesa** (`design/screens/table.md`).

| Design | Spec / decisão |
|---|---|
| "Pular" e meia velocidade depois de desistir | não existem: o ritmo é o do servidor |
| Botão "Próxima mão" | não existe |
| Reações, seletor e "Silenciar reações" | não estão no design; usam os tokens e o diálogo existentes |
| Relógio para com a aba escondida (protótipo) | continua: o tempo é do servidor |
| Cartas abertas crescem no showdown | com "reduzir movimento", ficam no tamanho normal (RF-017) |
