# Tela: Liga

**Slug**: `league`
**Arquivo de origem**: `assets/League.dc.html` (1280×740), `assets/LeagueMobile.dc.html` (390×1440, mesma tela com `m=true`)
**Última atualização**: 2026-12-22

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> O nome da liga ("Liga dos Bagres"), a temporada, a data da próxima partida ("Terça, 29 de dezembro, às 21h"), confirmados, ranking e vencedores são exemplos do design, não requisitos.

## Propósito

Acompanhar o ranking da temporada de uma liga entre amigos e confirmar presença na próxima partida.

## Quando aparece no fluxo

Aba "Liga" da [TopBar](../components.md#topbar). Só para quem tem conta.

## Computador

1. [TopBar](../components.md#topbar) com "Liga" ativa.
2. Cabeçalho: h1 "Liga dos Bagres" e "Temporada 1, com 5 de 8 partidas jogadas."; à direita, botão secundário "Convidar para a liga".
3. Duas colunas:
   - **Ranking** ([Panel](../components.md#panel)): [DataTable](../components.md#datatable) com posição, Jogador, Vitórias, Últimas ("4º 1º 2º"), Pontos; linha "Você" destacada. Embaixo: "Cada adversário que termina atrás de você vale 1 ponto. Vencer vale 3 a mais."
   - **Aside**:
     - **Próxima partida** ([Panel](../components.md#panel) `felt`): h2, data "Terça, 29 de dezembro, às 21h" (700 20px), "4 de 6 confirmados. Não gasta fichas da carteira." e botão "Vou jogar".
     - **Vencedores**: h2 e lista de data (muted) + nome (700), separadas por fio.

## Celular

Artboard `LeagueMobile.dc.html`, 390×1440: a mesma tela com `m=true`, sem layout próprio.

- [TopBar](../components.md#topbar) com a navegação numa segunda linha.
- O botão "Convidar para a liga" desce para baixo do título.
- As colunas se empilham: ranking em cima, próxima partida e vencedores embaixo.

## Componentes usados

- [TopBar](../components.md#topbar): `active=league`
- [Button](../components.md#button): `secondary`
- [Panel](../components.md#panel): `surface` e `felt`
- [DataTable](../components.md#datatable): com linha destacada

## Estados da tela

- **Presença não confirmada**: "Vou jogar", âmbar.
- **Presença confirmada**: "Presença confirmada", fundo `#0A3B41` e texto branco, contador sobe para 5 (`aria-pressed`, `aria-live`).
- **Sem liga, temporada encerrada, vazio**: não estão no design.

## Dados exibidos

Nome da liga, temporada, partidas jogadas e total, ranking (vitórias, últimas posições, pontos), próxima partida (data, confirmados, lugares) e vencedores anteriores.

## Ações do usuário

Convidar para a liga, confirmar ou desfazer presença na próxima partida.

## Referência visual

`../assets/League.dc.html`, `../assets/LeagueMobile.dc.html`

## Observação de escopo

Entrega `feat/leagues` (item 8 do roadmap).

## Feature relacionada

specs/009-leagues

specs/019-table-comforts: o resultado de cada partida ganha "Mãos ganhas", que não está no design. O ranking da liga não muda.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
