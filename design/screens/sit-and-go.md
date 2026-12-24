# Tela: Sit & Go

**Slug**: `sit-and-go`
**Arquivo de origem**: `assets/SitAndGo.dc.html` (1280×880), `assets/SitAndGoMobile.dc.html` (390×1830, mesma tela com `m=true`)
**Última atualização**: 2026-12-22

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> Entradas, prêmios, jogadores na fila, fichas iniciais do torneio (1.500), intervalo dos blinds (5 minutos) e a tabela de níveis são exemplos do design, não requisitos: a spec de `feat/sit-and-go` decide.

## Propósito

Escolher um Sit & Go de uma mesa, pagar a entrada com fichas da carteira e esperar a mesa encher.

## Quando aparece no fluxo

Aba "Sit & Go" da [TopBar](../components.md#topbar). Só para quem tem conta.

## Computador

1. [TopBar](../components.md#topbar) com "Sit & Go" ativa.
2. h1 "Sit & Go" e "Uma mesa, um campeão. Começa sozinho quando enche."
3. Duas colunas:
   - **Partidas** ([Panel](../components.md#panel)): uma linha por partida, com [Chip](../components.md#chip) de 72px do valor da entrada, "Entrada 1.000", "1º lugar leva 3.000", [SeatDots](../components.md#seatdots) de 13px com "5 de 6 jogadores", e botão "Entrar" (primário) à direita.
   - **Como os blinds sobem** (aside): h2, "Todos começam com 1.500 fichas de torneio. Os blinds sobem a cada 5 minutos." e uma [DataTable](../components.md#datatable) de níveis: 10/20 (0 min), 15/30 (5), 25/50 (10), 50/100 (15), 75/150 (20), 100/200 (25), 150/300 (30), 200/400 (35).

## Celular

Artboard `SitAndGoMobile.dc.html`, 390×1830: a mesma tela com `m=true`, sem layout próprio.

- [TopBar](../components.md#topbar) com a navegação numa segunda linha.
- As colunas se empilham: partidas em cima, tabela de blinds embaixo.
- O botão de cada partida ocupa a largura toda (`flex: 1 1 100%`, contra `0 1 150px` no computador).

## Componentes usados

- [TopBar](../components.md#topbar): `active=sitAndGo`; o saldo cai quando o jogador entra na fila
- [Panel](../components.md#panel)
- [Chip](../components.md#chip)
- [SeatDots](../components.md#seatdots): com o lugar do jogador em branco
- [Button](../components.md#button)
- [DataTable](../components.md#datatable)

## Estados da tela

- **Fora da fila**: botão "Entrar" âmbar.
- **Na fila**: botão "Sair da fila" (`#3A4352`, texto branco), uma bolinha branca a mais, saldo da carteira já sem a entrada.
- **Mesa cheia**: texto "Cheio, começando" e botão "Sentando…".
- **Saldo insuficiente, carregando, erro**: não estão no design.

## Dados exibidos

Partidas disponíveis (entrada, prêmio do 1º lugar, jogadores na fila e total), fichas iniciais do torneio e a tabela de blinds.

## Ações do usuário

Entrar na fila de uma partida, sair da fila.

## Referência visual

`../assets/SitAndGo.dc.html`, `../assets/SitAndGoMobile.dc.html`

## Observação de escopo

Entrega `feat/sit-and-go` (item 7 do roadmap). O prêmio do 1º lugar no design é 50% da soma das entradas (o heads-up dá 100%), e o resultado mostra 3 lugares premiados; a divisão real fica para a spec.

## Feature relacionada

specs/008-sit-and-go

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
