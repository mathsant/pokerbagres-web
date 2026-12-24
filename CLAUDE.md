# CLAUDE.md: PokerBagres

Contexto do projeto para o Claude Code. Este arquivo tem duas partes:

1. Conteúdo abaixo desta linha e acima do marcador `SDD:AUTO-GERADO`: **edição manual livre** — convenções do time, links úteis, avisos para o agente. Nunca é sobrescrito pelos scripts do kit SDD.
2. Bloco entre `<!-- SDD:AUTO-GERADO:INICIO -->` e `<!-- SDD:AUTO-GERADO:FIM -->`: gerado por `.specify/scripts/bash/update-agent-context.sh` a partir do `plan.md` da feature ativa. Não edite essa parte à mão — ela é substituída a cada rodada do `/plan`.

## O projeto

Site de Texas Hold'em No-Limit para jogar com amigos, só com fichas fictícias. A primeira versão jogável é uma mesa privada por link, em que cada um entra só com um apelido.

- **Público e uso:** grupo de amigos, no celular (mesa em pé) e no computador (mesa deitada).
- **Stack:** Go no servidor, React + Vite + TypeScript no front, WebSocket e PostgreSQL, em um repositório só.
- **Situação:** entrega 1 (motor) pronta. Entrega 2 (mesa privada) implementada e testada localmente (Go, front e Playwright); falta o deploy no Render e a partida de teste com os amigos. Entrega 3 (bots na mesa) implementada e testada localmente na branch `feat/table-bots`; falta o roteiro manual do `quickstart.md` e o CI verde. Entrega 4 (experiência da mesa) implementada e testada localmente na branch `feat/table-experience`; faltam a medição de fluidez num celular real e a comparação com o protótipo (`specs/004-table-experience/quickstart.md`). Entrega 5 (mesas públicas) implementada e testada localmente na branch `feat/public-tables`, **desligada por padrão**; para ligar em produção faltam a resposta do advogado registrada em `docs/` e a conferência de `True-Client-IP` no Render (`specs/005-public-tables/quickstart.md`). Entrega 6 (conta, carteira e recarga) implementada e testada localmente na branch `feat/accounts-wallet`, **desligada por padrão**; faltam o CI verde e, para ligar em produção, a lista "Antes de ligar em produção" de `specs/006-accounts-wallet/quickstart.md`. Complemento da entrega 6, entrada com e-mail e senha: implementada e testada localmente na branch `feat/email-password-login`, com chave própria (`PASSWORD_LOGIN`) e **desligada por padrão**; faltam o CI verde e, para ligar em produção, a lista de `specs/007-email-password-login/quickstart.md`. Entrega 7 (Sit & Go): implementada e testada localmente na branch `feat/sit-and-go`, com chave própria (`SIT_AND_GO`, só com `ACCOUNTS`) e **desligada por padrão**; faltam o CI verde e, para ligar em produção, a lista de `specs/008-sit-and-go/quickstart.md`. Entrega 8 (ligas): implementada e testada localmente na branch `feat/leagues`, com chave própria (`LEAGUES`, só com `ACCOUNTS`) e **desligada por padrão**; faltam o CI verde, a revisão das decisões tomadas pelo agente em `specs/009-leagues/spec.md` e, para ligar em produção, a lista de `specs/009-leagues/quickstart.md`. Landing page, marca e ícones: implementados e testados localmente na branch `feat/landing-page`, sem chave própria; entregue; falta a lista "Depois do deploy" de `specs/010-landing-page/quickstart.md`. Revelar as mãos no fim (opção da mesa privada): implementada e testada localmente na branch `feat/reveal-hands`, sem chave própria; faltam o CI verde e o deploy. Temas da mesa (cenário, mesa e verso, guardados no navegador): implementados e testados localmente na branch `feat/table-themes`, sem chave própria e com a mesa de sempre como padrão; falta a medição de fluidez num celular real (`specs/012-table-themes/quickstart.md`). As chaves das entregas 5 a 8 estão ligadas no `render.yaml`; o que falta conferir está em `docs/deploy.md`.

### Onde está cada coisa

| Preciso de | Está em |
|---|---|
| Ordem dos comandos para começar | `docs/brief/README.md` |
| Princípios propostos | `docs/brief/constitution.md`, até existir `.specify/memory/constitution.md` |
| Stack, pastas e convenções propostas | `docs/brief/architecture.md`, até existir `.specify/memory/architecture.md` |
| Entregas, ordem, status, marcos, CI/deploy e valores iniciais | `docs/roadmap.md` |
| Como publicar, limites do plano gratuito e decisão sobre a mesa privada | `docs/deploy.md` |
| Descrição da primeira entrega | `docs/brief/spec-001-poker-engine.md` |
| Telas aprovadas | `docs/brief/design/`, e `design/` depois do `/design-import` |
| Comportamento de referência (animações, tempos, bots) | `docs/brief/reference/prototype.html` |

Quando os arquivos de `.specify/memory/` existirem, eles valem mais que os de `docs/brief/`.

### Regras de produto já decididas

- Mesas de 2 a 6 lugares no MVP. O motor aceita de 2 a 9.
- Dois tipos de ficha que nunca se misturam: a **da mesa**, que some quando ela fecha, e a **da carteira**, que pertence à conta.
- Convidado sem conta joga mesas privadas e públicas, sempre com fichas da mesa.
- Conta (login com Google ou com e-mail e senha, uma por e-mail) é obrigatória para carteira, recarga, Sit & Go, liga e mesas só para contas.
- Recarga de 15.000 fichas a cada 4 horas, sem acumular.
- Bots só em mesas com fichas da mesa. Nunca em mesa só para contas, Sit & Go ou liga.
- Sit & Go de uma mesa, que começa quando enche. Partida de liga não gasta fichas da carteira.
- Ficha não tem valor real: nada de compra, venda, transferência, saque ou prêmio.

### Roadmap

As oito entregas, com ordem, dependências e status, estão em `docs/roadmap.md`.

**Mesas públicas, contas, Sit & Go e ligas: ligadas em produção pelo `render.yaml`, sem consulta a um advogado, por decisão do Matheus de 2026-12-24 registrada em `docs/deploy.md`.** No código, as chaves continuam desligadas por padrão.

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

Copie `.env.example` para `.env` e carregue as variáveis antes de subir o servidor.

```bash
docker compose up -d db                               # Postgres 18 local (porta 5432)
go run ./cmd/server                                   # servidor em :8080 (aplica as migrations ao subir)
pnpm --dir web install                                # dependências do front (pnpm 12.30.1)
pnpm --dir web dev                                    # front em :5173, com proxy de /api e /ws para :8080
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./...   # tudo, com os testes de banco
go test -race ./...                                   # tudo, como o CI (sem TEST_DATABASE_URL, os testes de banco são pulados)
go test ./internal/poker -run Conservation -v         # 100 mil mãos aleatórias
go test ./internal/poker -run Reference -v            # 1.000 mãos contra engine.js
BOT_SIM=full go test ./internal/bot -run Sim -v       # simulação completa entre níveis de bot, sem -race (~7 min; o CI roda quando internal/bot ou internal/poker mudam)
BOT_THINK_MIN=100ms BOT_THINK_MAX=200ms go run ./cmd/server   # bots rápidos para testar à mão
PUBLIC_TABLES=true PUBLIC_ABSENCE_LIMIT=30s PUBLIC_IDLE_CLOSE=30s go run ./cmd/server   # mesas públicas ligadas, com tempos curtos
go run ./web/e2e/fakegoogle                           # Google simulado em 127.0.0.1:8091; as variáveis para subir com contas estão em specs/006-accounts-wallet/quickstart.md
go run ./web/e2e/fakemail                             # e-mail simulado: SMTP em 127.0.0.1:8093, mensagens em http://127.0.0.1:8092; variáveis em specs/007-email-password-login/quickstart.md
DEAL_GRACE=0s FOLD_PAUSE=1s SHOWDOWN_PAUSE=1s RUNOUT_STREET_PAUSE=0s go run ./cmd/server   # mãos rápidas; corta as animações do final
go test -short ./internal/poker                       # rápido: conservação com 5 mil mãos
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./...   # lint, como o CI
node docs/brief/reference/engine.test.js              # confere o motor de referência do protótipo
node internal/poker/testdata/gen_reference_hands.js > internal/poker/testdata/reference_hands.json   # regera o oráculo (determinístico)
pnpm --dir web test                                   # Vitest
pnpm --dir web lint                                   # ESLint (e `pnpm --dir web typecheck` para o tsc)
pnpm --dir web exec playwright install chromium       # uma vez, antes do e2e
pnpm --dir web e2e                                    # build do front + Playwright (sobe o servidor em :8090 com tempos curtos)
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate   # regera internal/db a partir de db/queries
go run github.com/gzuidhof/tygo@v0.2.21 generate      # regera web/src/generated/messages.ts a partir de internal/transport
docker build -t pokerbagres .                         # imagem de produção (front embutido no binário)
```

<!-- O bloco AUTO-GERADO é anexado abaixo na primeira vez que /plan rodar. -->

<!-- SDD:AUTO-GERADO:INICIO -->
<!-- Gerado automaticamente por update-agent-context.sh a partir de specs/012-table-themes/plan.md. -->
<!-- Não edite esta seção manualmente; edite o plan.md e rode o script de novo. -->

## Stack ativa (feature: feat/table-themes)



**Linguagem/versão**: TypeScript 6.0.3 estrito no front, Node 26.15.1; Go 1.27 (`toolchain go1.27.5`) sem mudança
**Dependências principais**: React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1; no servidor, chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21. Nenhuma nova
**Armazenamento**: `localStorage` do navegador; PostgreSQL 18.7 sem mudança
**Testes**: Vitest 5.1.2; Playwright 1.66.1; `go test -race ./...` com Postgres
**Plataforma-alvo**: navegadores de celular e computador; servidor Linux (container no Render)
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: até 3 artes baixadas ao abrir a mesa; 95% dos quadros em até 20 ms num celular intermediário
**Restrições**: servidor intocado; padrão igual ao de hoje; textos em pt-BR; contraste de 4,5:1 nos temas novos
**Escala/escopo**: 1 tela nova, 8 cenários, 8 mesas, 6 versos, 7 combinações

<!-- SDD:AUTO-GERADO:FIM -->
