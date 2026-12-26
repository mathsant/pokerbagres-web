# Tela: Entrar na mesa

**Slug**: `join-table`
**Arquivo de origem**: `assets/JoinTable.dc.html` (1280×620), `assets/JoinTableMobile.dc.html` (390×960, mesma tela com `m=true`)
**Última atualização**: 2026-12-22

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> Quem convidou ("Matheus"), o nome da mesa, os jogadores sentados, "5 de 6" e as fichas iniciais são exemplos do design, não requisitos.

## Propósito

Quem abriu um link de convite escolhe um apelido e senta na mesa, sem precisar de conta.

## Quando aparece no fluxo

Ao abrir o link de convite (`/m/<código>`), ao colar o código no [Início](home.md) ou ao clicar "Sentar" numa mesa aberta. Leva à [Mesa](table.md).

## Computador

1. [TopBar](../components.md#topbar) sem aba ativa, na versão de convidado (sem saldo).
2. Duas colunas:
   - **Esquerda**: [MiniTable](../components.md#minitable) com os jogadores já sentados (inicial, cor e nome embaixo) e o lugar livre. Quando o apelido é digitado, o lugar livre passa a mostrar a inicial dele em âmbar com a legenda "você".
   - **Direita**, um `<form>`:
     - h1 "Tem um lugar para você".
     - "Matheus chamou você para a **Mesa de terça**. Blinds 25/50, com 5 de 6 lugares ocupados."
     - "Como quer aparecer na mesa?": campo grande, até 12 caracteres, placeholder "Seu apelido".
     - Botão primário "Sentar na mesa" (60px).
     - "Você recebe 5.000 fichas que só valem nesta mesa. Não precisa de conta."
     - Botão secundário "Já tenho conta: entrar com Google".

## Celular

Artboard `JoinTableMobile.dc.html`, 390×960: a mesma tela com `m=true`, sem layout próprio.

- [TopBar](../components.md#topbar) de convidado com a navegação numa segunda linha.
- As colunas se empilham: mesa em miniatura em cima, formulário embaixo.

## Componentes usados

- [TopBar](../components.md#topbar): `guest`
- [MiniTable](../components.md#minitable): lugares com legenda
- [TextInput](../components.md#textinput): `lg`
- [Button](../components.md#button): `primary`, `secondary`

## Estados da tela

- **Apelido vazio**: lugar livre com "+".
- **Apelido digitado**: prévia do jogador no lugar.
- **Mesa cheia, convite inválido, apelido repetido, erro**: não estão no design.

## Dados exibidos

Quem convidou, nome da mesa, blinds, lugares ocupados e total, jogadores sentados, fichas iniciais.

## Ações do usuário

Digitar o apelido, sentar na mesa, ou entrar com Google.

## Referência visual

`../assets/JoinTable.dc.html`, `../assets/JoinTableMobile.dc.html`

## Observação de escopo

"Entrar com Google" é de `feat/accounts-wallet`.

## Feature relacionada

specs/002-private-table: sem o botão "entrar com Google". Também é a tela em que a criadora escolhe o apelido.

specs/003-table-bots: bots com o selo "bot" na lista de jogadores e, com a mesa cheia de bots, sentar para entrar na próxima mão no lugar de um bot.

specs/005-public-tables: destino do "Sentar" da lista. Em mesa pública, o texto não diz que alguém chamou a pessoa.

specs/006-accounts-wallet: "Já tenho conta: entrar com Google". Na mesa "Só contas", o campo de apelido dá lugar ao valor a levar da carteira. Com conta numa mesa comum, o apelido vem preenchido.

specs/007-email-password-login: "Já tenho conta" leva também à entrada com e-mail e senha.
specs/011-reveal-hands: aviso, antes de sentar, de que as cartas de todos abrem no fim de cada mão. Não está no design.

specs/017-no-rebuy-tables: aviso das regras antes de sentar, entrada fixa na "Só contas" e o estado "a partida já começou". Não estão no design.

specs/019-table-comforts: o placar final, visto pelo link da mesa fechada, ganha "Mãos ganhas", e a resenha ganha "Baixar imagem". Não estão no design.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->

specs/015-night-recap: o link de uma mesa privada já fechada mostra a resenha da noite com o placar final. A resenha não está no design.

specs/018-recap-3d-animations: na primeira abertura do link num navegador, o show 3D da resenha toca antes da página; depois, só pelo botão. O show não está no design.
