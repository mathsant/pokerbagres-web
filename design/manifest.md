# Manifesto do Design

**Importado em**: 2026-12-22
**Tipo de export**: arquivos .dc.html

<!--
Índice do que foi importado do Claude Design e ponte para o fluxo SDD.
Gerado por /design-import. A coluna "Feature" é preenchida pelo /specify quando a
tela vira spec; a "Status" à mão conforme a implementação avança.
O conteúdo gerado é sobrescrito no re-run; o bloco SDD:MANUAL é preservado.
-->

Canvas de origem: "PokerBagres: mesa e fichas". Linguagem visual em [design-system.md](design-system.md), tokens em [tokens.css](tokens.css).

## Telas

Cada tela é um arquivo só, com as seções "Computador" e "Celular". Nomes, saldos e datas que aparecem nas telas são exemplos, não requisitos; `[SEU DOMÍNIO]` é um espaço a preencher.

| Tela | Slug | Artboards (computador / celular) | Arquivo | Componentes principais | Feature | Status |
|---|---|---|---|---|---|---|
| Mesa | `table` | `Main` / `TableMobile` | `screens/table.md` | PlayerSeat, PlayingCard, ChipStack, PotDisplay, ActionBar | specs/002-private-table, specs/003-table-bots, specs/004-table-experience, specs/005-public-tables, specs/006-accounts-wallet, specs/008-sit-and-go, specs/009-leagues | — |
| Início | `home` | `Home` / `HomeMobile` | `screens/home.md` | TopBar, Button, TextInput, MiniTable, Panel, SeatDots | specs/002-private-table, specs/005-public-tables, specs/006-accounts-wallet, specs/007-email-password-login | — |
| Criar mesa | `create-table` | `CreateTable` / `CreateTableMobile` | `screens/create-table.md` | TopBar, TextInput, Button, MiniTable, Panel | specs/002-private-table, specs/003-table-bots, specs/005-public-tables, specs/006-accounts-wallet, specs/007-email-password-login | — |
| Entrar na mesa | `join-table` | `JoinTable` / `JoinTableMobile` | `screens/join-table.md` | TopBar, MiniTable, TextInput, Button | specs/002-private-table, specs/003-table-bots, specs/005-public-tables, specs/006-accounts-wallet, specs/007-email-password-login | — |
| Sit & Go | `sit-and-go` | `SitAndGo` / `SitAndGoMobile` | `screens/sit-and-go.md` | TopBar, Panel, Chip, SeatDots, Button, DataTable | specs/008-sit-and-go | — |
| Resultado do Sit & Go | `sit-and-go-result` | `SitAndGoResult` / `SitAndGoResultMobile` | `screens/sit-and-go-result.md` | TopBar, ChipStack, Button, Panel, DataTable | specs/008-sit-and-go | — |
| Liga | `league` | `League` / `LeagueMobile` | `screens/league.md` | TopBar, Button, Panel, DataTable | specs/009-leagues | — |
| Carteira | `wallet` | `Wallet` / `WalletMobile` | `screens/wallet.md` | TopBar, ChipStack, Panel, Button, DataTable | specs/006-accounts-wallet, specs/007-email-password-login, specs/008-sit-and-go | — |

## Componentes

`Chip`, `ChipStack`, `PlayingCard`, `TopBar` e `MiniTable` são artboards da página "Peças" do canvas, mas são componentes, não telas. `ChipSet` é só a folha de referência das fichas e cartas, descrita em [components.md](components.md#folha-de-referência-chipset).

| Componente | Variantes | Telas que usam | Status de implementação |
|---|---|---|---|
| TopBar | conta, convidado | Início, Criar mesa, Entrar na mesa, Sit & Go, Resultado, Liga, Carteira | não iniciada |
| Button | primary, light, secondary | todas as páginas | não iniciada |
| TextInput | md, lg | Início, Criar mesa, Entrar na mesa | não iniciada |
| Panel | surface, felt | Início, Criar mesa, Sit & Go, Resultado, Liga, Carteira | não iniciada |
| DataTable | com ou sem linha destacada | Sit & Go, Resultado, Liga, Carteira | não iniciada |
| SeatDots | 11px, 13px | Início, Sit & Go | não iniciada |
| MiniTable | com ou sem pilhas | Início, Criar mesa, Entrar na mesa | não iniciada |
| PlayingCard | frente, verso, com brilho | Mesa, folha ChipSet | não iniciada |
| Chip | 1, 5, 25, 100, 500, 1000, 5000 | Sit & Go, folha ChipSet | não iniciada |
| ChipStack | qualquer valor | Mesa, Resultado, Carteira, TopBar, MiniTable, folha ChipSet | não iniciada |
| PlayerSeat | desktop, mobile, me | Mesa (computador e celular) | não iniciada |
| PotDisplay | desktop, mobile | Mesa (computador e celular) | não iniciada |
| ActionBar | desktop, mobile | Mesa (computador e celular) | não iniciada |

## Arquivos importados

Em `assets/`, copiados de `docs/brief/design/`:

- `assets/canvas.json`: estrutura do canvas (4 páginas: Mesa, Telas no computador, Telas no celular, Peças) e posição de cada artboard
- `assets/Main.dc.html`: mesa no computador (interativo)
- `assets/TableMobile.dc.html`: mesa no celular
- `assets/ChipSet.dc.html`: folha de referência das fichas e cartas (não é tela)
- `assets/Home.dc.html`, `assets/HomeMobile.dc.html`: início
- `assets/CreateTable.dc.html`, `assets/CreateTableMobile.dc.html`: criar mesa
- `assets/JoinTable.dc.html`, `assets/JoinTableMobile.dc.html`: entrar na mesa
- `assets/SitAndGo.dc.html`, `assets/SitAndGoMobile.dc.html`: Sit & Go
- `assets/SitAndGoResult.dc.html`, `assets/SitAndGoResultMobile.dc.html`: resultado do Sit & Go
- `assets/League.dc.html`, `assets/LeagueMobile.dc.html`: liga
- `assets/Wallet.dc.html`, `assets/WalletMobile.dc.html`: carteira
- `assets/TopBar.dc.html`, `assets/MiniTable.dc.html`, `assets/Chip.dc.html`, `assets/ChipStack.dc.html`, `assets/PlayingCard.dc.html`: peças reutilizáveis

Os artboards `*Mobile` das páginas apenas reaproveitam a versão de computador com `m=true`; cada par virou um arquivo de tela só. A mesa tem duas composições próprias (`Main` e `TableMobile`), também num arquivo só, `screens/table.md`. O `support.js` referenciado pelos `.dc.html` não veio no export; ele só é necessário para abrir os artboards no Claude Design.

## Histórico de importações

| Data | O que mudou |
|---|---|
| 2026-12-22 | Importação inicial: 22 artboards → 9 telas, 13 componentes, `tokens.css`. |
| 2026-12-22 | Revisão: 8 telas com seções "Computador" e "Celular" e slug; `ChipSet` deixou de ser tela (`screens/chips-and-cards.md` removido) e virou folha de referência em `components.md`; `table.md` ganhou perspectiva, posições dos 6 lugares e estados; movimento extraído de `prototype.html` para `design-system.md` e `tokens.css`; dados de exemplo marcados. |

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
