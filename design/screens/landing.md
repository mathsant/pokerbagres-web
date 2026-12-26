# Tela: Landing

**Slug**: `landing`
**Arquivo de origem**: `assets/Landing.dc.html` (1280×4815), `assets/LandingMobile.dc.html` (390×5430, mesma tela com `m=true`)
**Última atualização**: 2026-12-24

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> Nomes, pilhas, cartas, "Tubarão", "Mesa de terça" e o código `7K2Q` são exemplos do design, não requisitos. `[SEU DOMÍNIO]` é um espaço a preencher.

## Propósito

Explicar o que é o PokerBagres a quem chega pela primeira vez e levar a "Criar mesa" ou à mesa do convite.

## Quando aparece no fluxo

Em "/", no lugar da abertura do [Início](home.md). "Criar mesa" leva a `/new`, e "Privacidade", a `/privacy`.

## Computador

Todas as seções usam contêiner de 1240px com padding horizontal `clamp(18px, 4cqw, 48px)`.

1. **Topo**: [Brand](../components.md#brand) de 48px à esquerda; à direita, "Criar mesa" secundário (`#2C3341`, 44px).
2. **Abertura**, sobre `--bg-landing`:
   - Esquerda (até 480px): h1 "Poker com os amigos, sem valer dinheiro" (`--display-landing-h1`); parágrafo "Crie a mesa, mande o link no grupo e cada um entra só com um apelido."; "Criar mesa" primário de 60px e largura total; "Recebeu um convite?" com o campo "Cole o link ou o código" e "Entrar", ambos de 52px.
   - Direita: [HeroTable](../components.md#herotable), que sangra 190px para fora do contêiner e é cortada pela borda da página.
3. **"Do link à mesa em três passos"**: h2 à esquerda (até 9ch) e lista ordenada à direita. Cada passo tem o número em display 64px `#E98C7B`, h3, texto e uma peça de exemplo, com fio `#2F3745` entre eles.
   - "Crie a mesa": "Escolha os blinds e quantos lugares ela tem." Peça: as quatro opções de blinds, com 25/50 marcada.
   - "Mande o link no grupo": "Quem recebe só precisa tocar nele." Peça: balão `#146269` com "Bora? Mesa de terça, blinds 25/50" e o link.
   - "Entre com um apelido": "Cada um escolhe o seu, senta e joga." Peça: campo com "Tubarão" e botão "Sentar".
4. **"O que tem na mesa"**, sobre `#1B202B`, em quatro blocos:
   - "De 2 a 6 lugares": "Dá para jogar mano a mano ou encher a mesa." Peça: [MiniTable](../components.md#minitable) com legendas (você, Rafa, Bia, bot, Duda) e um lugar vago.
   - "Bots para completar": "Faltou gente? Coloque bots em três níveis: Fácil, Médio e Difícil." Peça: três placas em escada (0, 90 e 180px): Piaba, Traíra e Dourado, com o selo "bot" e o nível em `#F3D9C9`.
   - "Fichas, cartas, sons e reações": faixa de feltro (`--bg-felt-band`) de ponta a ponta, com bordas de 14px `#4A2529` e `#371A1E`. "As cartas voam do dealer e viram na sua frente. As fichas estalam no feltro. E dá para reagir na hora." Peças: leque de quatro cartas de 104px (a última de costas), quatro fichas de 74px e duas reações (Bia 👏, Rafa 😱).
   - "Celular e computador": "Em pé no celular, deitada no computador. É a mesma mesa: cada um joga de onde estiver." Peças: moldura de tela com a HeroTable e moldura de celular com a mesa em pé, reduzida e marcada como `inert`.
5. **"Aqui a ficha é de mentira"**, sobre `#4A2529`: "Ela não tem valor real. Não há compra, venda, saque nem prêmio." e "Quando a mesa fecha, as fichas dela somem." Peça: cinco fichas de 136px (500, 100, 25, 5, 1) que vão sumindo (opacidade 1, .62, .34, .16, .06).
6. **"Perguntas curtas"**: lista de pergunta (600 21px) e resposta (display 38px + texto).
   - "Preciso criar conta?" → "Não." "Só um apelido."
   - "Preciso instalar algo?" → "Não." "Abre no navegador do celular ou do computador."
   - "Vale dinheiro?" → "Não." "As fichas são de mentira."
   - "Falta gente, e agora?" → "Complete com bots." "Eles cedem o lugar quando alguém chega."
7. **Fechamento**, sobre `#7E1A2B`: o bagre de espadas com 330px, h2 "Todo grupo tem um bagre. Chame o seu" e "Criar mesa" (até 320px de largura).
8. **Rodapé**: Brand de 34px, "Para maiores de 18 anos" e "Privacidade".

## Celular

Artboard `LandingMobile.dc.html`, 390px: a mesma tela com `m=true`. As colunas se empilham. A peça vem depois do texto nos três passos, em "Celular e computador" e em "Aqui a ficha é de mentira"; vem antes em "De 2 a 6 lugares", "Bots para completar" (por `wrap-reverse`) e no fechamento. Na faixa de feltro, a ordem é cartas, texto, fichas e reações. Muda ainda:

- Brand do topo com 38px.
- HeroTable sem os jogadores (`people=false`), sangrando 58px de cada lado.
- Escada dos bots com 24 e 48px. Cartas de 88px, fichas de 70px, fichas que somem de 92px, bagre do fechamento de 210px.

## Medidas conferidas no artboard

Renderizado em 2026-12-24, sem rolar: em 1280×720, "Criar mesa" termina em 531px e o campo do convite em 636px; em 390×844, em 308px e 405px. Sem rolagem lateral nas duas larguras.

## Componentes usados

- [Brand](../components.md#brand): topo e rodapé
- [HeroTable](../components.md#herotable): abertura e moldura de tela
- [Button](../components.md#button): `primary` (abertura e fechamento), `secondary` (topo), `light` (Entrar)
- [TextInput](../components.md#textinput): convite
- [MiniTable](../components.md#minitable), [PlayingCard](../components.md#playingcard), [Chip](../components.md#chip), [ChipStack](../components.md#chipstack) (dentro da HeroTable)

## Estados da tela

- **Normal**: a única do design.
- **Convite inválido, topo com abas, "Mesas abertas" e aviso de entrada**: não estão no design; vêm da spec.
- **Movimento**: as cartas da HeroTable entram uma a uma (`pbDeal`, .5s). Com movimento reduzido, já aparecem no lugar.

## Dados exibidos

Nenhum dado do servidor. Tudo é texto fixo ou exemplo.

## Ações do usuário

Criar mesa (topo, abertura e fechamento), entrar com um convite e abrir a página de privacidade.

## Referência visual

`../assets/Landing.dc.html`, `../assets/LandingMobile.dc.html`

## Feature relacionada

specs/010-landing-page: a tela inteira. Diverge do design: o link de exemplo usa o endereço atual e um código de 8 caracteres; com contas, Sit & Go ou ligas ligados, o topo é a [TopBar](../components.md#topbar); "Mesas abertas" e o aviso de entrada com o Google continuam na página; entre "O que tem na mesa" e "Aqui a ficha é de mentira" há "A noite acaba em resenha", com as cenas do show, "Ver o show" e um placar de exemplo.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
