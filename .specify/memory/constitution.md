# Constituição de PokerBagres

<!--
SYNC IMPACT REPORT (preenchido pelo /constitution a cada alteração)
Versão: 0.0.0 → 1.0.0 (criação inicial)
Princípios: adicionados 1. O servidor decide; 2. Carta escondida não trafega; 3. Fichas se conservam;
  4. O motor é puro; 5. Ficha não tem valor real; 6. O jogo vem antes da animação.
  Mantidas as regras fixas do kit (idioma do código: inglês; dúvidas com opções + texto livre).
Seções adicionadas: Restrições Adicionais, Fluxo de Desenvolvimento (fonte: docs/brief/constitution.md).
Templates que podem precisar de revisão:
  - plan-template.md: "Verificação da Constituição" é genérica ("Princípio [N]"); o /plan deve listar os 6 princípios + as 2 regras do kit.
  - spec-template.md: sem alteração necessária.
  - tasks-template.md: sem alteração necessária (já cita a regra de idioma); tarefas de teste-antes-do-código para internal/poker, internal/wallet e visão do jogador vêm do Fluxo de Desenvolvimento.

-->

## Princípios Centrais

Contexto: site de Texas Hold'em No-Limit para jogar com amigos, só com fichas fictícias. Mesas privadas e públicas aceitam convidados sem conta.

### Idioma do código: inglês (regra fixa do kit — não editável)

Todo artefato técnico do projeto é escrito em **inglês**, sem exceção: nomes de arquivos e pastas, identificadores de código (variáveis, funções, classes, métodos, constantes, tipos, módulos, pacotes), nomes de branch, nomes de tabela/coluna/índice, chaves de configuração e de tradução, nomes de recursos de infra, mensagens de commit e comentários no código.

Português (ou outro idioma) é permitido **apenas** em conteúdo voltado ao usuário final (textos de interface, mensagens exibidas, documentação de produto) e na documentação do fluxo SDD em si (`spec.md`, `plan.md`, `tasks.md` e afins continuam em português).

**Justificativa**: mantém a base de código consistente, legível por qualquer ferramenta e colaborador, e evita mistura de idiomas em identificadores — que é fonte recorrente de bugs de digitação e de convenção. Esta regra vem do kit e vale para todo projeto; `/constitution` não deve removê-la nem transformá-la em placeholder. Se um projeto específico precisar de exceção, ela deve ser documentada explicitamente na seção "Restrições Adicionais" com justificativa.

### Dúvidas ao usuário: sempre com opções + texto livre (regra fixa do kit — não editável)

Toda dúvida, confirmação ou decisão que dependa do usuário durante o fluxo SDD (e em qualquer trabalho feito neste projeto com o kit) é perguntada com **opções de resposta concretas** (cada uma com seu trade-off, a recomendada primeiro) **mais um campo de texto livre**, para que o usuário tenha um norte do que decidir e, se nenhuma opção servir, possa digitar o que quer. Nunca assumir a resposta, nunca perguntar sem opções.

**Justificativa**: reduz o esforço de decisão, expõe alternativas que o usuário talvez não tivesse considerado e evita suposições silenciosas. Esta regra vem do kit e vale para todo projeto; `/constitution` não deve removê-la nem transformá-la em placeholder.

### 1. O servidor decide

O cliente só pede ações. Embaralhamento, ordem de jogo, valores, potes, tempo e saldo são calculados no servidor. Uma ação fora da vez, com valor inválido ou repetida é recusada sem mudar o estado.

**Justificativa**: qualquer regra que rode no navegador pode ser alterada por quem joga.

### 2. Carta escondida não trafega

Nenhuma mensagem, log ou resposta de erro enviada a um jogador contém carta que ele não possa ver. Todo tipo de mensagem que leva o estado da mesa tem teste automático que prova isso. Os bots recebem a mesma visão que um jogador receberia.

**Justificativa**: esconder a carta só na interface não protege nada, porque o tráfego é visível no navegador.

### 3. Fichas se conservam

Nenhuma mão, partida, queda ou repetição de pedido cria ou destrói fichas. O motor é testado com mãos aleatórias, e a carteira é um livro de lançamentos imutáveis com chave de idempotência.

**Justificativa**: um pote errado uma única vez acaba com a confiança no jogo.

### 4. O motor é puro

`internal/poker` não importa rede, banco, relógio nem log. O baralho entra por parâmetro, então toda mão pode ser repetida em teste.

**Justificativa**: é a parte mais complexa e precisa ser testável em milissegundos.

### 5. Ficha não tem valor real

Nenhuma feature permite comprar, vender, transferir, sacar ou trocar fichas por prêmio. Não existe caixa de recompensa aleatória.

**Justificativa**: mantém o projeto fora de jogo de azar com dinheiro.

### 6. O jogo vem antes da animação

A tela sempre chega ao estado enviado pelo servidor, mesmo que uma animação seja interrompida, a aba fique escondida ou "reduzir movimento" esteja ativo.

**Justificativa**: animação atrasada não pode mostrar um estado falso nem tirar tempo do jogador.

## Restrições Adicionais

- Até 6 lugares por mesa no MVP. O motor aceita de 2 a 9.
- Um único processo no MVP. Redis ou várias instâncias exigem decisão registrada.
- Dependência nova só com justificativa em `research.md`.

## Fluxo de Desenvolvimento

- `internal/poker`, `internal/wallet` e a visão enviada ao jogador são feitos com teste antes do código.
- Os testes em Go rodam com `-race`.
- Toda migration é reversível.

## Governança

Esta constituição tem precedência sobre qualquer outra prática do projeto. Alterações exigem:

1. Documentação da mudança e justificativa.
2. Atualização do Sync Impact Report no topo deste arquivo.
3. Verificação de que `plan-template.md` ainda reflete os princípios vigentes (seção "Verificação da Constituição").

Toda revisão de PR/plano deve confirmar conformidade com estes princípios. Complexidade não justificada deve ser rejeitada ou documentada em "Rastreio de Complexidade" no `plan.md`.

**Versão**: 1.0.0 | **Ratificada em**: 2026-12-22 | **Última alteração**: 2026-12-22
