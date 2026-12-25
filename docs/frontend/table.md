# Mesa

A mesa ao vivo fica em `web/src/features/table`. `TablePage` conecta e trata as saídas; `TableScreen` desenha.

## Do servidor à tela

```mermaid
flowchart LR
  M[table_state] --> R[receive]
  R --> P[planScene]
  P -->|quadros| U[useScenePlayer]
  P -->|nada a animar| V[view]
  U --> G[playMotions e sons]
  G --> D[TableScreen]
  V --> D
```

1. O store guarda o estado novo e chama `planScene` com o anterior e o novo.
2. O resultado é uma lista de quadros. Cada quadro diz o que mostrar, por quanto tempo, e quais movimentos e sons fazer.
3. `useScenePlayer` toca um quadro de cada vez.
4. Depois do último, a tela volta a mostrar o próprio estado do servidor.

A vez, os botões e os avisos vêm sempre do último estado, nunca do quadro. Uma animação não atrasa a jogada de ninguém.

## Mesa sem reentrada

Com `match` no estado, a tela mostra `MatchBar` e, para quem pode, "Começar". Depois do início somem o convite, os lugares vagos e os pedidos de fichas, e sair pede confirmação.

Quem foi eliminado fica em `TablePage` sem lugar: `match.yourPosition` diz a posição. Ao recarregar, `TableRoute` usa `you.position` do convite para voltar à mesa.

## Animações

`scene.ts` só ordena o que o servidor já mandou. As durações, em `TIMES`, são em milissegundos:

| Momento | Duração |
|---|---|
| Aposta | 300 |
| Passar | 200 |
| Desistir | 300 |
| Recolher as apostas | 400 |
| Dar cada carta | 420, com 110 entre duas |
| Virar as próprias cartas | 500 |
| Cartas do board | 620, com 120 entre as viradas |
| Mostrar cada mão no showdown | 260, e 350 no fim |
| Entre rodadas depois do all-in | 1.100 |
| Antes do resultado | 500 |
| Resultado | 1.300 no showdown; 500 quando todos desistiram |
| Pagar o pote | 800 |

A soma precisa caber nas pausas do servidor (`FOLD_PAUSE`, `SHOWDOWN_PAUSE` e `RUNOUT_STREET_PAUSE`). Se uma mudar, confira a outra.

A tela vai direto ao estado final, sem animar, quando:

- é o primeiro estado, ou o primeiro depois de reconectar;
- a aba está escondida;
- mais de uma ação aconteceu entre os dois estados;
- a pessoa jogou;
- a composição trocou entre computador e celular.

Com `prefers-reduced-motion`, os quadros continuam, sem movimento.

`animations/playMotions.ts` usa GSAP em elementos marcados com `data-motion`. Só anima `transform` e `opacity`, e ao terminar deixa cada elemento como o React o desenhou.

## Layout

`layout.ts` tem duas composições de tamanho fixo, em pixels, e uma escala para caber na janela:

| | Computador (`desk`) | Celular (`mob`) |
|---|---|---|
| Composição | 1440 × 846 | 390 × 616 |
| Mesa | Deitada | Em pé |
| Quando | O resto | Largura menor que 860 px e altura maior que 80% da largura |

- A **posição 0** é sempre a da própria pessoa, embaixo. As outras seguem no sentido horário.
- `screenPosition` converte o lugar da mesa em posição na tela e espalha os jogadores quando há menos de 6 lugares.
- `project` leva um ponto do plano da mesa para a tela, com a perspectiva.
- `fit` escolhe a composição e a escala.

### Pote

As fichas recolhidas ficam dentro de um pote desenhado (`PotVessel`), que nenhum jogador tem: é o que o separa das apostas.

- `g.pot` é o centro da base do pote, que não sai do lugar. O total cresce para a direita, e os potes paralelos ficam embaixo.
- `potMouth` é por onde as fichas entram, no fim da rodada, e saem, no pagamento.
- O total inclui as apostas da rodada, que ainda não estão dentro do pote.
- A aposta da posição 3, em cima, precisa ficar mais perto da placa que do pote. `e2e/pot.spec.ts` mede isso, e que o pote não cobre nada, com valores pequenos e grandes.
- No computador, as cartas abertas da posição 3 chegam até o pote. Ele ganha um fundo e cobre só a parte de baixo delas.

A mesa mostra até 6 lugares. O servidor aceita até 9, então aumentar `MAX_SEATS` exige novas posições aqui.

## Vez e relógio

`ActionBar` mostra só os botões de `you.legal.types`. O valor, arrastado ou digitado, vai de `minTo` a `maxTo`. Um valor digitado fora disso não é ajustado: a pessoa vê o motivo e corrige.

`clock.ts` desenha o tempo a partir das durações recebidas. O servidor não avisa quando a vez acaba e a reserva começa, então a barra passa para a reserva sozinha. Isso é só desenho: quem encerra a vez é o servidor.

`WallClock` mostra há quanto tempo a mesa joga. Soma a `playTimeMs` o tempo desde que o estado chegou, e fica atrás dos lugares, em `wallClock` de `layout.ts`. Ao mover cadeiras ou placas, confira que nada passa por cima dele.

## Sons

`sound.ts` gera os sons com Web Audio, sem arquivos: `card`, `chip`, `check`, `turn` e `win`.

- Os navegadores só permitem som depois de um toque ou tecla, e é aí que o áudio é criado.
- Com a aba escondida, só toca o aviso da vez.
- O volume vai de 0 a 100 e muda até o som que já toca. O ganho é o quadrado dele, porque o ouvido não percebe o volume em linha reta. 0 é mudo.
- Arrastar até 0 e ligar de novo volta ao volume de antes do arraste.
- A escolha fica no navegador e vale para todas as mesas e para o show da resenha.

## Textos do jogo

| Arquivo | O que escreve |
|---|---|
| `handName.ts` | Nome da mão ("dois pares, ases e reis") e o resultado |
| `labels.ts` | Última ação, histórico, recusas, situação, níveis de bot e reações |
| `handSummary.ts` | "Últimas mãos", só com o que a pessoa recebeu |

## Temas

Cada pessoa escolhe o próprio visual em "Personalizar mesa". A escolha vale para todas as mesas daquele navegador e nunca vai ao servidor.

| Parte | Opções |
|---|---|
| Cenário | Noite de torneio, Boteco, Laje, Beira do rio, Festa junina, Calçadão, Quintal, Sertão de cordel |
| Mesa | Clássica, Sinuca, Mesa de lata, Palhinha, Pedra portuguesa, Chita, Azulejo, Couro de vaqueiro |
| Verso | Bagre, Azulejo, Chita, Cordel, Palhinha, Pedra portuguesa |

Os conjuntos prontos são Boteco, Laje, Pesqueiro, Arraiá, Orla, Domingo de churrasco e Sertão.

| Arquivo em `themes/` | O que tem |
|---|---|
| `catalog.ts` | As opções, os conjuntos e o padrão |
| `themeStore.ts` | A escolha guardada; o que não existe mais vira o padrão |
| `pots.tsx` | A pintura do pote de cada mesa; a forma é sempre a mesma |
| `look.ts` | Fundo da página e cores atrás dos textos, para continuarem legíveis |
| `art/` | As ilustrações em SVG |

A mesa baixa só as artes que mostra.

**Para criar um tema:**

1. Ponha o SVG em `art/scenes`, `art/tables` ou `art/card-backs`.
2. Para uma mesa, gere a versão em pé: `node web/scripts/portrait-tables.js`.
3. Adicione a opção em `catalog.ts` e, para uma mesa, a pintura do pote em `pots.tsx`. O contorno precisa de contraste de 3:1 com o feltro.
4. Confira a leitura dos textos no celular e no computador.

Não renomeie um `id`: ele está guardado no navegador das pessoas.

## Fim da mesa

| O que houve | O que aparece |
|---|---|
| A mesa fechou | Placar final |
| A pessoa foi removida | Aviso |
| Perdeu o lugar por ausência | Volta à página do convite, com o motivo |
| O torneio ou a partida acabou para ela | Página do resultado, depois da animação. Com `?watch` no endereço, continua assistindo |
