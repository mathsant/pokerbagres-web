# Tela: Carteira

**Slug**: `wallet`
**Arquivo de origem**: `assets/Wallet.dc.html` (1280×680), `assets/WalletMobile.dc.html` (390×1480, mesma tela com `m=true`)
**Última atualização**: 2026-12-22

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> Saldo, movimentos, dias, o tempo restante ("3h 59min") e o horário ("17h30") são exemplos do design, não requisitos. Já a recarga de 15.000 fichas a cada 4 horas, sem acumular, é regra de produto.

## Propósito

Ver o saldo de fichas da conta, coletar a recarga e conferir os movimentos.

## Quando aparece no fluxo

Pelo saldo na [TopBar](../components.md#topbar). Só para quem tem conta.

## Computador

1. [TopBar](../components.md#topbar) sem aba ativa.
2. Duas colunas:
   - **Esquerda**:
     - [ChipStack](../components.md#chipstack) de 104px ao lado de h1 "Suas fichas" (600 19px, muted) e o saldo em display `clamp(60px, 7cqw, 92px)`.
     - [Panel](../components.md#panel) `felt` de recarga (ver estados).
     - "Fichas são fictícias. Não podem ser compradas, vendidas, transferidas nem trocadas por prêmio."
     - Botão secundário "Sair da conta".
   - **Direita**: [Panel](../components.md#panel) "Movimentos" com [DataTable](../components.md#datatable) O quê / Dia / Fichas / Saldo (ex.: "Entrada no Sit & Go", "−1.000"; "Recarga", "+15.000"; "Boas-vindas").

## Celular

Artboard `WalletMobile.dc.html`, 390×1480: a mesma tela com `m=true`, sem layout próprio.

- [TopBar](../components.md#topbar) com a navegação numa segunda linha.
- As colunas se empilham: saldo e recarga em cima, movimentos embaixo.

## Componentes usados

- [TopBar](../components.md#topbar)
- [ChipStack](../components.md#chipstack)
- [Panel](../components.md#panel): `felt` e `surface`
- [Button](../components.md#button): `primary` (Coletar), `secondary` (Sair da conta)
- [DataTable](../components.md#datatable)

## Estados da tela

- **Recarga disponível**: h2 "Sua recarga chegou", "São 15.000 fichas a cada 4 horas. Elas não acumulam." e botão "Coletar 15.000" (58px, largura total).
- **Esperando recarga**: h2 "Próxima recarga em 3h 59min", barra de progresso (10px, fundo `#0A3B41`, preenchimento âmbar) e "Mais 15.000 fichas às 17h30."
- Depois de coletar, o saldo (`aria-live`) e o da TopBar sobem juntos.
- **Sem movimentos, erro**: não estão no design.

## Dados exibidos

Saldo, situação da recarga (disponível ou tempo restante e horário), histórico de movimentos com valor e saldo depois de cada um.

## Ações do usuário

Coletar a recarga, sair da conta.

## Referência visual

`../assets/Wallet.dc.html`, `../assets/WalletMobile.dc.html`

## Observação de escopo

Entrega `feat/accounts-wallet` (item 6 do roadmap).

## Feature relacionada

specs/006-accounts-wallet: saldo, recarga, movimentos e "Sair da conta". Além do design: fichas em jogo com o caminho para a mesa, mudar o apelido, apagar a conta, aviso de privacidade e os estados carregando, vazio e erro.

specs/007-email-password-login: na seção Conta, criar ou trocar a senha e os modos de entrar. Não há design para isso, nem para as telas de entrar, criar conta, código e senha esquecida.

specs/008-sit-and-go: movimentos de entrada, devolução e prêmio, os das partidas que começaram com o caminho para o resultado, e a entrada como fichas em jogo.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
