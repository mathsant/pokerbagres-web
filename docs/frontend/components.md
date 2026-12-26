# Páginas e componentes

O que cada um faz. As propriedades estão nos tipos de cada arquivo, e o visual, em [`design/components.md`](../../design/components.md) e [`design/screens/`](../../design/screens/).

## Comuns (`shared/components`)

| Componente | Para quê |
|---|---|
| `Button` | Botão das páginas. Com `to` ou `href`, vira um link com a mesma aparência |
| `TextInput` | Campo de uma linha, com rótulo e erro anunciado |
| `PasswordInput` | Senha, com botão para ver o que foi digitado |
| `GoogleButton` | Entrada com o Google, que volta para a mesma página |
| `SignInButtons` | As formas de entrada que estão ligadas |
| `TopBar` | Barra das páginas: abas, saldo ou entrada |
| `Panel` | Bloco de conteúdo |
| `DataTable` | Tabela de dados, com a linha da pessoa em destaque |
| `PlayingCard` | Uma carta. Sem `card`, desenha o verso, sem saber qual é |
| `FlipCard` | Carta que vira |
| `Chip`, `ChipStack` | Ficha e pilha. São enfeite: o valor em texto vem sempre ao lado |
| `MiniTable` | A mesa vista de cima, na criação e no convite |
| `SeatDots` | Lugares ocupados e livres |
| `Brand` | A marca |
| `BotBadge` | Selo "bot" |
| `LoadingPage` | Página enquanto carrega |

`avatar.ts`, `cardBack.ts`, `catfish.ts` e `chipSplit.ts` são ajudas desses componentes: cor e inicial de cada lugar, verso escolhido, desenho do bagre e divisão do valor em fichas.

## Início e mesas (`features/lobby` e `features/landing`)

| Componente | Para quê |
|---|---|
| `HomePage` | Apresentação do jogo e convite |
| `TablesPage` | Mesas abertas e "Criar mesa" |
| `CreateTableWindow` | Janela sobre a página "Mesas". Fecha com Esc ou "Fechar", nunca ao clicar fora |
| `CreateTableForm` | Nome, quem entra, blinds, lugares, bots e revelar as mãos |
| `JoinTablePage` | Convite: apelido ou valor a levar, e os casos em que não dá para entrar |
| `FinalScoreboard` | Placar de uma mesa fechada |
| `OpenTables` | Lista das mesas públicas |
| `BuyInField` | Quanto levar da carteira, arrastando ou digitando |
| `AdultNotice` | Aviso de idade e de que as fichas não valem nada |
| `HeroTable`, `PhoneTable` | Desenhos parados da mesa, no computador e no celular |
| `Sample` | Pedaço do jogo mostrado como imagem, fora do foco e da leitura |
| `LandingSections`, `LandingFooter` | Restante da página inicial e rodapé |
| `RecapSection` | Resenha e placar na página inicial. "Ver o show" abre o `RecapShow` com a noite inventada de `sampleNight.ts` |

`buyIn.ts` calcula os limites da entrada a partir do que o servidor mandou e do saldo.

## Mesa (`features/table`)

### Tela e jogadores

| Componente | Para quê |
|---|---|
| `TablePage` | Conecta, trata as saídas e escolhe o que mostrar |
| `TableScreen` | Desenha a mesa |
| `TableTop` | Mesa em perspectiva, cadeiras, board e botão do dealer |
| `PlayerSeat` | Placa de outro jogador |
| `MyBar` | Barra da própria pessoa, com fichas e relógio |
| `EmptySeat` | Lugar vago: adicionar bot ou copiar o convite |
| `HandCards` | As duas cartas de um jogador |
| `RevealedLabel` | Nome da mão revelada |
| `PotDisplay` | Pote, total e potes paralelos |
| `PotVessel` | O pote desenhado, com as fichas dentro |
| `TurnClock` | Tempo da vez e da reserva |

### Ações e diálogos

| Componente | Para quê |
|---|---|
| `ActionBar` | Botões e valor da vez |
| `Dialog` | Caixa modal. Fecha com Esc ou ao clicar fora |
| `AddBotDialog`, `BotDialog` | Adicionar, mudar o nível e tirar um bot |
| `PlayerDialog` | Placa de outra pessoa, aberta por quem não cuida da mesa |
| `RemovePlayerDialog`, `CloseTableDialog` | Só para quem criou a mesa (`HostSeatDialog.tsx`) |
| `RebuyPanel`, `WalletRebuyPanel` | Pegar mais fichas, da mesa ou da carteira |
| `SitOutBanner` | Voltar a jogar |
| `ClosedNotice` | Fim da mesa para este navegador |

### Reações e som

| Componente | Para quê |
|---|---|
| `ReactionPicker` | Botão "Reagir" e as seis reações |
| `ReactionBubble` | Reação sobre a placa |
| `ReactionAnnouncer` | Reações para leitores de tela |
| `MuteButton` | Silenciar as reações de alguém |
| `SoundButton` | "Som", que abre o volume: ícone que silencia, slider e número. Com `shield`, o toque fora só fecha o painel |

### Painéis, torneio e temas

| Componente | Para quê |
|---|---|
| `WallClock` | Tempo de jogo, na parede |
| `ScoreboardPanel`, `ScoreboardTable` | Placar; com posições na mesa sem reentrada (`ranking.ts`) |
| `HandsPanel` | Últimas mãos |
| `TournamentBar` | Próximos blinds, jogadores e prêmios |
| `TournamentWait` | O que a mesa diz sem mão em andamento |
| `MatchBar`, `MatchWait` | O mesmo, na mesa sem reentrada |
| `LeaveMatchDialog` | Confirma a saída da partida sem reentrada |
| `StandingsPanel` | Classificação, no lugar do placar |
| `LeaveTournamentDialog` | Confirma a saída do torneio |
| `CustomizeTable` | "Personalizar mesa" |
| `ThemePreview`, `ThemeOption` | Prévia e miniatura de um tema |

## Resenha (`features/recap`)

`NightRecap` mostra os prêmios em `ClosedNotice` e em `JoinTablePage`, acima do placar. Os textos saem de `recapText.ts`.

A imagem é desenhada no navegador, em um canvas (`recapImage.ts`), e fica pronta antes do clique, porque alguns navegadores só abrem o menu de compartilhar logo depois dele. `share.ts` abre esse menu em celular e tablet, que também têm "Baixar imagem". No computador só há o segundo botão, porque o menu do sistema atrapalha quem quer o arquivo. A imagem não traz o link da mesa.

### Show 3D (`features/recap/show`)

Antes da página, `RecapShow` passa os prêmios um por vez em um `<dialog>` de tela cheia.

| Arquivo | Para quê |
|---|---|
| `useRecapShow.ts` | Quando o show abre e o texto do botão |
| `RecapShow.tsx` | Textos, avançar, "Pular" e som, em HTML por cima do canvas |
| `order.ts` | Ordem dos prêmios, momento da revelação e duração de cada um |
| `stage.ts` | Palco do Three.js: luz, câmera, relógio e nitidez conforme a fluidez |
| `kit.ts` | Fichas, cartas, olhos e materiais comuns, nas cores de `tokens.css` |
| `scenes/` | Uma cena por prêmio |
| `showSounds.ts` | Sons de cada cena, em segundos desde o começo dela |
| `seenShow.ts`, `support.ts` | Se já foi visto; se há WebGL 2 e "reduzir movimento" |

- **O relógio é do palco.** Ele avisa quando revelar e quando passar (`onReveal`, `onEnd`). Com a aba escondida, tudo pausa junto.
- **Uma cena é função do tempo.** `update(t)` calcula tudo a partir de `t`, sem guardar estado, e por isso um toque pode saltar para a revelação.
- **O show nunca é obrigatório.** Demora, falha ou perda do WebGL levam à página, sem aviso. Só na página inicial, onde a pessoa pediu para ver, há um.
- **O download é separado.** `stage.ts` só é importado quando o show abre. Não o importe de outro lugar, a não ser como tipo.
- **Nada vem de fora.** Modelos e texturas são feitos por código, e os sons, pelo Web Audio. Não há arquivo nem licença além da do Three.js (MIT). As imagens em `features/landing/images` são capturas dessas cenas: refaça-as se uma cena mudar.

Para criar uma cena: um arquivo em `scenes/` que devolve um `AwardScene`, o tempo em `order.ts`, os sons em `showSounds.ts` e a cor de fundo em `RecapShow.module.css`.

## Conta e carteira (`features/account` e `features/wallet`)

| Componente | Para quê |
|---|---|
| `LoginPage`, `RegisterPage` | Entrar e criar conta |
| `ForgotPasswordPage` | Senha nova, com código por e-mail |
| `SignupPage` | Apelido. A conta só existe depois daqui |
| `PrivacyPage` | O que é guardado, por quê, por quanto tempo e como apagar |
| `AccountPage` | Moldura das páginas de entrada |
| `CodeForm` | Código recebido e, se for o caso, a senha nova |
| `LoginNotice` | O que houve na última tentativa com o Google |
| `WalletPage` | Saldo, recarga, extrato e conta |
| `RefillPanel` | Recarga pronta, ou quanto falta |
| `EntriesTable` | Extrato |
| `AccountSettings` | Apelido, sair e apagar a conta |
| `PasswordSettings` | Formas de entrada e senha |

`useWayIn` reúne o que as páginas de e-mail e senha têm em comum: para onde voltar e o pedido de código aberto.

## Sit & Go e ligas (`features/sitgo` e `features/league`)

| Componente | Para quê |
|---|---|
| `SitAndGoPage` | Filas abertas |
| `SitAndGoResultPage`, `Podium` | Resultado e pódio |
| `SitAndGoWatcher` | Em todas as páginas: leva à partida que começou |
| `LeaguesPage`, `MatchCount` | Ligas da pessoa e criação |
| `LeaguePage` | Classificação, partidas, membros e temporadas |
| `LeagueInvitePage` | Convite de uma liga |
| `LeagueResultPage` | Resultado de uma partida |
| `MatchPanel` | Partida marcada ou em andamento, com a confirmação |
| `Members` | Membros da liga |
| `Organize`, `NewSeason` | O que só quem organiza faz, e a temporada nova |
| `ConfirmDialog` | Confirma o que não tem volta |

## Criar um componente

1. Procure antes um que já sirva, aqui e em `design/components.md`.
2. Se for de uma parte só, ponha em `features/<parte>/components`. Se for de várias, em `shared/components`.
3. Use os tokens em vez de cores e medidas soltas.
4. Escreva o teste ao lado, pelo que a pessoa vê e faz.
5. Adicione uma linha nesta página e siga [Versões e documentação](../versioning.md).
