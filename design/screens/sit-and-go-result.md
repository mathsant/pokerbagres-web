# Tela: Resultado do Sit & Go

**Slug**: `sit-and-go-result`
**Arquivo de origem**: `assets/SitAndGoResult.dc.html` (1280×720), `assets/SitAndGoResultMobile.dc.html` (390×1170, mesma tela com `m=true`)
**Última atualização**: 2026-12-22

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> Posição, nomes, prêmios e a mão vencedora ("sequência até o rei") são exemplos do design, não requisitos.

## Propósito

Mostrar ao jogador como terminou o Sit & Go: sua posição, o prêmio em fichas e a classificação.

## Quando aparece no fluxo

Quando o jogador sai do torneio (eliminado ou campeão), vindo da [Mesa](table.md) de um Sit & Go.

## Computador

1. [TopBar](../components.md#topbar) com "Sit & Go" ativa.
2. Duas colunas:
   - **Esquerda**:
     - h1 "Você ficou em 2º" e "Prêmio de **1.800 fichas**, já na carteira. Duda venceu a final com sequência até o rei."
     - **Pódio**: três degraus lado a lado (2º, 1º, 3º), cada um com um [ChipStack](../components.md#chipstack) do prêmio em cima. Alturas 150 / 210 / 118px, raio 16 só em cima, base com borda de 6px `#4A2529`. O degrau do jogador é âmbar, os outros `#2C3341`. Em cada um: posição (display 46px), nome e prêmio.
     - Botões "Jogar outro" (primário) e "Voltar às mesas" (secundário), lado a lado.
   - **Direita**: [Panel](../components.md#panel) "Classificação" com [DataTable](../components.md#datatable) Lugar / Jogador / Prêmio; a linha "Você" destacada; sem prêmio aparece "–".

## Celular

Artboard `SitAndGoResultMobile.dc.html`, 390×1170: a mesma tela com `m=true`, sem layout próprio.

- [TopBar](../components.md#topbar) com a navegação numa segunda linha.
- As colunas se empilham: pódio e botões em cima, classificação embaixo.
- As pilhas do pódio diminuem de 104 para 78px.

## Componentes usados

- [TopBar](../components.md#topbar)
- [ChipStack](../components.md#chipstack): 104px no computador, 78px no celular
- [Button](../components.md#button): `primary`, `secondary`
- [Panel](../components.md#panel)
- [DataTable](../components.md#datatable): com linha destacada

## Estados da tela

- **Premiado** (o que está no design).
- **Campeão, eliminado sem prêmio**: não estão no design; o texto e a cor do pódio precisam se adaptar.

## Dados exibidos

Posição final do jogador, prêmio, quem venceu e com que mão, os três premiados e a classificação completa.

## Ações do usuário

Jogar outro Sit & Go ou voltar às mesas.

## Referência visual

`../assets/SitAndGoResult.dc.html`, `../assets/SitAndGoResultMobile.dc.html`

## Observação de escopo

Entrega `feat/sit-and-go`. "Prêmio" aqui é em fichas da carteira, sem valor real, coerente com a regra de produto.

## Feature relacionada

specs/008-sit-and-go

specs/019-table-comforts: a tabela do resultado ganha "Mãos ganhas", que não está no design.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
