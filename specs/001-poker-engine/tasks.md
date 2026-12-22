# Tarefas: Motor de poker

**Entrada**: `plan.md`, `data-model.md`, `contracts/poker-api.md`, `quickstart.md` de `specs/001-poker-engine/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si). Sem `[P]` = sequencial (mesma área de arquivo ou depende de outra tarefa).

Cada tarefa referencia o(s) caminho(s) de arquivo exato(s) a criar/editar. Todo arquivo `.go` fica em `internal/poker/` (ver `.specify/memory/architecture.md`). Testes em tabela, ao lado do código. Regra TDD: o teste de cada tarefa "Teste" é escrito e roda **falhando** antes da tarefa de implementação que o satisfaz.

## Fase 1: Projeto, CI e guarda de pureza

Marco: o repositório compila, o CI roda, e o pacote já nasce protegido contra imports proibidos.

- [x] T001 Criar `go.mod` com `module github.com/mathsant/pokerbagres-web`, `go 1.27` e `toolchain go1.27.5`
- [x] T002 [P] Criar `.golangci.yml` (golangci-lint v2, linters padrão + `gofumpt` v0.12.0 como formatter)
- [x] T003 [P] Criar `.github/workflows/ci.yml`: em push e pull request, `actions/setup-go` lendo `go.mod`, `go test -race ./...` e `golangci-lint` v2.16.0
- [x] T004 Criar `internal/poker/doc.go` com o comentário do pacote (escopo da mão única e regra de pureza)
- [x] T005 Teste `internal/poker/purity_test.go`: lê os arquivos não-teste do pacote com `go/parser` e falha se importarem `net`, `net/...`, `database/...`, `time`, `log`, `log/...`, `math/rand`, `math/rand/v2`, `crypto/rand`, `os` ou pacote do módulo (RF-028, R8); confirmar que falha ao adicionar `import "time"` em `doc.go` e reverter

## Fase 2: Cartas e avaliação de mãos

Marco: dado 5 a 7 cartas, o motor sabe a melhor mão e compara duas mãos. Independe da mão em andamento.

- [x] T006 Teste `internal/poker/card_test.go`: `NewOrderedDeck` tem 52 cartas distintas; `Card.String()` e o parse curto (`"Ks"`, `"Td"`) fazem ida e volta
- [x] T007 Implementar `internal/poker/card.go`: `Rank`, `Suit`, `Card`, `Deck`, `NewOrderedDeck`, `String()`
- [x] T008 Criar `internal/poker/helpers_test.go`: `mustCards("Ks 7h ...")` e `deckFor(holeCards [][]Card, board []Card)`, que monta um baralho completo na ordem de distribuição (2 voltas a partir da esquerda do dealer, queima antes de flop/turn/river) e completa com as cartas restantes
- [x] T009 Teste `internal/poker/evaluate_test.go`: tabela por categoria (`HighCard` a `StraightFlush`), cenário 4 (K♠ 7♥ + K♦ 7♣ 2♠ J♥ 4♠ → `TwoPair` [K, 7, J]), cenário 5 (A♠ 2♦ 3♠ 4♠ 5♥ K♦ K♣ → `Straight` até 5), roda A-5 em straight flush, kicker decide, dois pares com três pares disponíveis, full house com duas trincas, flush escolhe as 5 maiores, naipe não desempata (`CompareRanks` = 0), `Cards` sempre com 5 cartas que reproduzem o mesmo `HandRank`
- [x] T010 Implementar `internal/poker/evaluate.go`: `Category` (texto `snake_case`), `HandRank`, `Evaluate`, `CompareRanks` (RF-020)

## Fase 3: Início da mão

Marco: `NewHand` aceita só configurações válidas, cobra os blinds e distribui as cartas na ordem certa.

- [x] T011 Teste `internal/poker/hand_test.go`: um subteste por erro de início (`ErrPlayerCount` com 1 e 10 jogadores e com 10 lugares, `ErrInvalidDealer` em lugar vazio/fora do intervalo, `ErrInvalidBlinds` com 0 e small > big, `ErrInvalidStack` negativo, `ErrInvalidDeck` com 51 cartas e com carta repetida) (RF-002)
- [x] T012 Teste em `internal/poker/hand_test.go`: com 3+ jogadores e lugares vazios no meio, small e big são os próximos ocupados à esquerda do dealer e o primeiro a agir é o seguinte ao big (RF-003); heads-up com dealer no lugar 0 → lugar 0 paga small e age primeiro (cenário 2, parte pré-flop; RF-004); blind curto entra all-in e o valor a pagar continua o big cheio (cenário 11; RF-005); cartas próprias saem na ordem do baralho (RF-006); histórico começa com `post_small_blind` e `post_big_blind`
- [x] T013 Implementar `internal/poker/hand.go`: `HandConfig`, erros de início, `NewHand`, `Hand`, `Street`, `player`, cobrança dos blinds, distribuição, `Street()`, `Finished()`

## Fase 4: Apostas e rodadas

Marco: a mão anda de ação em ação até o river, recusando ações inválidas sem mudar nada.

- [x] T014 Teste `internal/poker/apply_test.go`: `Legal()` traz tipos, `CallAmount`, `MinTo` e `MaxTo` corretos em: sem aposta (check/bet, `MinTo` = big blind), diante de aposta (fold/call/raise, `MinTo` = aposta + último aumento), pilha menor que o call (call vira all-in), big blind com opção depois de todos pagarem (cenário 10; RF-010) (RF-008, RF-011)
- [x] T015 Teste em `internal/poker/apply_test.go`: um subteste por erro de ação — `ErrNotYourTurn` (fora da vez, lugar vazio, desistente, all-in), `ErrActionNotAllowed` (check devendo, raise sem reabertura, tipo de blind), `ErrAmountTooLow`, `ErrAmountTooHigh`, `ErrHandFinished` — e em cada um `View(s)` de todos os lugares e `Legal()` ficam idênticos aos de antes (cenário 12; RF-012)
- [x] T016 Teste em `internal/poker/apply_test.go`: blinds 25/50, A aumenta para 200, B paga, C all-in com 230 → `Legal()` de A tem só `fold` e `call` 30 (cenário 3; RF-009); all-in curto seguido de aumento completo reabre; bet/raise com a pilha inteira e call sem fichas ficam registrados como `all_in` (R4)
- [x] T017 Implementar `internal/poker/action.go`: `ActionType`, `Action`, `ActionRecord`, `LegalActions`, erros de ação, `Legal()`, `Apply()` com validação completa antes de mudar qualquer campo (RF-007 a RF-012)
- [x] T018 Teste `internal/poker/round_test.go`: rodada fecha quando todos igualaram ou estão all-in (RF-014); flop com 3 cartas, turn e river com 1, cada uma depois de uma queimada (RF-013); heads-up age por último depois do flop (cenário 2, parte pós-flop); todos desistem menos um → `Finished` na hora sem revelar cartas (cenário 7; RF-015); aposta não paga volta ao apostador no fechamento (cenário 8; RF-017); no máximo um pode apostar → cartas de quem disputa reveladas e mesa aberta até o showdown sem novas ações (cenário 9; RF-016); todos all-in nos blinds → nenhuma rodada de apostas
- [x] T019 Implementar `internal/poker/round.go`: fechamento de rodada, devolução da aposta não paga, abertura de flop/turn/river com queima, run-out com `cardsExposed`, passagem a `Showdown`; chamado ao fim de `Apply` em `internal/poker/action.go`

## Fase 5: Potes e acerto

Marco: a mão termina com potes, vencedores e pilhas finais corretos, inclusive com potes laterais e empates.

- [x] T020 Teste `internal/poker/pot_test.go`: pilhas 100/300/1.000 todos all-in, o de 100 com a melhor mão e o de 300 com a segunda → 300, 400, 700 (cenário 1); dois vencedores num pote de 101 → 51 para o primeiro à esquerda do dealer e 50 para o outro (cenário 6); três vencedores com 2 fichas sobrando; desistente contribui mas não vence em nenhum nível; empate só por naipe divide; showdown revela as cartas de todos que chegaram e nunca de quem desistiu (RF-018, RF-019, RF-021)
- [x] T021 Implementar `internal/poker/pot.go`: `Pot`, potes por nível de contribuição, distribuição com fichas ímpares a partir da esquerda do dealer
- [x] T022 Teste `internal/poker/result_test.go`: `Result()` só com `ok` depois de `Finished`; traz cada pote com valor, vencedores, valor recebido, `HandRank` com categoria e 5 cartas, `Refund`, `Shown` e `FinalStacks`; vitória por desistência sem `HandRank` e com `Shown` vazio (RF-022)
- [x] T023 Implementar `internal/poker/result.go`: `HandResult`, `PotResult`, `Award`, `Refund`, `Shown`, montagem no acerto e `Result()`

## Fase 6: Visão do jogador

Marco: cada lugar recebe só o que pode ver, com tudo o que a tela da mesa vai precisar.

- [x] T024 Teste `internal/poker/view_test.go`: em cada fase (`Preflop`, `Flop`, `Turn`, `River`, run-out de all-in, `Showdown`, `Finished` por desistência) e para cada lugar e o espectador (`-1`), nenhuma carta de outro lugar aparece fora dos casos de RF-016/RF-019 e nunca a de quem desistiu — procurando em todos os campos da visão, inclusive histórico e resultado (cenário 13; RF-025)
- [x] T025 Teste em `internal/poker/view_test.go`: a visão traz fase, dealer, blinds, mesa, cada jogador (pilha, aposta na rodada, na mão, all-in, última ação), potes e total, vez, `Legal` só para o dono da vez, `BestHand` do dono (nil se desistiu), histórico e `Result` quando `Finished` (RF-024, RF-026)
- [x] T026 Implementar `internal/poker/view.go`: `PlayerView`, `PlayerSeatView`, `View(seat)` com filtro de cartas

## Fase 7: Garantias da mão inteira

Marco: os critérios da definição de pronto que olham o motor como um todo.

- [x] T027 [P] Teste `internal/poker/examples_test.go`: os cenários 1 a 6 do brief, cada um como subteste com o nome do cenário, jogados só pela API pública (`NewHand`, `Apply`, `Legal`, `Evaluate`, `Result`)
- [x] T028 [P] Teste `internal/poker/conservation_test.go`: 100.000 mãos com semente fixa de `math/rand/v2` (só no teste), 2 a 9 jogadores em 9 lugares com vazios, pilhas de 1 a 20.000, dealer válido, ações aleatórias escolhidas de `Legal()`; falha se alguma mão passar de 500 ações, ficar com pilha negativa ou mudar a soma de fichas; checa também que `stack + totalContributed` é constante a cada ação (RF-023)
- [x] T029 [P] Teste `internal/poker/replay_test.go`: mesma mão aleatória jogada duas vezes com o mesmo baralho e as mesmas ações dá `View` de todos os lugares, `Legal` e `Result` idênticos (cenário 14; RF-027)
- [x] T030 [P] Script `internal/poker/testdata/gen_reference_hands.js`: carrega `docs/brief/reference/engine.js`, joga 1.000 mãos aleatórias (2 a 9 jogadores, pilhas variadas, blinds 25/50), grava em stdout o JSON do formato de `contracts/poker-api.md`, com baralho invertido para a ordem do Go e ações traduzidas para `bet`/`raise` com total na rodada, `call`, `check`, `fold` e `all_in` (R9)
- [x] T031 Gerar `internal/poker/testdata/reference_hands.json` com `node internal/poker/testdata/gen_reference_hands.js` e conferir que tem 1.000 mãos (depende de T030)
- [x] T032 Teste `internal/poker/reference_test.go`: lê `testdata/reference_hands.json`, joga cada mão pela API pública e compara `FinalStacks` e os valores dos potes; qualquer diferença mostra o índice da mão (depende de T031)

## Fase 8: Fechamento

Marco: definição de pronto conferida e documentação do projeto em dia.

- [x] T033 Rodar `go test -race ./...` e `golangci-lint run` localmente; corrigir o que aparecer
- [x] T034 [P] Atualizar a seção "Comandos úteis" de `CLAUDE.md` com os comandos de `quickstart.md` que já funcionam
- [ ] T035 Atualizar o status da entrega 1 em `docs/roadmap.md` para "pronta" só depois de T036
- [ ] T036 Rodar os passos de `specs/001-poker-engine/quickstart.md`, confirmar cada item da Definição de Pronto em `specs/001-poker-engine/spec.md` e o CI verde no pull request de `feat/poker-engine`

> **Nota pós-implementação (research R11):** por decisão do usuário, `card.go` virou `internal/poker/card/card.go` e `evaluate.go` virou `internal/poker/eval/eval.go` (com `card.Parse`, `card.ErrInvalid` e `eval.Compare`). Os caminhos de T006–T010 abaixo ficaram como no plano original.

## Dependências

- Fase 1 antes de tudo: T001 antes de qualquer `.go`; T004 antes de T005.
- Fase 2: T006 → T007 → T008; T009 → T010 (T009 usa `card.go` e `helpers_test.go`).
- Fase 3 depende da Fase 2: T011, T012 → T013.
- Fase 4 depende da Fase 3: T014, T015, T016 → T017 → T018 → T019. T015, T016 e T014 escrevem em `apply_test.go`, então são sequenciais.
- Fase 5 depende da Fase 4: T020 → T021 → T022 → T023 (o acerto é chamado do fim de `round.go`).
- Fase 6 depende da Fase 5 (a visão mostra resultado e cartas reveladas): T024, T025 → T026. O teste de T015 que compara `View` antes/depois passa a valer de fato depois de T026; rodar T015 de novo ao fim da fase.
- Fase 7: T027, T028, T029 dependem das Fases 2 a 6. T030 só depende do `engine.js` e pode começar na Fase 1. T030 → T031 → T032; T032 depende também das Fases 2 a 5.
- Fase 8 depende de todas: T033 → T036 → T035; T034 a qualquer momento depois de T033.

## Exemplo de execução em paralelo

```
# Fase 1, depois de T001:
Tarefa: "T002 Criar .golangci.yml"
Tarefa: "T003 Criar .github/workflows/ci.yml"
Tarefa: "T030 Script internal/poker/testdata/gen_reference_hands.js"

# Fase 7, com o motor completo:
Tarefa: "T027 Teste internal/poker/examples_test.go"
Tarefa: "T028 Teste internal/poker/conservation_test.go"
Tarefa: "T029 Teste internal/poker/replay_test.go"
```

## Notas

- `[P]` = arquivos diferentes, sem dependências entre as tarefas marcadas
- Caminhos de arquivo/pasta e identificadores nas tarefas sempre em **inglês**; a descrição da tarefa fica em português
- Verificar que cada teste falha antes de implementar o código correspondente
- `math/rand/v2` só em `_test.go`; o `purity_test.go` só olha arquivos não-teste
- Nada de portar `engine.js`: ele só gera o oráculo
- Commitar após cada tarefa concluída, pelo `/commit`
- Sem telas nesta entrega: nenhuma tarefa de UI
