# CLAUDE.md: PokerBagres

Contexto do projeto para o Claude Code. Este arquivo tem duas partes:

1. Conteúdo abaixo desta linha e acima do marcador `SDD:AUTO-GERADO`: **edição manual livre** — convenções do time, links úteis, avisos para o agente. Nunca é sobrescrito pelos scripts do kit SDD.
2. Bloco entre `<!-- SDD:AUTO-GERADO:INICIO -->` e `<!-- SDD:AUTO-GERADO:FIM -->`: gerado por `.specify/scripts/bash/update-agent-context.sh` a partir do `plan.md` da feature ativa. Não edite essa parte à mão — ela é substituída a cada rodada do `/plan`.

## O projeto

Site de Texas Hold'em No-Limit para jogar com amigos, só com fichas fictícias. A primeira versão jogável é uma mesa privada por link, em que cada um entra só com um apelido.

- **Público e uso:** grupo de amigos, no celular (mesa em pé) e no computador (mesa deitada).
- **Stack:** Go no servidor, React + Vite + TypeScript no front, WebSocket e PostgreSQL, em um repositório só.
- **Situação:** projeto novo, sem código. Falta rodar `/constitution`, `/architecture`, `/localdev` e `/design-import`, nesta ordem.

### Onde está cada coisa

| Preciso de | Está em |
|---|---|
| Ordem dos comandos para começar | `docs/brief/README.md` |
| Princípios propostos | `docs/brief/constitution.md`, até existir `.specify/memory/constitution.md` |
| Stack, pastas e convenções propostas | `docs/brief/architecture.md`, até existir `.specify/memory/architecture.md` |
| Entregas, ordem, status, marcos, CI/deploy e valores iniciais | `docs/roadmap.md` |
| Descrição da primeira entrega | `docs/brief/spec-001-poker-engine.md` |
| Telas aprovadas | `docs/brief/design/`, e `design/` depois do `/design-import` |
| Comportamento de referência (animações, tempos, bots) | `docs/brief/reference/prototype.html` |

Quando os arquivos de `.specify/memory/` existirem, eles valem mais que os de `docs/brief/`.

### Regras de produto já decididas

- Mesas de 2 a 6 lugares no MVP. O motor aceita de 2 a 9.
- Dois tipos de ficha que nunca se misturam: a **da mesa**, que some quando ela fecha, e a **da carteira**, que pertence à conta.
- Convidado sem conta joga mesas privadas e públicas, sempre com fichas da mesa.
- Conta (login só com Google) é obrigatória para carteira, recarga, Sit & Go, liga e mesas só para contas.
- Recarga de 15.000 fichas a cada 4 horas, sem acumular.
- Bots só em mesas com fichas da mesa. Nunca em mesa só para contas, Sit & Go ou liga.
- Sit & Go de uma mesa, que começa quando enche. Partida de liga não gasta fichas da carteira.
- Ficha não tem valor real: nada de compra, venda, transferência, saque ou prêmio.

### Roadmap

As oito entregas, com ordem, dependências e status, estão em `docs/roadmap.md`.

**Mesas públicas (`feat/public-tables`): não abrir ao público antes de confirmar com um advogado as regras de idade do ECA Digital.**

Uma entrega por vez, cada uma com sua spec. Não antecipe trabalho das seguintes.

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

O detalhe fica em `.specify/memory/architecture.md`. O que não pode ser esquecido:

- **O servidor decide.** O front só pede ações e mostra o que recebe. Nenhuma regra de poker no navegador.
- **Carta escondida não trafega.** Toda mensagem com estado da mesa é montada por jogador e tem teste que prova que não vaza carta alheia. Isso inclui logs e erros.
- **Fichas são inteiros** (`int64`), nunca ponto flutuante, e se conservam em qualquer mão, falha ou repetição.
- **`internal/poker` é puro:** sem rede, banco, relógio ou log. O baralho entra por parâmetro.
- **Uma goroutine por mesa** é dona do estado, com comandos por channel. Sem mutex em volta dele.
- **Código em inglês**, textos da interface em pt-BR.
- **Commits** no padrão Conventional Commits, em inglês, pelo `/commit`.
- O arquivo `docs/brief/reference/engine.js` serve para conferir resultados. Não porte linha a linha: escreva Go idiomático a partir da spec.

O autor está aprofundando Go. Ao entregar uma mudança, explique em poucas linhas as escolhas próprias da linguagem, como channels, interfaces e erros, para ele revisar a diff com segurança.

## Comandos úteis

Ainda não há servidor nem front: o `/localdev` define como subir o ambiente quando houver.

```bash
go test -race ./...                                   # tudo, como o CI
go test ./internal/poker -run Conservation -v         # 100 mil mãos aleatórias
go test ./internal/poker -run Reference -v            # 1.000 mãos contra engine.js
go test -short ./internal/poker                       # rápido: conservação com 5 mil mãos
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./...   # lint, como o CI
node docs/brief/reference/engine.test.js              # confere o motor de referência do protótipo
node internal/poker/testdata/gen_reference_hands.js > internal/poker/testdata/reference_hands.json   # regera o oráculo (determinístico)
```

<!-- O bloco AUTO-GERADO é anexado abaixo na primeira vez que /plan rodar. -->

<!-- SDD:AUTO-GERADO:INICIO -->
<!-- Gerado automaticamente por update-agent-context.sh a partir de specs/001-poker-engine/plan.md. -->
<!-- Não edite esta seção manualmente; edite o plan.md e rode o script de novo. -->

## Stack ativa (feature: feat/poker-engine)



**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`)
**Dependências principais**: só biblioteca padrão; ferramentas: golangci-lint v2.16.0 + gofumpt v0.12.0; Node 26 só para gerar o arquivo de conferência
**Armazenamento**: N/A
**Testes**: `go test -race ./...`, testes em tabela; conferência com `docs/brief/reference/engine.js` por JSON commitado
**Plataforma-alvo**: servidor Linux (pacote usado pelo binário `cmd/server` a partir da entrega 2)
**Tipo de projeto**: web (backend Go + SPA), nesta entrega só o pacote Go
**Metas de performance**: 100 mil mãos aleatórias no teste em poucos segundos (sem `-race`); sem meta de produção
**Restrições**: `internal/poker` sem rede, banco, relógio, log, acaso ou `os`; fichas `int64`; nenhuma carta em erro
**Escala/escopo**: 1 pacote, ~11 tipos públicos, 2 a 9 jogadores por mão

<!-- SDD:AUTO-GERADO:FIM -->
