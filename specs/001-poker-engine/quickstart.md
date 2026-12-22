# Quickstart: Motor de poker

Não há servidor nem tela nesta entrega. A validação é toda por teste.

## Pré-requisitos

- Go 1.27 (o `go.mod` pede `toolchain go1.27.5`; o Go baixa sozinho se a versão local for mais antiga).
- `golangci-lint` v2.16.0, para rodar o lint como o CI.
- Node 26 só para gerar de novo o arquivo de conferência.

## Rodar

```bash
go test -race ./...                          # tudo, como o CI
go test -race ./internal/poker -run Example  # exemplos do brief (cenários 1 a 6)
go test ./internal/poker -run Conservation -v    # 100 mil mãos aleatórias
go test ./internal/poker -run Reference -v       # 1.000 mãos contra engine.js
go test ./internal/poker -run 'View|Purity|Invalid|Replay' -v
golangci-lint run
```

## Gerar de novo a conferência com `engine.js`

Só quando o `engine.js` ou o formato mudar:

```bash
node internal/poker/testdata/gen_reference_hands.js > internal/poker/testdata/reference_hands.json
node docs/brief/reference/engine.test.js     # o oráculo continua passando
```

## Conferência manual dos critérios de pronto

1. Os testes dos cenários 1 a 6 aparecem com nome do cenário na saída `-v` e passam.
2. O teste de conservação informa 100.000 mãos, de 2 a 9 jogadores, sem falha.
3. O teste de vazamento percorre `Preflop`, `Flop`, `Turn`, `River`, all-in antecipado e `Finished`.
4. Há um subteste por erro de ação em `apply_test.go`.
5. `purity_test.go` passa; para ver que funciona, adicione `import "time"` em um arquivo do pacote e ele falha.
6. `Reference` passa com 1.000 mãos.
7. `Replay` passa.
8. O CI do GitHub Actions está verde no pull request da branch `feat/poker-engine`.
