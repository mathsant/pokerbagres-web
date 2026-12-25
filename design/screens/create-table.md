# Tela: Criar mesa

**Slug**: `create-table`
**Arquivo de origem**: `assets/CreateTable.dc.html` (1280×860), `assets/CreateTableMobile.dc.html` (390×1330, mesma tela com `m=true`)
**Última atualização**: 2026-12-22

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> O nome "Mesa de terça" e o código `7K2Q` são exemplos do design, não requisitos. `[SEU DOMÍNIO]` é um espaço a preencher com o domínio do site, que ainda não foi escolhido.

## Propósito

Configurar uma mesa nova e receber o link para chamar os amigos.

## Quando aparece no fluxo

Pelo botão "Criar mesa" do [Início](home.md). Termina em "Ir para a mesa", que leva à [Mesa](table.md).

## Computador

1. [TopBar](../components.md#topbar) com "Mesas" ativa.
2. Duas colunas:
   - **Esquerda, formulário**:
     - h1 "Criar mesa".
     - "Nome da mesa": campo de texto, até 24 caracteres (exemplo: "Mesa de terça").
     - "Quem pode entrar": três opções em grade, "Só com o link", "Qualquer pessoa", "Só contas".
     - "Blinds": quatro opções, 10/20, 25/50, 50/100, 100/200, e embaixo "Cada um começa com 5.000 fichas." (2.000, 5.000, 10.000 ou 20.000, conforme o blind).
     - "Lugares": slider de 2 a 6 com o número em display à direita.
     - "Bots para completar": botões − e + de 48px com o número no meio (até lugares − 1).
     - "Nível dos bots": "Fácil", "Médio", "Difícil" (só aparece com 1 bot ou mais).
     - Se "Só contas": os controles de bot somem e aparece "Mesas só para contas usam as fichas da carteira e não aceitam bots."
   - **Direita, prévia**: [MiniTable](../components.md#minitable) com "você" no primeiro lugar, os bots com legenda "bot" e o resto vago; botão primário "Criar mesa" (60px, largura total).
3. **Depois de criar**, o botão vira um [Panel](../components.md#panel): h2 "Mesa pronta. Chame o pessoal", o link (`[SEU DOMÍNIO]/m/7K2Q`: o domínio é um espaço a preencher, o código é exemplo) num campo de leitura com botão "Copiar link" (vira "Copiado") e botão primário "Ir para a mesa".

## Celular

Artboard `CreateTableMobile.dc.html`, 390×1330: a mesma tela com `m=true`, sem layout próprio.

- [TopBar](../components.md#topbar) com a navegação numa segunda linha.
- As colunas se empilham: formulário em cima, prévia e botão "Criar mesa" embaixo.
- O link da mesa criada quebra em qualquer ponto (`overflow-wrap: anywhere`) para não estourar a largura.

## Componentes usados

- [TopBar](../components.md#topbar)
- [TextInput](../components.md#textinput): nome da mesa
- [Button](../components.md#button): `primary`, `light` (copiar), quadrado (− e +)
- [MiniTable](../components.md#minitable): prévia sem pilhas
- [Panel](../components.md#panel): mesa pronta
- Controle segmentado (só nesta tela, não virou componente): botões de 50px, raio 10, selecionado `#EEF1F4`/`#14171E`, os outros `#2C3341`, com `aria-pressed`, dentro de `<fieldset>` com `<legend>`.

## Estados da tela

- **Rascunho**: formulário + botão "Criar mesa".
- **Com bots / sem bots**: "Nível dos bots" só com bots > 0.
- **Só contas**: sem bots, com o aviso.
- **Mesa criada**: painel com o link. Mudar qualquer opção volta ao rascunho.
- **Link copiado**: rótulo do botão muda para "Copiado".
- **Erro / carregando**: não estão no design.

## Dados exibidos

Valores do formulário, fichas iniciais por blind, prévia dos lugares e o link da mesa criada.

## Ações do usuário

Dar nome, escolher quem pode entrar, blinds, lugares, quantidade e nível dos bots, criar a mesa, copiar o link e ir para a mesa.

## Referência visual

`../assets/CreateTable.dc.html`, `../assets/CreateTableMobile.dc.html`

## Observação de escopo

A tela mistura o que é de várias entregas: nome, blinds e lugares são da mesa privada; bots são de `feat/table-bots`; "Qualquer pessoa" é de `feat/public-tables`; "Só contas" é de `feat/accounts-wallet`. A spec de cada entrega decide quais controles aparecem nela.

## Feature relacionada

specs/002-private-table: nome, blinds e lugares, só com "Só com o link". Sem controles de bot, "Qualquer pessoa" e "Só contas".

specs/003-table-bots: "Bots para completar" e "Nível dos bots", com os bots na prévia.

specs/005-public-tables: "Quem pode entrar" com "Só com o link" e "Qualquer pessoa". "Só contas" continua fora (entrega 6).

specs/006-accounts-wallet: "Só contas", sem bots e com o aviso. Diverge do design: ao escolher "Só contas", aparece uma segunda escolha, só com o link ou em "Mesas abertas".

specs/007-email-password-login: ao escolher "Só contas" sem conta, a entrada oferece também e-mail e senha.
specs/011-reveal-hands: opção "Revelar as mãos no fim", só com "Só com o link". Não está no design.

specs/014-tables-page-create-modal: o mesmo conteúdo numa janela por cima da página Mesas. Diverge do design, que é uma página inteira.

specs/017-no-rebuy-tables: opção "Sem reentrada", desligada por padrão, em qualquer tipo de acesso. Não está no design.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
