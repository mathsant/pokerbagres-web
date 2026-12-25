# Manifesto do Design

**Importado em**: 2026-12-22 (última reimportação: 2026-12-24)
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
| Landing | `landing` | `Landing` / `LandingMobile` | `screens/landing.md` | Brand, HeroTable, Button, TextInput, MiniTable, PlayingCard, Chip | specs/010-landing-page | — |
| Mesa | `table` | `Main` / `TableMobile` | `screens/table.md` | PlayerSeat, PlayingCard, ChipStack, PotDisplay, ActionBar | specs/002-private-table, specs/003-table-bots, specs/004-table-experience, specs/005-public-tables, specs/006-accounts-wallet, specs/008-sit-and-go, specs/009-leagues, specs/011-reveal-hands, specs/012-table-themes, specs/013-typed-bet-amount, specs/015-night-recap, specs/016-pot-identity, specs/017-no-rebuy-tables, specs/018-recap-3d-animations, specs/019-table-comforts | — |
| Início | `home` | `Home` / `HomeMobile` | `screens/home.md` | TopBar, Button, TextInput, MiniTable, Panel, SeatDots | specs/002-private-table, specs/005-public-tables, specs/006-accounts-wallet, specs/007-email-password-login, specs/014-tables-page-create-modal, specs/017-no-rebuy-tables | — |
| Criar mesa | `create-table` | `CreateTable` / `CreateTableMobile` | `screens/create-table.md` | TopBar, TextInput, Button, MiniTable, Panel | specs/002-private-table, specs/003-table-bots, specs/005-public-tables, specs/006-accounts-wallet, specs/007-email-password-login, specs/011-reveal-hands, specs/014-tables-page-create-modal, specs/017-no-rebuy-tables | — |
| Entrar na mesa | `join-table` | `JoinTable` / `JoinTableMobile` | `screens/join-table.md` | TopBar, MiniTable, TextInput, Button | specs/002-private-table, specs/003-table-bots, specs/005-public-tables, specs/006-accounts-wallet, specs/007-email-password-login, specs/011-reveal-hands, specs/015-night-recap, specs/017-no-rebuy-tables, specs/018-recap-3d-animations, specs/019-table-comforts | — |
| Sit & Go | `sit-and-go` | `SitAndGo` / `SitAndGoMobile` | `screens/sit-and-go.md` | TopBar, Panel, Chip, SeatDots, Button, DataTable | specs/008-sit-and-go | — |
| Resultado do Sit & Go | `sit-and-go-result` | `SitAndGoResult` / `SitAndGoResultMobile` | `screens/sit-and-go-result.md` | TopBar, ChipStack, Button, Panel, DataTable | specs/008-sit-and-go, specs/019-table-comforts | — |
| Liga | `league` | `League` / `LeagueMobile` | `screens/league.md` | TopBar, Button, Panel, DataTable | specs/009-leagues, specs/019-table-comforts | — |
| Carteira | `wallet` | `Wallet` / `WalletMobile` | `screens/wallet.md` | TopBar, ChipStack, Panel, Button, DataTable | specs/006-accounts-wallet, specs/007-email-password-login, specs/008-sit-and-go | — |
| Personalizar mesa | `customize-table` | `Customize` / `CustomizeMobile` | `screens/customize-table.md` | ThemePreview, ThemeOption, Scene, TableSurface, CardBack, Button | specs/012-table-themes, specs/016-pot-identity | implementada |

## Componentes

`Chip`, `ChipStack`, `PlayingCard`, `TopBar`, `MiniTable`, `Brand` e `HeroTable` são artboards da página "Peças" do canvas, mas são componentes, não telas. `ChipSet` é só a folha de referência das fichas e cartas, descrita em [components.md](components.md#folha-de-referência-chipset). `IconDirections`, `IconKit`, `AppIcon`, `AppIconMaskable` e `ShareImage` também são folhas de referência, descritas em [components.md](components.md#folhas-de-referência-ícones-e-imagem-de-compartilhamento).

| Componente | Variantes | Telas que usam | Status de implementação |
|---|---|---|---|
| TopBar | conta, convidado | Início, Criar mesa, Entrar na mesa, Sit & Go, Resultado, Liga, Carteira | não iniciada |
| Brand | clara sobre escuro; vinho e escura sobre claro | Landing, TopBar, Mesa | não iniciada |
| HeroTable | com e sem jogadores | Landing, folha ShareImage | não iniciada |
| Button | primary, light, secondary | todas as páginas | não iniciada |
| TextInput | md, lg | Landing, Início, Criar mesa, Entrar na mesa | não iniciada |
| Panel | surface, felt | Início, Criar mesa, Sit & Go, Resultado, Liga, Carteira | não iniciada |
| DataTable | com ou sem linha destacada | Sit & Go, Resultado, Liga, Carteira | não iniciada |
| SeatDots | 11px, 13px | Início, Sit & Go | não iniciada |
| MiniTable | com ou sem pilhas | Landing, Início, Criar mesa, Entrar na mesa | não iniciada |
| PlayingCard | frente, verso, com brilho | Mesa, Landing, folha ChipSet | não iniciada |
| Chip | 1, 5, 25, 100, 500, 1000, 5000 | Sit & Go, Landing, folha ChipSet | não iniciada |
| ChipStack | qualquer valor | Mesa, Resultado, Carteira, TopBar, MiniTable, folha ChipSet | não iniciada |
| PlayerSeat | desktop, mobile, me | Mesa (computador e celular) | não iniciada |
| PotDisplay | desktop, mobile | Mesa (computador e celular) | não iniciada |
| ActionBar | desktop, mobile | Mesa (computador e celular) | não iniciada |
| Scene | 8 cenários | Mesa, Personalizar mesa | não iniciada |
| TableSurface | 8 mesas | Mesa, Personalizar mesa | não iniciada |
| CardBack | 6 versos | Mesa, Personalizar mesa | não iniciada |
| ThemePreview | deitada, em pé | Personalizar mesa | não iniciada |
| ThemeOption | combinação, cenário, mesa, verso | Personalizar mesa | não iniciada |

## Arquivos importados

Em `assets/`, copiados de `docs/brief/design/` em 2026-12-22 e do export do canvas em 2026-12-24:

- `assets/canvas.json`: estrutura do canvas (7 páginas: Personalização, Ícone, Landing page, Mesa, Telas no computador, Telas no celular, Peças) e posição de cada artboard
- `assets/Landing.dc.html`, `assets/LandingMobile.dc.html`: landing
- `assets/IconDirections.dc.html`, `assets/IconKit.dc.html`, `assets/AppIcon.dc.html`, `assets/AppIconMaskable.dc.html`, `assets/ShareImage.dc.html`: folhas de referência dos ícones e da imagem de compartilhamento (não são telas)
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
- `assets/TopBar.dc.html`, `assets/MiniTable.dc.html`, `assets/Chip.dc.html`, `assets/ChipStack.dc.html`, `assets/PlayingCard.dc.html`, `assets/Brand.dc.html`, `assets/HeroTable.dc.html`: peças reutilizáveis
- `assets/Customize.dc.html`, `assets/CustomizeMobile.dc.html`: personalizar mesa
- `assets/Scene.dc.html`, `assets/TableTop.dc.html`, `assets/CardBack.dc.html`, `assets/ThemedTable.dc.html`, `assets/ThemedTableMobile.dc.html`: peças dos temas
- `assets/OptionsKits.dc.html`, `assets/OptionsPhones.dc.html`, `assets/OptionsScenes.dc.html`, `assets/OptionsTables.dc.html`, `assets/OptionsBacks.dc.html`: folhas de referência dos temas (não são telas)
- `assets/themes/`: `themes.json` e os 22 SVGs (8 cenários, 8 mesas, 6 versos), prontos para uso
- `assets/previews/`: as 7 combinações montadas, no computador e no celular (WebP)

Os artboards `*Mobile` das páginas apenas reaproveitam a versão de computador com `m=true`; cada par virou um arquivo de tela só. A mesa tem duas composições próprias (`Main` e `TableMobile`), também num arquivo só, `screens/table.md`. O `support.js` referenciado pelos `.dc.html` não veio no export; ele só é necessário para abrir os artboards no Claude Design.

## Histórico de importações

| Data | O que mudou |
|---|---|
| 2026-12-22 | Importação inicial: 22 artboards → 9 telas, 13 componentes, `tokens.css`. |
| 2026-12-22 | Revisão: 8 telas com seções "Computador" e "Celular" e slug; `ChipSet` deixou de ser tela (`screens/chips-and-cards.md` removido) e virou folha de referência em `components.md`; `table.md` ganhou perspectiva, posições dos 6 lugares e estados; movimento extraído de `prototype.html` para `design-system.md` e `tokens.css`; dados de exemplo marcados. |
| 2026-12-24 | Reimportação (31 artboards, iguais aos do canvas): tela nova `landing`; componentes novos Brand e HeroTable; folhas de referência IconDirections, IconKit, AppIcon, AppIconMaskable e ShareImage, com a direção C ("Bagre de espadas") escolhida; TopBar e Main mudaram só na marca, que virou Brand; tokens novos da landing e do ícone; nenhum token mudou de valor e nenhum componente saiu. As linhas de runtime do export foram trocadas pela original do canvas, e `canvas.json` veio no formato novo do export. |
| 2026-12-24 | Temas da mesa (pacote `pokerbagres-temas`): tela nova `customize-table`; componentes novos Scene, TableSurface, CardBack, ThemePreview e ThemeOption; cinco folhas de referência; `themes/` com 22 SVGs e `previews/` com 14 imagens; tokens de cor das mesas. Os 31 artboards anteriores vieram idênticos; `canvas.json` ganhou a página "Personalização". |

<!-- SDD:MANUAL:INICIO -->
<!-- Anotações manuais preservadas entre re-execuções de /design-import. -->
<!-- SDD:MANUAL:FIM -->
