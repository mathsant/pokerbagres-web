# Tela: Personalizar mesa

**Slug**: `customize-table`
**Arquivo de origem**: `assets/Customize.dc.html` (computador, 1440×900, interativo), `assets/CustomizeMobile.dc.html` (celular, 390×844, interativo)
**Última atualização**: 2026-12-24

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> A combinação selecionada nos artboards (Boteco, mesa de lata, verso azulejo) é um exemplo. O padrão do produto é o do botão "Voltar ao padrão": Noite de torneio, Clássica e Bagre.

## Propósito

O jogador escolhe a aparência da mesa em três partes independentes: **cenário** (o ambiente em volta), **mesa** (feltro e borda) e **verso** das cartas. Pode partir de uma combinação pronta. A escolha é individual: "Só você vê. Cada um na mesa escolhe a sua."

## Quando aparece no fluxo

"Fechar" leva à [Mesa](table.md), no computador e no celular. O design não mostra por onde se entra (ver [Lacunas](#divergências-e-lacunas-do-design)).

## Computador

Duas colunas: conteúdo fluido (padding 28×36px) e painel lateral de 420px em `#1B202B` (padding 28×24px).

1. **Cabeçalho**: h1 "Personalizar mesa" (display 800 44px), a frase "Só você vê…" em `#C6CED8` e "Fechar" (`#2C3341`, 44px) à direita.
2. **Prévia**: [ThemePreview](../components.md#themepreview) deitada, proporção 8/5, raio 20.
3. **Combinações prontas**: sete [ThemeOption](../components.md#themeoption) numa linha (miniatura de 76px com cenário e mesa, nome de 15px).
4. **Painel lateral**:
   - três abas de largura igual: "Cenário", "Mesa", "Verso" (44px, raio 10; ativa `#EEF1F4`/`#14171E`);
   - grade de 2 colunas, gap 16px, com rolagem própria. Miniaturas de 110px (cenário), 120px (mesa) e 156px (verso, carta de 100px);
   - rodapé: "Usar na mesa" (âmbar, 56px) e, embaixo, "Sortear" e "Voltar ao padrão" lado a lado (48px).

## Celular

Uma coluna, padding 14×18px, gap 14px.

1. **Cabeçalho**: h1 de 34px e "Fechar".
2. **Prévia e resumo** lado a lado: prévia em pé de 206px, cortada em 334px de altura, raio 18; ao lado, os nomes escolhidos ("Cenário", "Mesa", "Verso"), "Sortear" e "Padrão" (44px).
3. **Quatro abas**: "Prontas" (inicial), "Cenário", "Mesa", "Verso". As combinações prontas ficam na aba, e não numa linha separada.
4. **Grade** de 3 colunas, gap 12px, com rolagem própria. Miniaturas de 74px (prontas e cenário), 76px (mesa) e 112px (verso, carta de 70px).
5. **"Usar na mesa"** (âmbar, 56px, largura toda) e a frase "Só você vê…" embaixo, em 14px.

## Componentes usados

- [ThemePreview](../components.md#themepreview): deitada e em pé
- [ThemeOption](../components.md#themeoption): combinação, cenário, mesa e verso
- [Scene](../components.md#scene), [TableSurface](../components.md#tablesurface), [CardBack](../components.md#cardback): nas miniaturas
- [Button](../components.md#button): `primary` e `secondary`

## Estados da tela

- **Escolhendo**: tocar numa opção muda a prévia na hora, sem mudar a mesa de verdade.
- **Aplicado**: "Usar na mesa" passa a dizer "Pronto, já está na mesa" (`role="status"`) e a tela continua aberta. Qualquer nova escolha, sorteio ou volta ao padrão devolve o texto original.
- **Combinação pronta ativa**: marcada só quando as três partes batem com ela.
- **Sortear**: troca as três partes por outras, sempre diferentes das atuais.
- **Vazio / carregando / erro**: não estão no design.

## Dados exibidos

O catálogo de temas (8 cenários, 8 mesas, 6 versos e 7 combinações, em [Temas da mesa](../design-system.md#temas-da-mesa)) e a escolha atual.

## Ações do usuário

Trocar de aba, escolher combinação, cenário, mesa ou verso, sortear, voltar ao padrão, usar na mesa e fechar.

## Responsividade

Duas composições, como na [Mesa](table.md). O design não diz o que acontece entre 390 e 1440px.

## Referência visual

`../assets/Customize.dc.html` e `../assets/CustomizeMobile.dc.html`. As sete combinações montadas estão em `../assets/previews/K1..K7-desktop.webp` e `-mobile.webp`.

## Divergências e lacunas do design

- **Entrada**: nem esta tela nem os artboards da mesa mostram o botão que a abre.
- **Vez do jogador**: não mostra o que acontece se a vez chega com a tela aberta.
- **Escolha não aplicada**: "Fechar" sem "Usar na mesa" não tem aviso.
- **Onde a escolha fica guardada**: não está no design.

## Feature relacionada

specs/012-table-themes: a tela inteira. Acrescenta ao design a entrada pela mesa ("Personalizar" no topo ou no "Menu"), o aviso "Sua vez" com "Voltar à mesa" e o reforço de contraste. Abre com o tema em uso, guardado no aparelho.

specs/016-pot-identity: a prévia mostra o pote da mesa selecionada. O pote não está no design e não tem opção própria.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
