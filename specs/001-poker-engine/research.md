# Pesquisa: Motor de poker

**Feature**: `specs/001-poker-engine` | **Data**: 2026-12-22

A stack vem de `.specify/memory/architecture.md`. Esta entrega não adiciona nenhuma dependência de execução: o motor usa só a biblioteca padrão do Go.

## R1. Onde fica a visão por jogador

- **Decisão**: `internal/poker` monta a `PlayerView` (cartas filtradas por lugar, ações permitidas, nome da mão, histórico). Na entrega 2, `internal/table/view.go` embrulha essa visão com o que é da mesa (nome, link, apelidos, tempo da vez) sem tocar nas cartas.
- **Justificativa**: a spec (RF-024 a RF-026) e o brief pedem que o motor monte a visão; o filtro de cartas fica no único lugar que sabe quando uma carta pode ser revelada, e é testável sem rede. A arquitetura cita `internal/table/view.go` para a visão da mesa, o que continua valendo como camada de fora.
- **Alternativas**: montar a visão só em `internal/table` (o motor exporia todas as cartas e o filtro dependeria de regras de revelação fora do motor; rejeitada).

## R2. Uma mão é um valor mutável, com validação antes de mudar

- **Decisão**: `*Hand` com métodos. `Apply` valida tudo antes de alterar qualquer campo; se falha, devolve erro e o estado fica igual. Depois de uma ação válida, o motor avança sozinho: fecha a rodada, devolve aposta não paga, abre as próximas cartas e, se ninguém mais pode apostar, abre todas até o fim.
- **Justificativa**: a goroutine da mesa (entrega 2) é a única dona do `*Hand`, então não há concorrência. Validar antes de mudar é o jeito mais simples de cumprir RF-012. Avançar sozinho evita um método a mais que o chamador poderia esquecer.
- **Alternativas**: cópia a cada ação (estilo funcional; mais alocação e mais código sem ganho, já que só há um dono); método `NextStreet` explícito como no `engine.js` (deixa estado intermediário inválido visível; rejeitada).

## R3. Ordem do baralho

- **Decisão**: o motor consome o `Deck` do índice 0 em diante: duas voltas de uma carta por jogador a partir do primeiro à esquerda do dealer, depois queima+3 (flop), queima+1 (turn), queima+1 (river).
- **Justificativa**: é a ordem do poker ao vivo e é a mais fácil de ler nos testes. O `engine.js` tira do fim (`pop`); o gerador de conferência inverte o baralho ao gravar.
- **Alternativas**: consumir do fim como o `engine.js` (testes ficam ilegíveis).

## R4. Valores das ações

- **Decisão**: `bet` e `raise` levam o **total** da aposta do jogador na rodada ("aumentar para 200"). `fold`, `check`, `call` e `all_in` não levam valor. Aposta/aumento igual à pilha inteira e `call` sem fichas suficientes são aceitos e registrados como `all_in`.
- **Justificativa**: é como se fala na mesa e como o `engine.js` e os exemplos do brief descrevem ("aumenta para 200"). Normalizar para `all_in` deixa o histórico e a visão consistentes.
- **Alternativas**: valor como incremento (confunde quem lê o exemplo 3 do brief).

## R5. Erros

- **Decisão**: erros sentinela exportados (`ErrNotYourTurn`, `ErrActionNotAllowed`, `ErrAmountTooLow`, `ErrAmountTooHigh`, `ErrHandFinished`, `ErrInvalidSeat`, e os de início de mão), checados com `errors.Is`. Mensagens em inglês, sem nenhuma carta.
- **Justificativa**: padrão da arquitetura; o motivo fica identificável por tipo (RF-012), a entrega 2 traduz para pt-BR, e nada de carta vaza em erro (princípio 2).
- **Alternativas**: tipo `ActionError{Reason}` (mais código sem necessidade agora).

## R6. Nome da mão

- **Decisão**: o motor devolve o nome estruturado: categoria (`two_pair`) e os valores que a definem (rei, sete), além das 5 cartas. O texto em pt-BR ("dois pares, reis e setes") é montado no front a partir disso, na entrega 2.
- **Justificativa**: o código é em inglês e os textos de interface em pt-BR; transformar dados prontos em frase não é regra de poker. O cenário 4 da spec é testado sobre a estrutura.
- **Alternativas**: frase pt-BR pronta no Go (mistura texto de interface no motor puro).

## R7. Uncalled bet e potes

- **Decisão**: a parte não paga da maior aposta volta no fechamento de cada rodada (e no fim da mão, se todos desistiram). Os potes são calculados por níveis das contribuições totais dos jogadores ainda na mão; a contribuição de quem desistiu entra até cada nível.
- **Justificativa**: RF-017/RF-018; mesmo resultado final do `engine.js`, mas a pilha e o pote ficam corretos já durante a mão, que a visão mostra.

## R8. Prova de pureza

- **Decisão**: um teste em `internal/poker` lê os arquivos não-teste do pacote com `go/parser` e falha se algum importar `net`, `net/...`, `database/...`, `time`, `log`, `log/...`, `math/rand`, `math/rand/v2`, `crypto/rand`, `os` ou qualquer pacote do próprio módulo.
- **Justificativa**: imports diretos são o que o código do motor controla; checar transitivos proibiria `fmt`/`errors`. Roda no `go test`, sem ferramenta extra.
- **Alternativas**: regra `depguard` do golangci-lint (também útil, mas o teste é exigido pelo roadmap e funciona sem lint).

## R9. Conferência com `engine.js` (decisão do usuário)

- **Decisão**: script Node `internal/poker/testdata/gen_reference_hands.js` joga 1.000 mãos aleatórias no `engine.js` (2 a 9 jogadores, pilhas variadas, blinds 25/50) e grava `internal/poker/testdata/reference_hands.json` com: pilhas por lugar, dealer, blinds, baralho já na ordem do motor Go, ações no vocabulário do Go (R4) e pilhas finais esperadas. O JSON é commitado; `reference_test.go` repete as mãos e compara pilhas finais e valores de pote.
- **Justificativa**: o CI e quem roda `go test` não precisam de Node. Gerar de novo é um comando, documentado no `quickstart.md`.
- **Alternativas**: o teste Go chamar o Node a cada execução (rejeitada pelo usuário: CI mais pesado e lento).
- **Nota**: o `engine.js` é só oráculo; nada é portado dele.

## R10. CI e lint

- **Decisão**: `.github/workflows/ci.yml` com um job: `actions/setup-go` lendo `go.mod`, `go test -race ./...` e `golangci-lint` v2.16.0 (com `gofumpt` v0.12.0 como formatter em `.golangci.yml`).
- **Justificativa**: é o que o roadmap pede para a entrega 1. Ferramentas de desenvolvimento, não dependências do binário.

## R11. Subpacotes `card` e `eval` (decisão do usuário, depois da implementação)

- **Decisão**: `internal/poker/card` (cartas, baralho, `Parse`) e `internal/poker/eval` (`Evaluate`, `Compare`, `HandRank`, `Category`, importando só `card`). `internal/poker` importa os dois e mantém mão, apostas, potes, visão e resultado. Nomes sem repetir o pacote: `card.Parse`, `card.ErrInvalid`, `eval.Compare`.
- **Justificativa**: o avaliador não depende do estado da mão, e a fronteira deixa isso explícito; os bots (entrega 3) podem usar `eval` sem o resto do motor. O `purity_test.go` passou a checar os três pacotes e só aceita imports entre eles.
- **Alternativas**: manter um pacote só (recomendação inicial: ~1.000 linhas cabem num pacote); módulos Go separados com `go.work` (rejeitada: um binário só, sem versionamento independente).

## Telas

A feature não tem interface. `design/screens/table.md`, seção "Dados exibidos", foi usado só para conferir que a `PlayerView` cobre o que vem do motor: pilha, se está na mão, all-in, última ação, dealer, cartas comunitárias, pote, apostas da rodada, próprias cartas e nome da mão, cartas dos outros no showdown, vencedor/valor/mão, últimas ações. Ficam para a entrega 2 (não são do motor): nome da mesa, blinds como configuração da mesa, link, apelido, se é bot e tempo da vez. Nenhuma divergência design↔spec.
