# Princípios do PokerBagres

Contexto: site de Texas Hold'em No-Limit para jogar com amigos, só com fichas fictícias. Mesas privadas e públicas aceitam convidados sem conta.

## 1. O servidor decide

O cliente só pede ações. Embaralhamento, ordem de jogo, valores, potes, tempo e saldo são calculados no servidor. Uma ação fora da vez, com valor inválido ou repetida é recusada sem mudar o estado.

**Justificativa**: qualquer regra que rode no navegador pode ser alterada por quem joga.

## 2. Carta escondida não trafega

Nenhuma mensagem, log ou resposta de erro enviada a um jogador contém carta que ele não possa ver. Todo tipo de mensagem que leva o estado da mesa tem teste automático que prova isso. Os bots recebem a mesma visão que um jogador receberia.

**Justificativa**: esconder a carta só na interface não protege nada, porque o tráfego é visível no navegador.

## 3. Fichas se conservam

Nenhuma mão, partida, queda ou repetição de pedido cria ou destrói fichas. O motor é testado com mãos aleatórias, e a carteira é um livro de lançamentos imutáveis com chave de idempotência.

**Justificativa**: um pote errado uma única vez acaba com a confiança no jogo.

## 4. O motor é puro

`internal/poker` não importa rede, banco, relógio nem log. O baralho entra por parâmetro, então toda mão pode ser repetida em teste.

**Justificativa**: é a parte mais complexa e precisa ser testável em milissegundos.

## 5. Ficha não tem valor real

Nenhuma feature permite comprar, vender, transferir, sacar ou trocar fichas por prêmio. Não existe caixa de recompensa aleatória.

**Justificativa**: mantém o projeto fora de jogo de azar com dinheiro.

## 6. O jogo vem antes da animação

A tela sempre chega ao estado enviado pelo servidor, mesmo que uma animação seja interrompida, a aba fique escondida ou "reduzir movimento" esteja ativo.

**Justificativa**: animação atrasada não pode mostrar um estado falso nem tirar tempo do jogador.

## Restrições adicionais

- Até 6 lugares por mesa no MVP. O motor aceita de 2 a 9.
- Um único processo no MVP. Redis ou várias instâncias exigem decisão registrada.
- Dependência nova só com justificativa em `research.md`.

## Fluxo de desenvolvimento

- `internal/poker`, `internal/wallet` e a visão enviada ao jogador são feitos com teste antes do código.
- Os testes em Go rodam com `-race`.
- Toda migration é reversível.
