# Tela: Mesa

**Slug**: `table`
**Arquivo de origem**: `assets/Main.dc.html` (computador, 1440×900, interativo), `assets/TableMobile.dc.html` (celular, 390×844, estático). Comportamento de referência em `docs/brief/reference/prototype.html`.
**Última atualização**: 2026-12-24

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> Nomes ("Mesa de terça", Rafa, Bia, Pintado, Duda), pilhas, blinds e cartas desta tela são exemplos do design, não requisitos.

## Propósito

Onde a mão de Texas Hold'em acontece: o jogador vê a mesa, os outros jogadores, as cartas comunitárias e o pote, e age na sua vez. É uma tela só, com duas composições: mesa deitada no computador e mesa em pé no celular.

## Quando aparece no fluxo

Depois de "Ir para a mesa" em [Criar mesa](create-table.md) ou de "Sentar na mesa" em [Entrar na mesa](join-table.md). Não tem a [TopBar](../components.md#topbar) das outras páginas.

## Perspectiva

A mesa é um plano em 3D visto de quem está sentado no lugar 0. Placas, cartas dos jogadores, apostas, pote e aviso ficam fora do plano, em posição absoluta na tela, já nas coordenadas projetadas.

| | Computador | Celular |
|---|---|---|
| Área da composição | 1440×900 (protótipo: 1440×846) | 390×844 (protótipo: 390×616, sem o rodapé de ações) |
| `perspective` | 1100px | 900px |
| `perspective-origin` | 720px 400px | 195px 330px |
| Plano da mesa | 1120×760, centrado em (720, 400) | 360×600, centrado em (195, 330) |
| Inclinação | `rotateX(50deg)` | `rotateX(42deg)` |
| Raio da borda | 380px | 160px |
| Rail (borda vinho) | 46px | 18px |
| Linha interna do feltro | a 122px da borda | não tem |
| Camadas de espessura (`translateZ`) | −34, −28, −22, −16, −10, −5px | −18, −14, −10, −5px |
| Cartas comunitárias | 112px, gap 14px, a 322px do topo do plano | 56px, gap 6px, a 262px do topo do plano |
| Botão do dealer | 46px | 28px |
| Cadeiras atrás da mesa | 5, decorativas | 5, decorativas |

Para pôr um ponto do feltro na tela, o protótipo usa `proj(X, Y)`: com `a = inclinação` e `s = P / (P − Y·sen a)`, o ponto vai para `(cx + X·s, cy + Y·cos a·s)`.

## Temas

O cenário, a mesa e o verso das cartas podem variar conforme [Temas da mesa](../design-system.md#temas-da-mesa), escolhidos em [Personalizar mesa](customize-table.md). O que este arquivo descreve é o padrão. Posições, placas, cadeiras, fichas e frente das cartas não mudam. Como cada tema fica montado: `../assets/previews/`.

## Lugares

Seis lugares fixos. O lugar 0 é sempre o próprio jogador, embaixo no centro; os outros seguem no sentido horário. Coordenadas na área da composição, em px, do centro de cada elemento (`k` é a escala da placa, para dar profundidade).

**Computador**

| Lugar | Posição | Placa (x, y, k) | Cartas (x, y) | Aposta (x, y) | Dealer (do centro do plano) |
|---|---|---|---|---|---|
| 0 | você, embaixo | barra própria em (720, 763), 240×74 | (720, 637) | (866, 585) | (−150, 235) |
| 1 | esquerda, embaixo | (122, 470, 1) | (290, 500) | (384, 562) | (−440, 20) |
| 2 | esquerda, em cima | (318, 230, .92) | (384, 294) | (470, 330) | (−440, −95) |
| 3 | em cima, no centro | (720, 194, .9) | (720, 254) | (806, 284) | (130, −262) |
| 4 | direita, em cima | (1122, 230, .92) | (1056, 294) | (890, 330) | (440, −95) |
| 5 | direita, embaixo | (1318, 470, 1) | (1150, 500) | (988, 562) | (440, 20) |

Pote em (720, 346); aviso central em (720, 494), 620px de largura.

**Celular**

| Lugar | Posição | Placa (x, y) | Cartas (x, y) | Aposta (x, y) | Dealer (do centro do plano) |
|---|---|---|---|---|---|
| 0 | você, embaixo | barra própria no rodapé, largura toda | (195, 547) | (176, 474) | (−62, 158) |
| 1 | esquerda, embaixo | (56, 416) | (56, 382) | (10, 476) | (−92, 62) |
| 2 | esquerda, em cima | (56, 224) | (56, 190) | (10, 288) | (−92, −100) |
| 3 | em cima, no centro | (195, 146) | (195, 112) | (204, 206) | (−95, −215) |
| 4 | direita, em cima | (334, 224) | (334, 190) | (306, 288) | (60, −118) |
| 5 | direita, embaixo | (334, 416) | (334, 382) | (306, 476) | (92, 62) |

No celular todas as placas têm escala 1. Pote em (190, 272); aviso em (195, 366), 210px de largura.

Os artboards mostram 5 jogadores e 1 lugar vazio (o 5). As coordenadas de todos os 6 vêm do protótipo e batem com os artboards nos lugares que eles mostram.

## Computador

Mesa deitada, 1440×900.

1. **Topo** (64px): [Brand](../components.md#brand) de 40px, nome da mesa (h1, 600 16px), "Blinds 25/50" em `#AEB8C4`; à direita "Copiar convite" (vira "Link copiado") e "Sair da mesa" (botão transparente).
2. **Cadeiras** atrás da mesa e a **mesa** em perspectiva (ver [Perspectiva](#perspectiva)): rail vinho, feltro verde com linha interna, cinco lugares de carta comunitária marcados no feltro, botão do dealer.
3. **Jogadores** nos lugares 1 a 5 ([PlayerSeat](../components.md#playerseat) `desktop`, pílula 196×68 com avatar de 52px), com as duas cartas viradas perto de cada um, achatadas (`scaleY(.64)`).
4. **Pote** no centro, acima das cartas comunitárias ([PotDisplay](../components.md#potdisplay) `desktop`).
5. **Apostas da rodada** na frente de cada jogador ([ChipStack](../components.md#chipstack) de 54px + valor em 26px).
6. **Aviso** central (`aria-live="polite"`, 700 21px, `#FFE0A3`).
7. **Embaixo, centro**: as duas cartas do jogador (106px, inclinadas ±5°, 104px entre elas), a barra do jogador ("Sua vez"/"Você", pilha em 30px, anel, relógio) e, abaixo, o nome da mão atual.
8. **Embaixo, esquerda**: últimas ações da mão em `#B9C2CE` e botão "Últimas mãos".
9. **Embaixo, direita**: [ActionBar](../components.md#actionbar) `desktop` (480px, botões de 72px).

## Celular

Mesa em pé, 390×844. Não é a versão do computador encolhida: as posições são outras (ver [Lugares](#lugares)).

1. **Topo** (60px): nome da mesa (700 16px) e blinds (14px) empilhados; botão "Convidar" (no lugar de "Copiar convite"). Sem marca nem "Sair da mesa" no artboard; o protótipo põe "Mãos", "Som" e "Sair" no topo.
2. **Mesa** em perspectiva menor, sem linha interna, cartas comunitárias de 56px.
3. **Jogadores** em placas compactas de 96×48, raio 14, sem avatar ([PlayerSeat](../components.md#playerseat) `mobile`). As cartas viradas (35px, sem achatar) ficam acima da placa de quem está na mão.
4. **Pote** (pilha de 44px, total em 34px) no centro e aposta ao lado do jogador (pilha de 36px, valor em 22px).
5. **Cartas do jogador** (94px, inclinadas ±5°, 95px entre elas) abaixo da mesa.
6. **Rodapé fixo** (16px de margem): barra "Sua vez" de 56px com o nome da mão embaixo e a pilha à direita, relógio de 3px; atalhos "Meio pote" e "Pote" + slider (sem "All-in"); os três botões de 60px.
7. Sem log de ações nem "Últimas mãos" à vista.

O protótipo troca de composição quando a largura é menor que 860px e a altura maior que 80% da largura. Abaixo de 520px de altura no computador ele usa uma variante "baixa", com a ActionBar estreita (184px) e botões empilhados; essa variante não está nos artboards.

## Estados

### Vez do jogador

- **Própria vez**: anel âmbar de 2.5px (`--ring-turn`) na barra do jogador, texto "Sua vez" (no celular, "Sua vez: <nome da mão>"), relógio âmbar de 4px (3px no celular) que esvazia em 20s, ActionBar visível, som "turn".
- **Reserva**: passados os 20s, o relógio fica `#FF7A5C` e consome a reserva de 30s. Ver [Movimento](../design-system.md#movimento).
- **Vez de outro jogador** (só no protótipo): a placa dele ganha o mesmo anel âmbar. O artboard só mostra o anel na barra do próprio jogador.
- **Fora da vez**: anel `#3A4352`, texto "Você" (ou a última ação), sem relógio, ActionBar escondida.
- **Rótulo da última ação** (só no protótipo): etiqueta acima da placa, pílula `#EEF1F4`/`#14171E` 700 14px: "Pagou 200", "Passou", "Desistiu". Em âmbar (`.tag.hot`) quando é "Apostou", "Aumentou" ou "All-in". Some quando a rodada termina, exceto "Desistiu" e "All-in", que ficam até o fim da mão.

### Desistiu

- Pilha em `#AEB8C4` no lugar do branco; no protótipo o avatar fica com opacidade .45.
- As cartas vão em direção ao centro e somem (300ms, `ease-in`). As próprias cartas sobem e somem.
- Etiqueta "Desistiu" até o fim da mão.
- Quando o próprio jogador desiste, o resto da mão anda a meia velocidade e aparece "Pular".

### All-in

- A pilha na placa é trocada pelo texto "All-in" enquanto o jogador está na mão. Etiqueta "All-in" em âmbar.
- Na ActionBar, "Pagar" vira "All-in <valor>" quando pagar leva tudo, e "Aumentar para" vira "All-in <valor>" quando o slider chega ao máximo.
- Se só sobra um jogador que pode apostar, as cartas de todos abrem antes das cartas da mesa que faltam (pausa de 1100ms entre ruas).
- Aposta que ninguém pode cobrir volta para o jogador antes do acerto.
- **Não está nos artboards**: nenhum deles mostra um jogador em all-in.

### Bot

- Selo "bot" ao lado do nome (`#3A4352`, `#E3E8EE`, 700 13px no computador; 12px no celular). No protótipo o selo some no celular se o nome tiver 8 letras ou mais.
- Avatar com a cor da lista de avatares, como qualquer jogador.
- No protótipo a placa do bot é um botão que abre um diálogo: mudar o nível (Fácil, Médio, Difícil) ou "Remover da mesa" ("Manter na mesa" para desfazer). Rótulo acessível: "<nome>, bot nível <nível>, <pilha> fichas. Mudar ou remover".
- Etiquetas "Entra na próxima" (bot recém-adicionado) e "Sai após a mão" (removido no meio da mão).

### Lugar vazio

- Botão "Adicionar bot" (computador, pílula 196×68) ou "Pôr bot" (celular, 96×48), fundo `rgba(27,32,43,.88)` e anel `#5B6678` (`--ring-ghost`).
- Abre o diálogo "Adicionar bot": escolher o nível; "Ele entra na próxima mão, com 5.000 fichas."
- Sem a cadeira deixar de aparecer: as 5 cadeiras são decorativas e não seguem os lugares.
- Com menos de 2 jogadores com fichas, o aviso central mostra "Adicione um bot para jogar" e a mão não começa.

### Showdown

- As cartas de cada adversário ainda na mão abrem, uma pessoa por vez (260ms entre elas), e crescem para `scale(1.25)` (no computador descem 18px nos lugares 2, 3 e 4; no celular sobem 6px).
- As cinco cartas da mão vencedora ganham anel âmbar (`--shadow-card-glow`); no protótipo as outras cartas abertas escurecem (`brightness(.62)`). No artboard as cartas da mesa que formam a mão sobem 14px.
- Aviso central com quem levou e com qual mão: "Duda leva 3.375 com um par de reis", "Você venceu 3.375 com dois pares, reis e setes". Com mais de um pote ou empate, as frases se juntam com ". ".
- Depois de 1300ms o pote vai para cada vencedor (800ms).
- A ActionBar vira um botão "Próxima mão" de largura total no artboard. O protótipo começa a próxima mão sozinho depois de 2300ms.

### Outros estados no artboard

- **Antes do flop**: blinds na frente dos lugares 1 e 2 (25 e 50), log "Pintado desistiu / Duda aumentou para 150", sua vez com relógio.
- **Flop, turn, river**: cartas comunitárias chegam viradas e giram uma a uma.
- **Todos desistiram**: aviso "Duda desistiu. O pote é seu" ou "Duda leva o pote"; pote vai ao vencedor sem abrir cartas.
- **Sem fichas** (só no protótipo): painel de recompra com mais 5.000 fichas.
- **Vazio / carregando / erro / desconectado**: não estão no design.

## Componentes usados

- [PlayerSeat](../components.md#playerseat): variantes `desktop`, `mobile` e a barra do próprio jogador
- [PlayingCard](../components.md#playingcard): comunitárias (112px / 56px), do jogador (106px / 94px), dos outros (50px / 35px)
- [ChipStack](../components.md#chipstack): pote e apostas
- [PotDisplay](../components.md#potdisplay)
- [ActionBar](../components.md#actionbar)

## Dados exibidos

Nome da mesa, blinds, link de convite, cada jogador (apelido, pilha, se é bot, se está na mão, se está em all-in, última ação), posição do dealer, cartas comunitárias, pote, apostas da rodada, as duas cartas do próprio jogador e o nome da sua melhor mão, as cartas dos outros só no showdown, quem venceu, quanto e com qual mão, as últimas ações e o tempo da vez.

## Ações do usuário

Desistir, passar, pagar, aumentar (com slider e atalhos de meio pote, pote e all-in), ir para a próxima mão, copiar o convite, adicionar, mudar ou remover um bot, ver as últimas mãos e sair da mesa.

## Referência visual

`../assets/Main.dc.html`, `../assets/TableMobile.dc.html` e `docs/brief/reference/prototype.html`.

## Divergências e lacunas do design

- O botão **Passar** (check) não aparece nos artboards, só no protótipo. Os rótulos dos botões devem vir das ações válidas enviadas pelo servidor.
- Os artboards não mostram **potes paralelos** (side pots), all-in nem empate. O protótipo trata os três.
- O protótipo calcula aumento mínimo, pote e vencedor no navegador. Na implementação isso é do servidor; o front só mostra.
- O relógio da vez dura 20s com 30s de reserva no protótipo; o valor real vem da spec.
- Adicionar, mudar e remover bots é de `feat/table-bots`. Na mesa privada sem bots, o que o lugar vazio mostra ainda não está decidido.

## Feature relacionada

specs/002-private-table: sem os estados de bot. O lugar vago mostra "Lugar vago" e copia o convite; o topo ganha o botão "Placar".

specs/003-table-bots: estado "Bot" com selo e etiquetas "Entra na próxima"/"Sai após a mão", diálogos de adicionar, mudar o nível e remover (só para a criadora), "Adicionar bot"/"Pôr bot" no lugar vago só para a criadora (os outros continuam vendo "Lugar vago") e o aviso "Adicione um bot para jogar". Diverge do protótipo: a troca de nível vale na próxima mão, não na hora, e o bot entra com 100 big blinds (os 5.000 do design valem só nos blinds 25/50).

specs/004-table-experience: animações, sons, reações, "Últimas mãos" e relógio animado. Diverge do design: sem "Pular", meia velocidade nem botão "Próxima mão"; a pausa entre mãos depende do final, e o relógio só começa depois de uma folga quando há cartas novas. As reações, o seletor delas e "Silenciar reações" não estão no design. No celular o aviso tem 184px, para não encostar nas cartas abertas dos lados, e no computador o pote ganha um fundo quando as cartas abertas do lugar do topo chegam até ele.

specs/005-public-tables: em mesa pública, sem "Remover" pessoa e sem "Fechar mesa"; avisos de quem passou a cuidar dos bots e de lugar perdido por ausência.

specs/006-accounts-wallet: na mesa "Só contas", novo stack pago pela carteira, sem bots, e fechar ou remover só ao fim da mão.

specs/008-sit-and-go: mesa do torneio, com blinds atuais e próximos, tempo até o próximo nível, jogadores restantes, prêmios, contagem de início, ausente, partida pausada e quem assiste. Sem convite, bots, novo stack, remover ou fechar. Não há design para esses estados.

specs/009-leagues: a mesma mesa do torneio, com "Vale pontos na liga" no lugar dos prêmios, sem a coluna de prêmio na classificação e sem partida pausada.
specs/011-reveal-hands: com a opção ligada, lembrete na mesa e, no fim da mão, as cartas de todos abertas com o nome da mão, também em "Últimas mãos". Diverge do design: quando todos desistem, as cartas abrem. Não há design para esses estados.

specs/012-table-themes: cenário, mesa e verso escolhidos por cada pessoa, e o botão "Personalizar" (no "Menu" no celular). O padrão fica como hoje. Textos sobre os temas novos ganham reforço de fundo onde o contraste não chega a 4,5:1.

specs/013-typed-bet-amount: campo para digitar o valor junto do controle de arrastar, com aviso da faixa permitida quando o valor não vale. Diverge do design, que só tem o controle e os atalhos.

specs/016-pot-identity: as fichas do centro ficam dentro de um pote desenhado, com a pintura da mesa em uso, e a aposta do lugar de cima se afasta dele. Diverge do design, que mostra só a pilha de fichas e o total, e dá outra posição a essa aposta.

specs/017-no-rebuy-tables: antes do início, "Começar" para quem controla a mesa; durante a partida, blinds atuais e próximos, jogadores restantes, posição do eliminado e "Assistir"; no fim, o campeão e a classificação. Nada disso está no design da mesa comum.

specs/019-table-comforts: volume com slider no lugar do botão de ligar e desligar, relógio digital do tempo de jogo na parede e "Mãos ganhas" no Placar e na Classificação. O relógio, o painel de volume e a coluna não estão no design.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->

specs/015-night-recap: ao fechar uma mesa privada com o mínimo de mãos, a resenha da noite acompanha o placar final. Nem a resenha nem a imagem compartilhada estão no design.

specs/018-recap-3d-animations: antes da página da resenha, um show 3D em tela cheia passa os prêmios um por vez. O show não está no design.
