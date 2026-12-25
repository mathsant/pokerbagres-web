# Tela: Início

**Slug**: `home`
**Arquivo de origem**: `assets/Home.dc.html` (1280×970), `assets/HomeMobile.dc.html` (390×1370, mesma tela com `m=true`)
**Última atualização**: 2026-12-22

<!--
Uma tela = um artboard do canvas ou uma imagem do export. Gerado por /design-import.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

> Nomes das mesas abertas ("Mesa do Pescador", "Sexta sem lei"…), blinds, lugares ocupados e o saldo da TopBar (33.950) são exemplos do design, não requisitos.

## Propósito

Porta de entrada: criar uma mesa, entrar numa mesa por convite ou sentar numa mesa aberta.

## Quando aparece no fluxo

Primeira tela ao abrir o site; também é a aba "Mesas" da [TopBar](../components.md#topbar).

## Computador

1. [TopBar](../components.md#topbar) com "Mesas" ativa.
2. **Abertura**, em duas colunas:
   - Esquerda: h1 "Poker com os amigos, sem valer dinheiro"; parágrafo "Crie a mesa, mande o link no grupo e cada um entra só com um apelido."; botão primário "Criar mesa"; rótulo "Recebeu um convite?" com campo "Cole o link ou o código" e botão claro "Entrar".
   - Direita: [MiniTable](../components.md#minitable) com os lugares de exemplo.
3. **Mesas abertas**: h2 + checkbox "Só com lugar vago" à direita; [Panel](../components.md#panel) com uma linha por mesa: nome (700 19px), "Blinds 25/50", [SeatDots](../components.md#seatdots) "4 de 6", e botão secundário "Sentar" ou o texto "Cheia".

## Celular

Artboard `HomeMobile.dc.html`, 390×1370: a mesma tela com `m=true`, sem layout próprio.

- [TopBar](../components.md#topbar) com a navegação numa segunda linha.
- As duas colunas da abertura viram uma: texto em cima, [MiniTable](../components.md#minitable) embaixo.
- As linhas da lista de mesas quebram com `flex-wrap`: nome (base de 190px), blinds (120px), lugares (128px) e botão se reorganizam em mais de uma linha.

## Componentes usados

- [TopBar](../components.md#topbar): `active=home`
- [Button](../components.md#button): `primary` (Criar mesa), `light` (Entrar), `secondary` (Sentar)
- [TextInput](../components.md#textinput): campo do convite
- [MiniTable](../components.md#minitable)
- [Panel](../components.md#panel)
- [SeatDots](../components.md#seatdots)

## Estados da tela

- **Preenchida**: cinco mesas de exemplo, uma cheia.
- **Filtrada**: com "Só com lugar vago" marcado, as mesas cheias somem.
- **Vazio, carregando, erro**: não estão no design (ex.: nenhuma mesa aberta, código de convite inválido).
- **Convidado**: a TopBar sem saldo.

## Dados exibidos

Lista de mesas abertas ao público: nome, blinds, lugares ocupados e total.

## Ações do usuário

Criar mesa, colar um link ou código de convite e entrar, filtrar mesas com lugar vago, sentar numa mesa aberta.

## Referência visual

`../assets/Home.dc.html`, `../assets/HomeMobile.dc.html`

## Observação de escopo

A seção "Mesas abertas" depende de mesas públicas (`feat/public-tables`, item 5 do roadmap). A parte de criar mesa e entrar por convite é da mesa privada (`feat/private-table`).

## Feature relacionada

specs/002-private-table: só a abertura, com "Criar mesa" e "Recebeu um convite?". "Mesas abertas" fica para a entrega 5.

specs/005-public-tables: "Mesas abertas" com o filtro "Só com lugar vago". Diverge do design: a linha separa pessoas de bots, e "Cheia" só aparece quando ninguém consegue sentar, nem no lugar de um bot. Os estados vazio, carregando e erro vêm da spec.

specs/006-accounts-wallet: saldo na TopBar e entrada com Google. Em "Mesas abertas", a mesa "Só contas" é identificada como tal.

specs/007-email-password-login: a entrada na TopBar oferece também e-mail e senha.

specs/010-landing-page: a [Landing](landing.md) substitui a abertura desta tela em "/". Daqui continua valendo "Mesas abertas".

specs/014-tables-page-create-modal: "Mesas abertas" sai de "/" e vai para a página Mesas, aberta pela aba "Mesas". Diverge do design, que junta tudo numa tela só.

specs/017-no-rebuy-tables: em "Mesas abertas", a mesa indica que é sem reentrada e, com a partida começada, mostra "Em andamento" no lugar de "Sentar". Não está no design.

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
