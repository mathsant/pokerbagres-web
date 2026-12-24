# Componentes Reutilizáveis

**Última atualização**: 2026-12-24

<!--
Inventário dos componentes que aparecem repetidos no design (em 2+ telas) ou que o
design marca explicitamente como reutilizáveis. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.

Um bloco `## [Nome]` por componente, seguindo o modelo abaixo.
-->

`TopBar`, `MiniTable`, `ChipStack`, `Chip`, `PlayingCard`, `Brand`, `HeroTable`, `Scene`, `TableSurface`, `CardBack` e `ThemePreview` são marcados como peças reutilizáveis no próprio design: ficam na página "Peças" do canvas, como artboards próprios, e as telas os importam com `dc-import`. Os demais aparecem repetidos em 2 ou mais artboards.

Cada tela tem dois artboards, um de computador e um de celular (`X` e `XMobile`; na mesa, `Main` e `TableMobile`), mas um só arquivo em `screens/`, com as seções "Computador" e "Celular". `Chip`, `ChipStack`, `PlayingCard`, `TopBar`, `MiniTable`, `Brand`, `HeroTable`, `Scene`, `TableSurface`, `CardBack` e `ThemePreview` são componentes, não telas.

## Folha de referência: ChipSet

`assets/ChipSet.dc.html` (1440×780, página "Mesa" do canvas, título "Fichas e cartas") não é tela nem componente: é a folha de referência das fichas e cartas, para conferir a implementação de [Chip](#chip), [ChipStack](#chipstack) e [PlayingCard](#playingcard). Nunca aparece no fluxo do produto.

Sobre o feltro (`radial-gradient` de `#1C7C80` a `#0A3B41`, padding 56×72px), três faixas:

1. Título "Fichas e cartas" (display 800 56px).
2. As sete fichas de 168px lado a lado: 1, 5, 25, 100, 500, 1000, 5000.
3. Quatro pilhas de 112px com o valor embaixo (81, 675, 3.375, 17.600) e quatro cartas de 150px: verso, A de copas, 10 de paus, Q de ouros.

Os valores das pilhas e as cartas são exemplos escolhidos para mostrar a decomposição e as cores, não requisitos. Se o `/plan` achar útil, a folha pode virar uma página de desenvolvimento (catálogo de componentes).

## Folhas de referência: ícones e imagem de compartilhamento

Páginas "Ícone" e "Landing page" do canvas. Não são telas nem componentes: são a origem dos arquivos de ícone e da prévia do link.

- `assets/IconDirections.dc.html`: as três direções. A escolhida é a **C, "Bagre de espadas"**: o naipe é a cabeça e a haste são os bigodes do queixo. A e B ficam só como registro.
- `assets/AppIcon.dc.html` (1024×1024): ícone do app, com fundo `#7E1A2B` até a borda, ondas `#8D2637`, bagre `#F3D9C9` a 80% e olhos e boca `#5C0F1E`. Sem cantos arredondados: o sistema aplica a máscara.
- `assets/AppIconMaskable.dc.html` (1024×1024): o mesmo, com o bagre a 72%, dentro do círculo central de 80%.
- `assets/IconKit.dc.html`: prévias com as máscaras do iOS e do Android; o **favicon**, que é outro desenho (grade 32×32, canto de raio 7, sem ondas e sem boca, bigodes em traço de 1.9); a versão de uma cor; e a marca sobre claro (bagre `#7E1A2B`, letras `#0E1118`).
- `assets/ShareImage.dc.html` (1200×630): marca de 84px, "Poker com os amigos, sem valer dinheiro" em display 98px e a [HeroTable](#herotable) sem jogadores, cortada embaixo.

## Folhas de referência: temas da mesa

Página "Personalização" do canvas. Mostram as opções lado a lado, para conferir a implementação; não são telas nem componentes.

- `assets/OptionsKits.dc.html` e `assets/OptionsPhones.dc.html`: as 7 combinações (K1 a K7), no computador e no celular
- `assets/OptionsScenes.dc.html`: os 8 cenários com a mesa Clássica
- `assets/OptionsTables.dc.html`: as 8 mesas no cenário Noite de torneio
- `assets/OptionsBacks.dc.html`: os 6 versos

Os artboards apontam para imagens (`/_blob/…`) que não vieram no export e não abrem fora do Claude Design. Para ver as combinações, use `assets/previews/`.

---

## Brand

**Descrição**: marca horizontal: o bagre de espadas e o nome "PokerBagres".

**Onde aparece**: [Landing](screens/landing.md) (topo e rodapé), [TopBar](#topbar), [Mesa](screens/table.md) (computador)

**Variantes**: bagre `#F3D9C9` e letras `#EEF1F4` sobre fundo escuro (a usada nas telas); bagre `#7E1A2B` e letras `#0E1118` sobre claro (só na folha IconKit)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `height` | number | 24..160 | 44 | altura em px; a largura é altura × 505 / 110 |

Alturas usadas: 48 e 38 (topo da landing no computador e no celular), 44 (TopBar), 40 (Mesa), 34 (rodapé).

**Estados**: —

**Tokens usados**: `--card-back-line`, `--color-text`

**Observações de implementação**: SVG `viewBox 0 0 505 110`, `role="img"` com `aria-label="PokerBagres"`. As letras já são curvas, então não dependem da fonte. O bagre da ficha e do verso da carta é outro desenho e não muda.

---

## HeroTable

**Descrição**: ilustração parada da mesa do jogo em perspectiva, com cadeiras, feltro, cartas, pilhas, pote e, opcionalmente, cinco jogadores.

**Onde aparece**: [Landing](screens/landing.md) (abertura e moldura de tela); folha ShareImage

**Variantes**: com jogadores (computador), sem jogadores (celular e ShareImage)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `people` | boolean | — | `true` | mostra as placas dos jogadores |

**Estados**: —

**Tokens usados**: `--bg-rail`, `--bg-felt`, `--bg-chair`, `--color-felt-*`, `--color-avatar-*`, `--shadow-seat`, `--ease-out-snap`

**Observações de implementação**: desenhada em 1440×900 e reduzida pela largura disponível (altura = 692/1440 da largura; no design, com `ResizeObserver`). Mesma geometria da [Mesa](screens/table.md): `perspective: 1100px`, `rotateX(50deg)`. Usa [PlayingCard](#playingcard) e [ChipStack](#chipstack). É decorativa (`aria-hidden`) e não representa uma mesa real: não recebe estado do servidor. As cartas entram com `pbDeal` (.5s, começando entre 0 e .73s), sem animação com movimento reduzido.

---

## TopBar

**Descrição**: barra do topo das páginas fora da mesa: [marca](#brand), navegação principal e saldo da carteira.

**Onde aparece**: [Início](screens/home.md), [Criar mesa](screens/create-table.md), [Entrar na mesa](screens/join-table.md), [Sit & Go](screens/sit-and-go.md), [Resultado do Sit & Go](screens/sit-and-go-result.md), [Liga](screens/league.md), [Carteira](screens/wallet.md)

**Variantes**: conta (com saldo) e convidado (sem saldo)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `active` | enum | `home` \| `sitAndGo` \| `league` \| nenhum | `home` | aba marcada como ativa |
| `balance` | number | inteiro de fichas | — | saldo da carteira, formatado em pt-BR |
| `guest` | boolean | — | `false` | esconde o saldo (convidado sem conta) |

**Estados**: aba ativa (fundo `#EEF1F4`, texto `#14171E`), aba inativa (transparente, texto `#D5DBE3`)

**Tokens usados**: [Brand](#brand) de 44px, `--color-text-soft`, `--radius-sm`, `--touch-min`, `--container-max`

**Observações de implementação**: abas "Mesas", "Sit & Go" e "Liga" dentro de `<nav aria-label="Principal">`. O saldo é um link para a Carteira, com `ChipStack` de 30px ao lado do número (26px, display). No celular a navegação vai para uma segunda linha (`order: 3`, `flex-wrap`). No MVP só a aba "Mesas" tem destino; o `/plan` decide o que mostrar das outras até suas features existirem.

---

## Button

**Descrição**: botão ou link com cara de botão, usado em todas as ações fora da mesa.

**Onde aparece**: todas as telas

**Variantes**: `primary` (âmbar), `light` (claro), `secondary` (grafite)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `variant` | enum | `primary` \| `light` \| `secondary` | `primary` | `#FFB938`/`#1D1503`, `#EEF1F4`/`#14171E`, `#2C3341`/`#EEF1F4` |
| `size` | enum | `sm` (44) \| `md` (48–52) \| `lg` (56) \| `xl` (58–60) | `lg` | altura mínima; `xl` usa fonte 19px |
| `fullWidth` | boolean | — | `false` | ocupa a largura do contêiner |
| `href` | string | — | — | se presente, renderiza `<a>` |

**Estados**: default, focus (anel âmbar de 3px). Hover e disabled não estão no design.

**Tokens usados**: `--radius-md`, `--font-body` 700 17px, padding horizontal 22px, `--focus-ring`

**Observações de implementação**: a mesa usa botões próprios (raio 10–14px) que ficam em [ActionBar](#actionbar), não este. Variante quadrada de 48×48 com "−" e "+" no seletor de bots de [Criar mesa](screens/create-table.md).

---

## TextInput

**Descrição**: campo de texto de uma linha com rótulo acima.

**Onde aparece**: [Landing](screens/landing.md), [Início](screens/home.md), [Criar mesa](screens/create-table.md), [Entrar na mesa](screens/join-table.md)

**Variantes**: `md` (52px, fonte 17–18px), `lg` (58px, fonte 600 20px, apelido)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `label` | string | — | — | rótulo 600 acima do campo, ligado por `for` |
| `size` | enum | `md` \| `lg` | `md` | altura e fonte |
| `maxLength` | number | — | — | 24 no nome da mesa, 12 no apelido |
| `placeholder` | string | — | — | ex.: "Seu apelido" |

**Estados**: default, focus (anel âmbar). Erro não está no design.

**Tokens usados**: `--color-bg` de fundo, borda 1.5px `--color-border`, `--radius-md`, padding 16–18px

**Observações de implementação**: no Início fica lado a lado com um `Button light` ("Entrar").

---

## Panel

**Descrição**: bloco de fundo destacado que agrupa listas, tabelas ou chamadas.

**Onde aparece**: [Início](screens/home.md), [Criar mesa](screens/create-table.md), [Sit & Go](screens/sit-and-go.md), [Resultado do Sit & Go](screens/sit-and-go-result.md), [Liga](screens/league.md), [Carteira](screens/wallet.md)

**Variantes**: `surface` (`#1B202B`), `felt` (`#146269`, chamada de destaque: próxima partida, recarga)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `tone` | enum | `surface` \| `felt` | `surface` | cor de fundo |
| `title` | string | — | — | h2 opcional (display 800 32px) |

**Estados**: —

**Tokens usados**: `--radius-2xl`, padding 24px ou `6px clamp(14px,2cqw,26px)` em listas

**Observações de implementação**: sem sombra nem borda. Listas internas separam itens com `border-top: 1px solid #2F3745` a partir do segundo.

---

## DataTable

**Descrição**: tabela de dados com cabeçalho discreto e linhas separadas por fio.

**Onde aparece**: [Sit & Go](screens/sit-and-go.md), [Resultado do Sit & Go](screens/sit-and-go-result.md), [Liga](screens/league.md), [Carteira](screens/wallet.md)

**Variantes**: com ou sem linha destacada

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `columns` | lista | rótulo, alinhamento, largura % | — | cabeçalho |
| `rows` | lista | — | — | conteúdo; 1ª célula é `<th scope="row">` |
| `highlightRow` | índice | — | — | linha do próprio jogador em `#FFD27F` 700 |
| `ariaLabel` | string | — | — | obrigatório (ex.: "Classificação final") |

**Estados**: linha normal, linha destacada ("Você")

**Tokens usados**: `--color-divider`, `--color-text-muted` no cabeçalho, `--color-highlight`, padding de célula 12px 10px

**Observações de implementação**: CSS da classe `.pbt` no export: `border-collapse: separate`, `tabular-nums`, `white-space: nowrap` nas `td`, sem padding na primeira e na última coluna. Números à direita.

---

## SeatDots

**Descrição**: fileira de bolinhas que mostra lugares ocupados e vagos, seguida do texto "N de M".

**Onde aparece**: [Início](screens/home.md), [Sit & Go](screens/sit-and-go.md)

**Variantes**: 11px (lista de mesas), 13px (Sit & Go)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `taken` | number | 0..`total` | — | lugares ocupados (`#FFB938`) |
| `total` | number | 2..9 | — | total de lugares (vagos em `#465063`) |
| `mine` | number | índice | — | lugar do próprio jogador em `#FFFFFF` |
| `size` | number | 11 \| 13 | 11 | diâmetro |

**Estados**: —

**Tokens usados**: `--color-accent`, `--color-dot-empty`, `--color-white`

**Observações de implementação**: as bolinhas são `aria-hidden`; o texto ao lado ("4 de 6", "Cheio, começando") carrega a informação.

---

## MiniTable

**Descrição**: desenho da mesa vista de cima, em SVG, com os lugares ocupados (inicial e cor) e vagos (+ tracejado).

**Onde aparece**: [Landing](screens/landing.md), [Início](screens/home.md), [Criar mesa](screens/create-table.md), [Entrar na mesa](screens/join-table.md)

**Variantes**: com ou sem pilhas de fichas no centro

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `seats` | lista | `{ initial, color, caption? }` ou vazio | 6 lugares de exemplo | um item por lugar; vazio = lugar livre |
| `piles` | lista de number | — | `[675, 3375]` | pilhas no centro; `[]` para nenhuma |

**Estados**: lugar ocupado, lugar vago, lugar com legenda ("você", "bot", nome)

**Tokens usados**: gradientes de feltro, rail e cadeira; cores de avatar; `--color-seat-empty-line`

**Observações de implementação**: `viewBox 0 0 560 372`, largura 100%. Lugares distribuídos em elipse a partir de baixo (o primeiro é o do jogador), com escala de .86 a 1.02 para dar profundidade. `role="img"` com `aria-label` "Mesa com X de N lugares ocupados".

---

## PlayingCard

**Descrição**: carta de baralho com frente e verso, que vira em 3D.

**Onde aparece**: [Mesa](screens/table.md) (computador e celular), [Landing](screens/landing.md); folha de referência [ChipSet](#folha-de-referência-chipset)

**Variantes**: virada para cima, virada para baixo, com brilho (mão vencedora)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `rank` | enum | `A K Q J 10 9 8 7 6 5 4 3 2` | `K` | valor |
| `suit` | enum | `s` \| `h` \| `d` \| `c` | `s` | espadas, copas, ouros, paus |
| `faceUp` | boolean | — | `true` | gira 180° no eixo Y para mostrar o verso |
| `glow` | boolean | — | `false` | anel âmbar da mão vencedora |
| `width` | number | 30..200 | 140 | altura = largura × 1.4 |
| `flipDelay` | string | ex.: `.3s` | `0s` | atraso da virada |

**Estados**: frente, verso, virando, com brilho

**Tokens usados**: `--card-*`, `--shadow-card`, `--shadow-card-glow`, `--ease-flip`, `--dur-flip`

**Observações de implementação**: tudo dimensionado em `em` com `font-size = largura / 10`. Valor no canto superior esquerdo (display 800, 3.5em) com o naipe embaixo, e um naipe grande no canto inferior direito. `role="img"` com rótulo "K de espadas" ou "Carta virada". **Carta virada de outro jogador não deve receber `rank`/`suit` do servidor**: o componente precisa aceitar o verso sem saber a carta.

---

## Chip

**Descrição**: ficha de poker vista de frente, com o valor no centro.

**Onde aparece**: [Sit & Go](screens/sit-and-go.md), [Landing](screens/landing.md); folha de referência [ChipSet](#folha-de-referência-chipset)

**Variantes**: 1, 5, 25, 100, 500, 1000, 5000

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `value` | enum | `1` \| `5` \| `25` \| `100` \| `500` \| `1000` \| `5000` | `100` | define as cores e o número |
| `size` | number | 24..240 | 160 | lado em px |

**Estados**: —

**Tokens usados**: `--chip-<valor>-base/spot/ink`, `--shadow-chip`

**Observações de implementação**: SVG `viewBox 0 0 100 100`, `role="img"` com "Ficha de N". Fonte do número: 30 (1–2 dígitos), 27 (3), 23 (4).

---

## ChipStack

**Descrição**: pilha de fichas em perspectiva que decompõe um valor nas fichas da maior para a menor.

**Onde aparece**: [Mesa](screens/table.md), [Resultado do Sit & Go](screens/sit-and-go-result.md), [Carteira](screens/wallet.md), e dentro de [TopBar](#topbar), [MiniTable](#minitable) e [HeroTable](#herotable); folha de referência [ChipSet](#folha-de-referência-chipset)

**Variantes**: qualquer valor de 1 a 20.000

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `amount` | number | inteiro ≥ 1 | 675 | valor a representar |
| `width` | number | 30..160 | 120 | largura; a altura cresce com o número de fichas |

**Estados**: —

**Tokens usados**: `--chip-<valor>-*`, `--chip-100-stack-base`, `--shadow-stack`

**Observações de implementação**: decomposição gulosa em 5000, 1000, 500, 100, 25, 5, 1, com no máximo 12 fichas. Pequeno deslocamento horizontal alternado (`0, 1.6, -1.2, .8, -1.7, 1.1`) para não ficar uma coluna perfeita. É decorativo (`aria-hidden`): o valor em texto sempre vem ao lado. O cálculo é só visual, não é regra de poker; o valor vem do servidor.

---

## PlayerSeat

**Descrição**: placa de um jogador na mesa: avatar com inicial, nome, selo "bot" e pilha.

**Onde aparece**: [Mesa](screens/table.md), nos artboards de computador e de celular

**Variantes**: `desktop` (pílula 196×68 com avatar de 52px), `mobile` (96×48, raio 14, sem avatar), `me` (barra própria do jogador, ver Observações)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `name` | string | até 12 caracteres | — | apelido |
| `stack` | number | inteiro | — | fichas na mesa, em display 800 |
| `color` | string | cor de avatar | — | fundo do avatar |
| `isBot` | boolean | — | `false` | mostra o selo "bot" |
| `inHand` | boolean | — | `true` | `false` deixa a pilha em `#AEB8C4` e tira as cartas |
| `scale` | number | .9..1 | 1 | lugares do fundo ficam menores |

**Estados**: na mão, na vez (anel âmbar), desistiu (pilha `#AEB8C4`), all-in ("All-in" no lugar da pilha), bot (selo), mostrando cartas (showdown), lugar vazio ("Adicionar bot"/"Pôr bot"). Detalhe de cada um em [Mesa → Estados](screens/table.md#estados).

**Tokens usados**: `--color-surface`, `--shadow-seat` / `--shadow-seat-mobile`, `--color-text-soft`, `--radius-pill`

**Observações de implementação**: as duas cartas do jogador ficam perto da placa, achatadas (`scaleY(.64)`) enquanto viradas. O próprio jogador usa uma barra maior (240×74 no computador, largura total e 56 de altura no celular) com "Sua vez" ou "Você", a pilha, o anel âmbar na vez e a barra do relógio. Lugar vago mostra o botão "Adicionar bot" (computador) ou "Pôr bot" (celular): pílula translúcida `rgba(27,32,43,.88)` com anel `#5B6678`.

---

## PotDisplay

**Descrição**: pote no centro da mesa: pilha de fichas e o total.

**Onde aparece**: [Mesa](screens/table.md), nos dois artboards

**Variantes**: `desktop` (pilha de 58px, total em 44px), `mobile` (pilha de 44px, total em 34px)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `amount` | number | inteiro | — | total do pote, incluindo apostas da rodada |
| `chipsAmount` | number | inteiro | — | o que já foi recolhido ao centro (desenha a pilha) |

**Estados**: vazio (só o número), com fichas, indo para o vencedor (desloca até a placa em `--dur-pot`, 800ms no protótipo)

**Tokens usados**: `--color-felt-label`, `--font-display`, `--dur-pot`, `--ease-pot`

**Observações de implementação**: rótulo "Pote" em 600 14–15px acima do número. Apostas da rodada corrente ficam na frente de cada jogador como `ChipStack` + valor, e entram no pote ao fim da rodada. O design não mostra potes paralelos (side pots); ver [Mesa](screens/table.md).

---

## ActionBar

**Descrição**: controles da vez do jogador: atalhos de aposta, slider e os três botões de ação.

**Onde aparece**: [Mesa](screens/table.md), nos dois artboards

**Variantes**: `desktop` (botões de 72px, 480px de largura, à direita embaixo), `mobile` (botões de 60px, largura total, sem "All-in" nos atalhos)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `toCall` | number | inteiro | — | valor para pagar ("Pagar 200") |
| `minRaise` / `maxRaise` | number | inteiro | — | limites do slider, vindos do servidor |
| `raiseTo` | number | inteiro | — | valor escolhido ("Aumentar para 600") |
| `step` | number | — | 25 | passo do slider no design |
| `onFold` / `onCall` / `onRaise` | ação | — | — | pedidos ao servidor |

**Estados**: sua vez (visível), fora da vez (escondida), fim da mão (troca por um botão "Próxima mão" de largura total)

**Tokens usados**: `--color-surface-strong` (Desistir), `--color-text` (Pagar), `--color-accent` (Aumentar), `--color-surface-raised` (atalhos), `--radius-lg`, `--radius-sm`

**Observações de implementação**: atalhos "Meio pote", "Pote" e "All-in" (44px, raio 10) só preenchem o slider. Slider com `accent-color: #FFB938` e `aria-label="Valor do aumento"`. O design não mostra "Passar" (check) nem "Pagar" virando "All-in" quando falta pilha; o rótulo dos botões deve vir das ações válidas que o servidor manda. Os limites do slider no protótipo (`2 × aposta` até a pilha) são simplificação: quem decide é o motor.

---

## Scene

**Descrição**: ambiente em volta da mesa, que cobre todo o fundo.

**Onde aparece**: [Mesa](screens/table.md), [Personalizar mesa](screens/customize-table.md) (prévia e miniaturas)

**Variantes**: os 8 cenários de [Temas da mesa](design-system.md#temas-da-mesa)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `id` | enum | ids de `themes.json` | `tournament-night` | qual arte mostrar |
| `mobile` | boolean | — | `false` | usa o foco horizontal do celular |

**Estados**: —

**Tokens usados**: —

**Observações de implementação**: decorativo (`aria-hidden`). `object-fit: cover`, alinhado ao topo. Artes em `assets/themes/scenes/`.

---

## TableSurface

**Descrição**: borda e feltro da mesa. No canvas chama-se `TableTop`; o nome mudou porque o código já tem um `TableTop`, que desenha a mesa inteira.

**Onde aparece**: [Mesa](screens/table.md), [Personalizar mesa](screens/customize-table.md) (prévia e miniaturas)

**Variantes**: as 8 mesas de [Temas da mesa](design-system.md#temas-da-mesa)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `id` | enum | ids de `themes.json` | `classic` | qual arte mostrar |

**Estados**: —

**Tokens usados**: `--table-<id>-*`

**Observações de implementação**: a arte de `assets/themes/tables/` é o plano visto de cima (1120×760); perspectiva, camadas de espessura (cor "Lateral") e sombra são da [Mesa](screens/table.md#perspectiva). Só há arte deitada.

---

## CardBack

**Descrição**: verso da carta.

**Onde aparece**: [Mesa](screens/table.md) (dentro de [PlayingCard](#playingcard)), [Personalizar mesa](screens/customize-table.md)

**Variantes**: os 6 versos de [Temas da mesa](design-system.md#temas-da-mesa)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `id` | enum | ids de `themes.json` | `bagre` | qual arte mostrar |
| `width` | number | 30..300 | 140 | altura = largura × 1.4 |

**Estados**: —

**Tokens usados**: `--card-back-border`, `--radius-card`, `--shadow-card`

**Observações de implementação**: mesma moldura do verso atual de PlayingCard. `role="img"` com "Carta virada" em qualquer verso.

---

## ThemePreview

**Descrição**: prévia parada da mesa com o cenário, a mesa e o verso escolhidos. No canvas são `ThemedTable` e `ThemedTableMobile`.

**Onde aparece**: [Personalizar mesa](screens/customize-table.md); folhas de referência de temas

**Variantes**: deitada (8/5) e em pé (390/844)

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `scene` | enum | ids de cenário | `tournament-night` | cenário |
| `table` | enum | ids de mesa | `classic` | mesa |
| `cardBack` | enum | ids de verso | `bagre` | verso |

**Estados**: —

**Tokens usados**: os de Mesa

**Observações de implementação**: `role="img"` com "Prévia da mesa". Mostra jogadores, cartas e fichas de exemplo, nunca o estado real. No export são imagens prontas que não vieram no pacote; as composições estão em `assets/previews/`.

---

## ThemeOption

**Descrição**: botão com miniatura e nome, para escolher uma parte do tema ou uma combinação.

**Onde aparece**: [Personalizar mesa](screens/customize-table.md)

**Variantes**: combinação (cenário + mesa), cenário, mesa, verso

**Props / parâmetros**:

| Prop | Tipo | Valores | Padrão | Descrição |
|---|---|---|---|---|
| `name` | string | — | — | nome embaixo da miniatura |
| `selected` | boolean | — | `false` | `aria-pressed` |
| `onPick` | ação | — | — | muda a prévia |

**Estados**: selecionada, não selecionada, foco (anel âmbar)

**Tokens usados**: `--ring-option`, `--ring-option-selected`, `--radius-md`, `--color-bg`

**Observações de implementação**: miniatura de largura total e altura fixa por tipo (ver a tela). Nome em 600 15–16px.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import.
     Ex.: componentes que já existem no código e não precisam ser recriados. -->
<!-- SDD:MANUAL:FIM -->
