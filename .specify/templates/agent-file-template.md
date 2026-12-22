# CLAUDE.md

Contexto do projeto para o Claude Code. Este arquivo tem duas partes:

1. Conteúdo abaixo desta linha e acima do marcador `SDD:AUTO-GERADO`: **edição manual livre** — convenções do time, links úteis, avisos para o agente. Nunca é sobrescrito pelos scripts do kit SDD.
2. Bloco entre `<!-- SDD:AUTO-GERADO:INICIO -->` e `<!-- SDD:AUTO-GERADO:FIM -->`: gerado por `.specify/scripts/bash/update-agent-context.sh` a partir do `plan.md` da feature ativa. Não edite essa parte à mão — ela é substituída a cada rodada do `/plan`.

## Diretrizes de comportamento

Regras para reduzir os erros mais comuns de LLMs ao programar. Adaptadas das [Karpathy guidelines](https://github.com/multica-ai/andrej-karpathy-skills) (MIT). Elas puxam para a cautela em vez da velocidade; em tarefas triviais, use o bom senso.

### 1. Pense antes de codar

**Não presuma. Não esconda a confusão. Exponha os trade-offs.**

Antes de implementar:
- Declare suas premissas explicitamente. Se estiver em dúvida, pergunte.
- Se houver mais de uma interpretação, apresente-as — não escolha uma em silêncio.
- Se existir um caminho mais simples, diga. Discorde quando fizer sentido.
- Se algo não estiver claro, pare. Diga o que está confuso. Pergunte.

### 2. Simplicidade primeiro

**O mínimo de código que resolve o problema. Nada especulativo.**

- Nenhuma funcionalidade além do que foi pedido.
- Nenhuma abstração para código usado uma única vez.
- Nenhuma "flexibilidade" ou "configurabilidade" que não foi pedida.
- Nenhum tratamento de erro para cenários impossíveis.
- Se você escreveu 200 linhas e dava para fazer em 50, reescreva.

Pergunte-se: "Um engenheiro sênior diria que isto está complicado demais?" Se sim, simplifique.

### 3. Mudanças cirúrgicas

**Mexa só no que precisa. Limpe só a sua própria bagunça.**

Ao editar código existente:
- Não "melhore" código, comentários ou formatação vizinhos.
- Não refatore o que não está quebrado.
- Siga o estilo existente, mesmo que você fizesse diferente.
- Se notar código morto não relacionado, mencione — não apague.

Quando suas mudanças deixarem órfãos:
- Remova imports/variáveis/funções que as SUAS mudanças deixaram sem uso.
- Não remova código morto preexistente sem que peçam.

O teste: cada linha alterada deve se ligar diretamente ao pedido do usuário.

### 4. Execução guiada por objetivo

**Defina critérios de sucesso. Repita até verificar.**

Transforme tarefas em objetivos verificáveis:
- "Adicionar validação" → "Escrever testes para entradas inválidas e fazê-los passar"
- "Corrigir o bug" → "Escrever um teste que reproduz o bug e fazê-lo passar"
- "Refatorar X" → "Garantir que os testes passam antes e depois"

Em tarefas de várias etapas, declare um plano breve:
```
1. [Etapa] → verificar: [checagem]
2. [Etapa] → verificar: [checagem]
3. [Etapa] → verificar: [checagem]
```

Critérios fortes permitem trabalhar sozinho até o fim. Critérios fracos ("fazer funcionar") exigem esclarecimento constante.

**Estas diretrizes estão funcionando se:** os diffs têm menos mudanças desnecessárias, há menos reescritas por complicação excessiva, e as perguntas de esclarecimento vêm antes da implementação, não depois dos erros.

## Perguntas ao usuário (regra fixa do kit SDD)

A "Regra de perguntas" do kit (ver `.specify/memory/constitution.md`) vale também para skills e plugins, não só para os comandos SDD: toda pergunta ao usuário é feita com `AskUserQuestion`, com 2-4 opções (a recomendada primeiro, marcada "(Recomendado)") e o campo livre "Outro". Quando uma skill ou plugin mandar perguntar em texto — por exemplo, as rodadas numeradas com resposta recomendada do `grilling` (usado por `grill-me` e `grill-with-docs`) — faça a mesma pergunta com `AskUserQuestion`: a resposta recomendada vira a primeira opção, e uma rodada com mais de 4 perguntas é dividida em várias chamadas.

## Convenções do projeto

[Preencha manualmente: estilo de código, padrões de commit, o que evitar, etc.]

## Comandos úteis

[Preencha manualmente: como rodar, testar, buildar este projeto.]

<!-- O bloco AUTO-GERADO é anexado abaixo na primeira vez que /plan rodar. -->
