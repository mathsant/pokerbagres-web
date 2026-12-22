# Plano de Implementação: Motor de poker

**Branch**: `feat/poker-engine` | **Data**: 2026-12-22 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/001-poker-engine/spec.md`

## Resumo

Motor de Texas Hold'em No-Limit que conduz uma mão de 2 a 9 jogadores do início ao acerto, monta a visão de cada lugar sem carta alheia e repete o mesmo resultado a partir do mesmo baralho e das mesmas ações. Abordagem: pacote Go puro `internal/poker`, só com biblioteca padrão, em que `*Hand` valida cada ação antes de mudar o estado e avança sozinho entre rodadas. Testes vêm antes do código: exemplos do brief, 100 mil mãos aleatórias, vazamento de carta, ações inválidas, repetição, pureza e 1.000 mãos conferidas contra o `engine.js` por um arquivo gerado. A entrega também cria `go.mod`, lint e o CI.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`)
**Dependências principais**: só biblioteca padrão; ferramentas: golangci-lint v2.16.0 + gofumpt v0.12.0; Node 26 só para gerar o arquivo de conferência
**Armazenamento**: N/A
**Testes**: `go test -race ./...`, testes em tabela; conferência com `docs/brief/reference/engine.js` por JSON commitado
**Plataforma-alvo**: servidor Linux (pacote usado pelo binário `cmd/server` a partir da entrega 2)
**Tipo de projeto**: web (backend Go + SPA), nesta entrega só o pacote Go
**Metas de performance**: 100 mil mãos aleatórias no teste em poucos segundos (sem `-race`); sem meta de produção
**Restrições**: `internal/poker` sem rede, banco, relógio, log, acaso ou `os`; fichas `int64`; nenhuma carta em erro
**Escala/escopo**: 1 pacote, ~11 tipos públicos, 2 a 9 jogadores por mão

## Verificação da Constituição

*Gate obrigatório: rodado antes da Fase 0 e novamente após a Fase 1. Consulte `.specify/memory/constitution.md`.*

- [x] Idioma do código: inglês — tipos, arquivos, erros e campos do JSON em inglês; docs do fluxo em português.
- [x] Dúvidas com opções + texto livre — a decisão da conferência foi perguntada com `AskUserQuestion`.
- [x] 1. O servidor decide — o motor calcula ações permitidas, limites, potes e vencedor; o nome da mão sai estruturado e o front só traduz o texto (R6).
- [x] 2. Carta escondida não trafega — `View(seat)` filtra cartas; erros sem carta; teste de vazamento em todas as fases.
- [x] 3. Fichas se conservam — `int64`; invariantes checados em 100 mil mãos; conferência com `engine.js`.
- [x] 4. O motor é puro — baralho por parâmetro; `purity_test.go` falha com imports proibidos (R8).
- [x] 5. Ficha não tem valor real — nada de dinheiro no escopo.
- [x] 6. O jogo vem antes da animação — sem tela; o motor entrega estado final pronto para a tela chegar nele.
- [x] Restrições adicionais — motor aceita 2 a 9; nenhuma dependência nova de execução.
- [x] Fluxo de desenvolvimento — teste antes do código em `internal/poker` e na visão; testes com `-race`; sem migration.

## Estrutura do Projeto

### Documentos desta feature (`specs/001-poker-engine/`)

```
specs/001-poker-engine/
├── spec.md
├── plan.md              # este arquivo
├── research.md          # saída da Fase 0
├── data-model.md        # saída da Fase 1
├── quickstart.md        # saída da Fase 1
├── contracts/
│   └── poker-api.md     # API Go do pacote e formato do oráculo
└── tasks.md             # saída da Fase 2 (gerado pelo /tasks, não pelo /plan)
```

### Código-fonte (raiz do repositório)

```
go.mod                              # module github.com/mathsant/pokerbagres-web, go 1.27, toolchain go1.27.5
.golangci.yml                       # golangci-lint v2 + gofumpt
.github/workflows/ci.yml            # go test -race ./... e golangci-lint em push/PR
internal/poker/
├── card/
│   ├── card.go                     # Card, Rank, Suit, Deck, NewOrderedDeck, Parse, String
│   └── card_test.go
├── eval/
│   ├── eval.go                     # Evaluate, Compare, HandRank, Category (importa só card)
│   └── eval_test.go
├── doc.go                          # escopo e regra de pureza
├── hand.go                         # HandConfig, NewHand, Hand, Street, distribuição e blinds
├── action.go                       # Action, ActionType, LegalActions, erros, Apply, Legal
├── round.go                        # fechar rodada, uncalled bet, abrir cartas, run-out
├── pot.go                          # potes por nível, acerto, fichas ímpares
├── view.go                         # PlayerView, filtro de cartas
├── result.go                       # HandResult, Award, Refund, Shown
├── *_test.go                       # ao lado de cada arquivo (em tabela)
├── examples_test.go                # cenários 1 a 6 do brief
├── conservation_test.go            # 100 mil mãos aleatórias
├── view_test.go                    # vazamento em todas as fases
├── replay_test.go                  # mesma mão duas vezes
├── purity_test.go                  # imports proibidos em poker, card e eval
├── reference_test.go               # 1.000 mãos do oráculo
└── testdata/
    ├── gen_reference_hands.js      # gera o oráculo a partir de docs/brief/reference/engine.js
    └── reference_hands.json        # oráculo commitado
```

Caminhos seguem `.specify/memory/architecture.md` ("Motor de poker" → `internal/poker/`, testes ao lado, `conservation_test.go`). Cartas e avaliador ficam em subpacotes `card` e `eval` (R11, decisão do usuário depois da implementação). `go.mod`, `.golangci.yml` e o workflow ficam na raiz, como a arquitetura lista.

## Fase 0: Pesquisa

Concluída em [research.md](./research.md). Nenhum `[NEEDS CLARIFICATION]` no Contexto Técnico. Decisões:

- R1 a visão por lugar é montada no motor; `internal/table` embrulha na entrega 2.
- R2 `*Hand` mutável com validação antes de mudar; avança sozinho entre rodadas.
- R3 baralho consumido do índice 0, na ordem do poker ao vivo.
- R4 `bet`/`raise` com valor total na rodada; pilha inteira vira `all_in`.
- R5 erros sentinela com `errors.Is`, sem carta.
- R6 nome da mão estruturado; texto pt-BR no front.
- R7 aposta não paga devolvida ao fechar a rodada; potes por nível.
- R8 pureza testada por imports diretos com `go/parser`.
- R9 oráculo JSON gerado uma vez do `engine.js` (decisão do usuário).
- R10 CI com `go test -race` e `golangci-lint`.
- R11 cartas e avaliador em subpacotes `internal/poker/card` e `internal/poker/eval` (decisão do usuário).

## Fase 1: Design & Contratos

Concluída:

1. [data-model.md](./data-model.md): `Card`, `Deck`, `HandConfig`, `Hand`, `Action`, `ActionRecord`, `LegalActions`, `Pot`, `HandRank`, `HandResult`, `PlayerView`, transições de `Street` e invariantes.
2. [contracts/poker-api.md](./contracts/poker-api.md): funções públicas, erros, garantias e formato de `reference_hands.json`.
3. Cenários → testes: cenários 1–6 em `examples_test.go`; 7–11 em `apply_test.go`/`pot_test.go`; 12 em `apply_test.go` (um subteste por erro); 13 em `view_test.go`; 14 em `replay_test.go`; casos de borda em tabela nos testes de cada arquivo.
4. [quickstart.md](./quickstart.md): comandos e conferência manual do DoD.
5. Telas: N/A (sem interface). `design/screens/table.md` conferido contra a `PlayerView` em research.md.
6. `update-agent-context.sh` rodado.

## Fase 2: Abordagem de Planejamento de Tarefas

*Esta seção descreve o que o comando `/tasks` fará — NÃO execute isso agora, e NÃO gere `tasks.md` aqui.*

**Estratégia de geração de tarefas**:
- Setup: `go.mod`, `.golangci.yml`, `.github/workflows/ci.yml`, `doc.go` e `purity_test.go` (primeiro teste, já protege o pacote).
- Por área do contrato, sempre teste antes do código: cartas → avaliação (tabela por categoria e desempate, roda A-5, naipe) → início da mão e blinds → ações e `Legal` → rodadas e run-out → potes e acerto → visão → resultado.
- Testes transversais depois do motor completo: exemplos do brief, conservação, repetição, vazamento em todas as fases.
- Oráculo: gerador Node, JSON e `reference_test.go`.
- Fechamento: atualizar "Comandos úteis" do `CLAUDE.md`, status no `docs/roadmap.md`, conferir DoD.

**Estratégia de ordenação**:
- Ordem TDD: cada teste antes do código que o satisfaz.
- Dependência: `card` → `evaluate` → `hand` → `action`/`round` → `pot` → `view`/`result` → transversais.
- `[P]` para `evaluate` (independente da mão), CI/lint e gerador do oráculo.

## Rastreio de Complexidade

Nenhuma violação da constituição.

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/` (ou N/A)
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
