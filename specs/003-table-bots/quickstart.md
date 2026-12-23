# Quickstart: Bots

Como validar a entrega 3 à mão. Subir o ambiente é igual à entrega 2 (`specs/002-private-table/quickstart.md`).

## Subir

```bash
docker compose up -d db
go run ./cmd/server                 # aplica a migration 00002 ao subir
pnpm --dir web dev                  # http://localhost:5173
```

Para não esperar de 1 a 4 s em cada ação de bot, suba o servidor com `BOT_THINK_MIN=200ms BOT_THINK_MAX=400ms`.

## Roteiro manual

Use duas janelas: uma normal (criadora) e uma anônima (amigo).

1. **Criar com bots**: em "Criar mesa", escolha 6 lugares. Em "Bots para completar", suba até 4 e confira que o máximo é 5. Com 0 bots, "Nível dos bots" some. Escolha "Médio". A prévia mostra 4 lugares com a legenda "bot". Crie a mesa.
2. **Jogar contra bots**: vá para a mesa e sente como "Matheus". A mão começa sozinha. Cada placa de bot tem o selo "bot", e as ações dos bots aparecem entre 1 e 4 s.
3. **Selo e rótulo**: no leitor de tela (ou inspecionando), a placa do bot diz "Dourado, bot nível médio, 5.000 fichas…".
4. **Amigo entra**: na janela anônima, abra o link. A lista mostra os bots com o selo. Sente como "Bia", no lugar vago. Bia vê "Lugar vago" (não "Adicionar bot") e, ao tocar na placa de um bot, nada abre.
5. **Mesa cheia**: em mais uma janela anônima, abra o link. A tela deixa sentar e avisa que é na próxima mão. Sente como "Caio": a mesa aparece com "Você entra na próxima mão". O último bot que entrou mostra "Sai após a mão". No fim da mão, Caio está no lugar dele.
6. **Mudar o nível**: como criadora, toque num bot e escolha "Difícil" no meio da mão. A placa só passa a "nível difícil" na mão seguinte.
7. **Remover e manter**: toque num bot que está na mão e escolha "Remover da mesa". Aparece "Sai após a mão", e ele continua jogando. Toque de novo e escolha "Manter na mesa": a etiqueta some. Remova de novo e espere o fim da mão: o lugar vaga e a criadora vê "Adicionar bot" nele.
8. **Adicionar no meio da mão**: no lugar vago, "Adicionar bot", nível "Fácil". Ele aparece com "Entra na próxima" e só recebe cartas na mão seguinte.
9. **Bot zerado**: jogue até um bot perder tudo (ou use `BOT_STACK_BB=2`). Na mão seguinte ele está de volta com 100 BB, e o "Placar" mostra 2 stacks para ele.
10. **Placar**: abra "Placar". Cada bot que jogou tem a sua linha, com o selo "bot", e a soma dos saldos é zero.
11. **Pausa**: deixe todas as pessoas "de fora" (ou saiam). Ao fim da mão, os bots param de jogar. Quando a criadora toca em "Voltar ao jogo", a mão recomeça. Numa mesa com só a criadora e nenhum bot, ela vê "Adicione um bot para jogar", e os outros veem "Esperando jogadores".
12. **Queda**: no meio da mão, com um bot marcado para sair e outro com troca de nível, derrube o servidor (Ctrl+C) e suba de novo. A mão foi anulada, o bot marcado saiu e o outro já está no nível novo.

## Testes automáticos

```bash
go test -race ./internal/bot ./internal/table ./internal/transport
BOT_SIM=full go test ./internal/bot -run Sim -v      # 100 mil mãos e ranking entre níveis (sem -race)
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./internal/table -run Crash
pnpm --dir web test
pnpm --dir web e2e                                   # inclui web/e2e/table-bots.spec.ts
```
