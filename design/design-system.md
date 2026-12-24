# Design System de PokerBagres

**Origem**: importado do Claude Design, canvas "PokerBagres: mesa e fichas" (`docs/brief/design/`, copiado para `design/assets/`; temas da mesa vindos do pacote `pokerbagres-temas`)
**Tipo de export**: arquivos .dc.html
**Última atualização**: 2026-12-24

<!--
Este arquivo é a fonte da verdade sobre a LINGUAGEM VISUAL do projeto: cores,
tipografia, espaçamento e demais tokens definidos no design. É gerado por
/design-import a partir do export do Claude Design.

/plan, /tasks e /implement leem este arquivo automaticamente em features com UI
(via o vínculo tela↔feature registrado por /specify em design/manifest.md).
Rodar /design-import de novo sobrescreve as seções geradas, mas preserva o que
estiver entre os marcadores SDD:MANUAL:INICIO / SDD:MANUAL:FIM.
-->

Os valores abaixo foram copiados do CSS inline dos `.dc.html`, não inferidos de imagem. O nome de cada token é o de `design/tokens.css`.

Visual: tema escuro único, grafite azulado, mesa de feltro verde-petróleo com borda de madeira vinho, e um âmbar (`#FFB938`) como única cor de ação.

## Cores

### Base e superfícies

| Token | Valor | Uso |
|---|---|---|
| `--color-bg` | `#0E1118` | fundo da página, fundo de inputs, link copiado |
| `--color-surface` | `#1B202B` | painéis, placa do jogador na mesa |
| `--color-surface-raised` | `#2C3341` | botão secundário, opção não selecionada |
| `--color-surface-strong` | `#3A4352` | botão "Desistir", anel da placa, selo "bot", "Sair da fila" |
| `--color-divider` | `#2F3745` | linhas entre itens de lista e tabelas |
| `--color-border` | `#5B6678` | borda de input, anel do botão "Adicionar bot" |
| `--color-dot-empty` | `#465063` | bolinha de lugar vago |
| `--color-seat-empty-line` | `#8A95A6` | contorno tracejado de lugar vago na mesa em miniatura |

### Texto

| Token | Valor | Uso |
|---|---|---|
| `--color-text` | `#EEF1F4` | texto padrão; também fundo do botão claro e da aba ativa |
| `--color-text-muted` | `#C6CED8` | parágrafos secundários, cabeçalho de tabela |
| `--color-text-soft` | `#D5DBE3` | nome do jogador, links da navegação |
| `--color-text-subtle` | `#AEB8C4` | blinds no topo da mesa, pilha de quem desistiu |
| `--color-text-log` | `#B9C2CE` | histórico de ações da mão |
| `--color-text-badge` | `#E3E8EE` | texto do selo "bot" |
| `--color-ink-on-light` | `#14171E` | texto sobre fundo `#EEF1F4` |
| `--color-ink-on-avatar` | `#10131A` | inicial dentro do avatar |
| `--color-white` | `#FFFFFF` | pilha de quem está na mão, texto do botão "Desistir" |

### Destaque

| Token | Valor | Uso |
|---|---|---|
| `--color-accent` | `#FFB938` | botão primário, anel de foco, slider, anel "Sua vez", bolinha de lugar ocupado, avatar do próprio jogador |
| `--color-accent-hover` | `#FFD07A` | hover de link |
| `--color-ink-on-accent` | `#1D1503` | texto sobre o âmbar |
| `--color-highlight` | `#FFD27F` | linha "Você" nas tabelas |
| `--color-message` | `#FFE0A3` | aviso central da mesa ("Você venceu com…") |

### Mesa

| Token | Valor | Uso |
|---|---|---|
| `--color-felt-light` / `--color-felt` / `--color-felt-dark` | `#23898C` / `#146269` / `#0A3B41` | gradiente do feltro; `#146269` também é o fundo dos painéis de destaque (Liga, Carteira) |
| `--color-felt-edge` | `#0A2C31` | contorno do feltro |
| `--color-felt-line` | `rgba(214,240,238,.24)` | linha interna do feltro e marcação dos lugares das cartas |
| `--color-felt-label` | `#D3E8E7` | rótulo "Pote" |
| `--color-rail-1..4` | `#6A373B`, `#4A2529`, `#371A1E`, `#5A2E32` | borda (rail) da mesa |
| `--color-table-base` | `#0B0506` | base/sombra da mesa; camadas de profundidade vão de `#0B0506` a `#2A1417` |
| `--color-chair-*` | `#4B5263`, `#20242F`, `#2B303C`, `#151821` | cadeiras atrás da mesa |

### Avatares

Cor de fundo do círculo com a inicial, na ordem dos lugares: `#7FC8F8`, `#F2A3C0`, `#B9A5F0`, `#9FE0B0`, `#F5C98B`, `#F5A98B`, `#A8D86E`, `#8FD6D2`. O próprio jogador é sempre `#FFB938`. Oito cores cobrem a mesa de 9 lugares do motor.

### Cartas

| Token | Valor | Uso |
|---|---|---|
| `--card-face` | `linear-gradient(150deg, #FFF, #F4F4F2 60%, #E2E3E4)` | frente |
| `--card-red` | `#C4202F` | copas e ouros |
| `--card-black` | `#1A1D24` | espadas e paus |
| `--card-back` / `-pattern` / `-line` / `-center` | `#7E1A2B` / `#E98C7B` / `#F3D9C9` / `#5C0F1E` | verso: vinho com ondas, moldura e um bagre no centro |
| `--color-icon-wave` | `#8D2637` | ondas do ícone do app, sobre `--card-back` |

### Fichas

Sete valores, cada um com base, pinta (as marcas da borda) e tinta (o número). A pilha usa ainda uma cor de lateral.

| Valor | Base | Pinta | Tinta | Lateral (pilha) |
|---|---|---|---|---|
| 1 | `#E9E2D0` | `#2F6F8F` | `#1F4A60` | `#B5AD98` |
| 5 | `#C22F35` | `#F6EBDD` | `#8E1B22` | `#841A20` |
| 25 | `#1E8A5A` | `#F3E3B0` | `#0F5B39` | `#115B39` |
| 100 | `#20242C` (ficha) / `#2A2F39` (pilha) | `#D9DEE6` | `#20242C` | `#12151B` |
| 500 | `#6B3FA8` | `#F0B6D2` | `#4B2580` | `#472474` |
| 1000 | `#F0B92B` | `#3A2A12` | `#5A3E08` | `#B5850F` |
| 5000 | `#E3672A` | `#1D3C52` | `#8F3407` | `#A84312` |

A ficha de 100 tem base diferente em `Chip` e `ChipStack` no export. Parece ajuste para a pilha não sumir no fundo escuro, mas não é certeza; vale manter como está até alguém decidir.

## Tipografia

- **Famílias**: `Sofia Sans` (corpo, botões, rótulos), pesos 400, 600 e 700. `Sofia Sans Extra Condensed` (marca, títulos, todos os números de fichas e o valor da carta), pesos 600 e 800. Carregadas do Google Fonts; fallback `sans-serif`.
- **Escala do corpo**: 13 (selo bot) / 14 / 15 / 16 (mesa) / 17 (páginas) / 18 / 19 (parágrafo de abertura, botões grandes) / 20 / 21 (aviso da mesa) px.
- **Escala de display** (Extra Condensed 800): 21–26 (pilha na mesa, apostas), 30 (sua pilha, contadores), 32 (h2 e marca), 34 (pote no celular), 44 (pote no computador), 46 (posição no pódio), `clamp(40px, 5.4cqw, 68px)` (h1), `clamp(60px, 7cqw, 92px)` (saldo da carteira). Só na [Landing](screens/landing.md): h1 `clamp(46px, 7cqw, 88px)`, h2 `clamp(42px, 5.6cqw, 72px)`, h3 `clamp(30px, 3cqw, 38px)`.
- **Pesos**: 400 texto, 600 rótulos e links, 700 botões e destaques, 800 só na fonte de display.
- **Line-height**: 1.45 no corpo das páginas, 1.05 no h2, .98 no h1, .95–1 nos números grandes.
- **Letter-spacing**: `-.015em` no h1, `-.01em` na marca.
- **Números**: formato pt-BR com ponto de milhar (`4.850`, `15.000`). Tabelas usam `font-variant-numeric: tabular-nums`.

## Espaçamento

Valores usados no design, em px: 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 32, 36, 44, 48, 56. Não há grade de 4 ou 8 rígida; os mais frequentes são 8, 12, 14, 16, 20 e 24.

- Gap entre colunas das páginas: 48–56px. Entre blocos de formulário: 20–24px. Entre campo e rótulo: 8px.
- Padding horizontal de botão: 22px. De painel: 24px (ou `clamp(14px, 2cqw, 28px)` nos painéis de lista).

## Raios de borda

5 (selo bot) / 9 (lugar da carta no feltro) / 10 (botão pequeno, opção) / 12 (botão, input) / 14 (botão de ação da mesa, placa no celular) / 16 (pódio, barra do jogador no celular) / 20 (painel) / 34–37 (placa do jogador, em pílula) / 50% (avatar, bolinhas, botão do dealer). A carta usa `.8em`, relativo à largura.

## Sombras / elevação

| Nível | Valor |
|---|---|
| `--shadow-seat` | `0 10px 22px rgba(0,0,0,.5), inset 0 0 0 1.5px #3A4352` |
| `--shadow-seat-me` | `0 12px 26px rgba(0,0,0,.55)` + anel de 2.5px (âmbar na vez, `#3A4352` fora dela) |
| `--shadow-seat-mobile` | `0 6px 14px rgba(0,0,0,.5), inset 0 0 0 1.5px #3A4352` |
| `--shadow-card` | `0 .5em 1.1em rgba(0,0,0,.45)` |
| `--shadow-card-glow` | `0 0 0 .3em #FFB938, 0 1em 2em rgba(0,0,0,.5)` (cartas da mão vencedora) |
| `--shadow-chip` | `drop-shadow(0 5px 7px rgba(0,0,0,.45))` |
| `--shadow-stack` | `drop-shadow(0 6px 6px rgba(0,0,0,.5))` |
| `--shadow-dealer` | `0 5px 0 #9BA1A9, 0 12px 12px rgba(0,0,0,.5)` |
| `--shadow-text-message` | `0 2px 6px rgba(0,0,0,.6)` |

Painéis não têm sombra: a elevação vem só da cor (`#0E1118` → `#1B202B` → `#2C3341` → `#3A4352`).

## Breakpoints

O design não usa media queries de largura. As páginas se adaptam com `flex-wrap`, `flex-basis` mínimo de 280–340px por coluna e unidades de container (`cqw`, com `container-type: inline-size` na raiz da página). Os artboards têm três larguras:

- **Celular**: 390px (todas as telas `*Mobile`).
- **Computador**: 1280px (páginas) e 1440×900 (mesa).

A mesa é a exceção: tem dois layouts fixos e distintos (1440×900 deitada, 390×844 em pé). A troca entre eles fica para o `/plan` decidir.

## Grid / layout

- Container de página: `max-width: 1240px`, centralizado, padding `clamp(20px,3.5cqw,44px) clamp(16px,4cqw,48px) 48px`.
- Layout fluido de duas colunas que vira uma no celular. Sem grade de colunas fixa.
- Mesa: posicionamento absoluto sobre um plano em perspectiva (`perspective: 1100px`, mesa com `rotateX(50deg)` no computador e `rotateX(42deg)` no celular).

## Iconografia

Quase não há ícones: a interface é de texto. Os únicos desenhos são SVGs próprios: os quatro naipes (grade 24×24, preenchidos), o bagre na ficha e no verso da carta, o bagre de espadas da [marca](components.md#brand) e dos ícones do app, a ficha e a pilha de fichas. Não vêm de biblioteca de ícones.

## Estados

- **Hover**: só links mudam (`#FFB938` → `#FFD07A`). Botões não têm hover no design.
- **Focus**: `outline: 3px solid #FFB938; outline-offset: 3px` em botões e inputs (`:focus-visible`).
- **Selecionado**: opções e abas ativas ficam com fundo `#EEF1F4` e texto `#14171E`; as inativas, `#2C3341` (opções) ou transparente (abas). Usa `aria-pressed` nas opções.
- **Opção com miniatura** (tela Personalizar mesa): selecionada com anel `0 0 0 3px #EEF1F4` e nome em `#FFFFFF`; não selecionada com `0 0 0 1px #3A4352` e `#C6CED8`. Também usa `aria-pressed`.
- **Vez do jogador**: anel âmbar de 2.5px na placa, texto "Sua vez" e uma barra âmbar que esvazia em 20s.
- **Fora da mão**: pilha em `#AEB8C4` e cartas somem.
- **Disabled**: não definido no design.
- **Erro**: não definido no design.
- **Alvo de toque**: tudo que é clicável tem no mínimo 44px de altura.
- **Movimento reduzido**: `prefers-reduced-motion: reduce` tira o deslocamento, mas mantém o ritmo da mão e o relógio da vez. Ver [Reduzir movimento](#reduzir-movimento).

## Movimento

Fonte: `docs/brief/reference/prototype.html`, que é a referência de comportamento da mesa. As animações de lá usam a Web Animations API (`anim()`), com curva padrão `cubic-bezier(.2,.8,.2,1)` quando nenhuma é dada. Os artboards `Main.dc.html` e `TableMobile.dc.html` têm valores próximos, mas simplificados; as diferenças estão no fim desta seção.

### Curvas

| Token | Valor | Onde |
|---|---|---|
| `--ease-out-snap` | `cubic-bezier(.2,.8,.2,1)` | padrão: aposta, distribuição, cartas da mesa chegando |
| `--ease-flip` | `cubic-bezier(.3,.7,.2,1)` | carta virando |
| `--ease-pot` | `cubic-bezier(.5,0,.2,1)` | pote indo para o vencedor |
| `ease-in` | — | apostas recolhidas ao pote, cartas indo embora ao desistir |
| `ease-out` | — | cartas do adversário crescendo no showdown |
| `ease` (padrão do CSS) | — | botão do dealer mudando de lugar |
| `linear` | — | relógio da vez |

### Animações

| Animação | Duração | Curva | Detalhe |
|---|---|---|---|
| Ficha indo do jogador para a frente dele (aposta, blind) | 300ms | `--ease-out-snap` | sai da posição das cartas do jogador, de `scale(.7)` e opacidade 0 |
| Apostas recolhidas ao pote no fim da rodada | 400ms | `ease-in` | todas juntas, terminam em `scale(.85)` e opacidade .3 |
| Distribuição das cartas da mão | 420ms por carta | `--ease-out-snap` | saem do botão do dealer girando (`rotate(-200deg) scale(.45)`); duas voltas, uma carta por jogador, 110ms entre uma carta e a próxima |
| Cartas da mesa chegando (flop, turn, river) | 620ms | `--ease-out-snap` | entram do alto girando 24° e deslizam até o lugar |
| Cartas da mesa virando | 500ms | `--ease-flip` | uma por vez, 120ms entre elas, depois de chegarem |
| Carta virando (qualquer) | 500ms | `--ease-flip` | `rotateY(180deg)` → `none`, com `backface-visibility: hidden` |
| Cartas indo embora ao desistir | 300ms | `ease-in` | vão em direção ao centro, giram 30° e encolhem para `scale(.4,.28)` |
| Cartas do adversário no showdown | 350ms | `ease-out` | crescem para `scale(1.25)`; um jogador por vez, 260ms entre eles |
| Pote indo para o vencedor | 800ms | `--ease-pot` | uma pilha por vencedor, todas ao mesmo tempo |
| Botão do dealer mudando de lugar | 600ms | `ease` | transição de `left`/`top` |
| Relógio da vez | 20s | `linear` | barra âmbar que esvazia; depois, a reserva (abaixo) |

### Ritmo da mão (pausas sem movimento)

Esperas entre os passos, todas no protótipo (`wait()`):

| Momento | Pausa |
|---|---|
| Antes dos blinds, no começo da mão | 450ms |
| Depois de distribuir, antes da primeira vez | 450ms |
| Depois de cada ação | 160ms (mais 200ms se foi "Passar") |
| Bot pensando | 800–2000ms, sorteado |
| Depois das cartas da mesa virarem | 500ms; 1100ms se já há cartas abertas (all-in sem mais apostas) |
| Depois de abrir todas as cartas no showdown | 350ms, e mais 500ms antes do acerto |
| Mão vencedora destacada antes de o pote sair | 1300ms no showdown; 500ms quando todos desistiram |
| Depois do pote chegar, antes da próxima mão | 2300ms no showdown; 900ms quando todos desistiram |

**Velocidade**: quando o próprio jogador desiste, o resto da mão roda a meia velocidade (todas as durações e pausas × .5) e aparece o botão "Pular", que acelera para × .08. Na hora do acerto a velocidade volta a no mínimo × .5, para o resultado ser visto.

**Relógio da vez e reserva**: 20s por jogada. Passado esse tempo, a barra fica `#FF7A5C` e consome uma reserva de 30s por sessão. Acabou a reserva, o jogador passa (se pode) ou desiste. O relógio para quando a aba fica escondida. No produto quem conta o tempo é o servidor; a barra só mostra.

### Reduzir movimento

Com `prefers-reduced-motion: reduce`, o protótipo:

- **Desliga todas as transições e animações de CSS** (`*, *::before, *::after { animation: none !important; transition: none !important }`). Carta vira, botão do dealer muda de lugar e cartas do showdown crescem sem transição.
- **Pula as animações de JS**: `anim()` retorna na hora, sem animar. Fichas, cartas e pote aparecem direto na posição final.
- **Mantém o ritmo**: as pausas da tabela acima continuam. A mão não fica mais rápida, só sem deslocamento, e o jogador consegue acompanhar quem agiu.
- **Mantém o relógio da vez**: a barra é atualizada a cada 100ms por JS, então continua encolhendo, em passos, sem transição.
- **Não mexe no som**: som tem botão próprio ("Som"/"Mudo").

Em `tokens.css`, o bloco `@media (prefers-reduced-motion: reduce)` zera todas as durações de animação e mantém `--dur-turn-clock`.

### Diferenças nos artboards

Os artboards da mesa são uma versão estática ou simplificada do protótipo:

| O quê | Artboard | Protótipo |
|---|---|---|
| Aposta | 400ms | 300ms |
| Distribuição | só as duas cartas do jogador, 450ms, a 2ª com +180ms | todas as cartas, 420ms, 110ms entre cartas |
| Cartas da mesa | 450ms, intervalo de 110ms, viram 300ms depois | 620ms, depois viram uma a uma com 120ms entre elas |
| Pote para o vencedor | 900ms, depois de 1.3s (showdown) ou .4s | 800ms, depois de 1300ms ou 500ms |
| Mão vencedora | as cartas da mesa que formam a mão sobem 14px com brilho | as cinco cartas da mão ganham brilho, as outras escurecem (`brightness(.62)`) |
| Relógio com movimento reduzido | animação CSS, que para cheia | atualizado por JS, continua encolhendo |

Quando divergem, vale o protótipo, que é a referência de comportamento.

## Temas da mesa

A aparência da mesa tem três partes que se combinam livremente: 8 cenários, 8 mesas e 6 versos. Há 7 combinações prontas. A fonte é `assets/themes/themes.json`, que traz códigos, ids, nomes e cores; as artes são os SVGs ao lado dele. O padrão é C0 + M0 + V0, marcado como "atual" no canvas.

Os ids em inglês do `themes.json` valem para o código. Os artboards usam outros, em português, na coluna "No canvas".

### Cenários

Arte de 1440×900 que cobre a tela toda (`object-fit: cover`, alinhada ao topo). No computador fica centralizada na horizontal. No celular, `object-position` usa o foco da tabela.

| Código | Id | Nome | No canvas | Foco no celular |
|---|---|---|---|---|
| C0 | `tournament-night` | Noite de torneio | `noite` | 50.0% |
| C1 | `corner-bar` | Boteco | `boteco` | 45.9% |
| C2 | `rooftop` | Laje | `laje` | 28.3% |
| C3 | `riverside` | Beira do rio | `rio` | 26.4% |
| C4 | `june-festival` | Festa junina | `junina` | 98.6% |
| C5 | `boardwalk` | Calçadão | `calcadao` | 38.1% |
| C6 | `backyard` | Quintal | `quintal` | 0.0% |
| C7 | `cordel-backlands` | Sertão de cordel | `sertao` | 86.9% |

### Mesas

Arte de 1120×760 vista de cima, com borda, feltro e linha interna: é o plano da mesa antes da perspectiva. "Lateral" é a cor da espessura da mesa.

| Código | Id | Nome | No canvas | Feltro (claro, médio, escuro) | Lateral |
|---|---|---|---|---|---|
| M0 | `classic` | Clássica | `classica` | `#23898C`, `#146269`, `#0A3B41` | `#2A1417` |
| M1 | `snooker` | Sinuca | `sinuca` | `#25783E`, `#1A5F33`, `#0E3F20` | `#2A1209` |
| M2 | `tin` | Mesa de lata | `lata` | `#B5342A`, `#8F241E`, `#5F1512` | `#4A5259` |
| M3 | `cane` | Palhinha | `palhinha` | `#5F7038`, `#45532A`, `#2A3419` | `#25110A` |
| M4 | `portuguese-stone` | Pedra portuguesa | `ondas` | `#1B7467`, `#125C53`, `#083A35` | `#4A4D4E` |
| M5 | `chita` | Chita | `chita` | `#5E2A6E`, `#451C54`, `#2A0F36` | `#5A1029` |
| M6 | `azulejo` | Azulejo | `azulejo` | `#2C66B4`, `#1E4A8C`, `#112E5C` | `#5D6E7A` |
| M7 | `leather` | Couro de vaqueiro | `couro` | `#A5522C`, `#7E3A1E`, `#512211` | `#3A1D0C` |

### Versos

Arte de 90×130, dentro da moldura `#F4F4F2` da carta (margem de .45em, raio interno de .5em).

| Código | Id | Nome | No canvas |
|---|---|---|---|
| V0 | `bagre` | Bagre | `bagre` |
| V1 | `azulejo` | Azulejo | `azulejo` |
| V2 | `chita` | Chita | `chita` |
| V3 | `cordel` | Cordel | `cordel` |
| V4 | `cane` | Palhinha | `palhinha` |
| V5 | `portuguese-stone` | Pedra portuguesa | `ondas` |

### Combinações prontas

Não têm id no `themes.json`, só código e nome.

| Código | Nome | Cenário | Mesa | Verso |
|---|---|---|---|---|
| K1 | Boteco | Boteco | Mesa de lata | Azulejo |
| K2 | Laje | Laje | Azulejo | Azulejo |
| K3 | Pesqueiro | Beira do rio | Palhinha | Bagre |
| K4 | Arraiá | Festa junina | Chita | Chita |
| K5 | Orla | Calçadão | Pedra portuguesa | Pedra portuguesa |
| K6 | Domingo de churrasco | Quintal | Sinuca | Palhinha |
| K7 | Sertão | Sertão de cordel | Couro de vaqueiro | Cordel |

### O que não muda com o tema

Placas, cadeiras, fichas, frente das cartas, botão do dealer, botões, cores de texto e âmbar são os mesmos em todas as prévias.

### Cuidados para implementar

- **Mesa em pé**: o export só traz a arte deitada. As prévias do celular mostram a borda redesenhada para o formato em pé (360×600), com linha interna, que a mesa atual do celular não tem. Girar a arte deitada muda a proporção (1120:760 para 600:360) e distorce o desenho da borda. O `/plan` decide como obter a versão em pé.
- **Padrão**: `classic.svg`, `tournament-night.svg` e `bagre.svg` são quase iguais ao que a mesa já desenha, mas não idênticos (paradas do gradiente do feltro, cor da linha interna, traço da moldura do verso).
- **Ids repetidos**: os SVGs repetem ids internos entre si (`gl` nas mesas, `pbVig` nos cenários). Usados como arquivo de imagem não há conflito; embutidos na mesma página, há.
- **Peso**: 208 KB em cenários e 67 KB em mesas, sem compressão. O maior cenário tem 40 KB (15 KB com gzip).
- **Contraste**: o texto solto sobre o feltro (pote, apostas, aviso) e sobre o cenário (topo, últimas ações) não tem fundo próprio. As prévias não mostram o aviso nem as últimas ações.

## Modo escuro

O design só tem tema escuro. Não há tema claro.

## Tokens em código

- **Arquivo gerado**: `design/tokens.css`
- **Temas**: `--table-<id>-felt-light/felt/felt-dark/edge` repetem as cores do `themes.json`. As artes continuam nos SVGs de `design/assets/themes/`.
- **Formato**: CSS custom properties em `:root` (formato definido em `.specify/memory/architecture.md`: CSS Modules com tokens em custom properties)
- **Como consumir**: copiar para `web/src/shared/styles/tokens.css` e importar uma vez no entrypoint do front (`main.tsx`). Os `*.module.css` usam `var(--color-accent)`, `var(--radius-md)` etc. As fontes Sofia Sans e Sofia Sans Extra Condensed entram pelo `index.html`. `design/tokens.css` continua sendo a referência; se o design mudar, roda-se `/design-import` de novo e a cópia em `web/` é atualizada à mão.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import.
     Ex.: decisões de mapeamento, tokens que o design não cobre, exceções. -->
<!-- SDD:MANUAL:FIM -->
