# Changelog do front-end

O formato é o do [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e as versões seguem o [SemVer](https://semver.org/lang/pt-BR/). Como e quando escrever aqui está em [Versões e documentação](../versioning.md).

## [1.7.0] - 2026-12-25

### Adicionado

- Seção "A noite acaba em resenha" na página inicial, com uma imagem de cada cena, um placar de exemplo e "Ver o show", que abre o show 3D com prêmios de exemplo.

## [1.6.0] - 2026-12-25

### Adicionado

- Volume: "Som" abre um painel com slider de 0 a 100, na mesa e no show da resenha.
- Relógio na parede da mesa, com o tempo desde a primeira mão.
- Coluna "Mãos ganhas" no placar, na classificação e nos resultados do Sit & Go e da liga.
- "Baixar imagem" na resenha.

### Alterado

- No computador, a imagem da resenha é baixada direto, sem abrir o menu de compartilhar, que fica só para celular e tablet.

### Corrigido

- A classificação do torneio não mostra mais o fim da mão antes da mesa.

## [1.5.0] - 2026-12-25

### Adicionado

- Show 3D da resenha, em tela cheia: um prêmio por vez, cada um com a sua cena, os seus sons e o nome de quem ganhou no auge. Começa sozinho na primeira vez em cada navegador; depois, por "Rever o show".
- Sem 3D no aparelho, com "reduzir movimento" ou se o show demorar mais de 5 segundos, a resenha abre direto na página, como antes.

## [1.4.0] - 2026-12-25

### Adicionado

- Opção "Sem reentrada" ao criar a mesa, com as regras no convite e o aviso "Em andamento" na lista.
- Na partida: "Começar", próximos blinds, quantos restam, posição de quem foi eliminado, que pode assistir, e confirmação para sair.
- O campeão e a classificação no fim da mesa e na imagem da resenha.

## [1.3.0] - 2026-12-25

### Adicionado

- O pote é um pote desenhado, com as fichas dentro. Cada mesa tem a sua pintura, que também aparece na prévia de "Personalizar".

### Alterado

- A aposta do lugar de cima fica junto da placa do jogador, longe do pote.
- Os potes paralelos ficam embaixo do total.
- No computador, o botão do dealer do lugar de cima fica à esquerda das cartas. No celular, o dos dois lugares ao lado dele subiu.
- Depois do pagamento, o pote continua na mesa, vazio, até a próxima mão.

## [1.2.0] - 2026-12-25

### Adicionado

- Resenha da noite no fim da mesa privada e no link dela: os prêmios acima do placar final.
- Imagem da resenha, para compartilhar pelo menu do aparelho ou baixar.
- A página de privacidade conta o que fica guardado das mesas.

## [1.1.0] - 2026-12-24

### Adicionado

- Página "Mesas", em `/tables`, com as mesas abertas e "Criar mesa".

### Alterado

- Criar mesa é uma janela sobre a página "Mesas". O endereço `/new` continua valendo e a abre.
- A aba "Mesas" leva à página nova, e a página inicial não mostra mais a lista.

## [1.0.0] - 2026-12-24

Primeira versão numerada: o que já estava na `main`.

### Adicionado

- Página inicial, com apresentação do jogo e as mesas abertas.
- Criar mesa, entrar por convite e jogar, no celular e no computador.
- Mesa animada, com sons, reações, placar e últimas mãos.
- Controles da vez, com valor arrastado ou digitado.
- Bots, com nível e troca pela própria mesa.
- Cartas de todos no fim da mão, nas mesas que revelam.
- Temas da mesa: cenário, mesa e verso das cartas.
- Contas com Google ou com e-mail e senha.
- Carteira, com recarga e extrato.
- Sit & Go, com filas, classificação e resultado.
- Ligas, com convite, partidas, classificação e temporadas.
- Ícones, manifesto e prévia de link.
