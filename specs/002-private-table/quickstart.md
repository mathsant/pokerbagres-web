# Quickstart: Mesa privada por link

Passos para validar a entrega à mão. Os testes automáticos estão no fim.

## Subir localmente

```bash
docker compose up -d db                          # postgres:18.7 em localhost:5432
cp .env.example .env                             # DATABASE_URL, GUEST_COOKIE_SECRET, ADDR=:8080
go run ./cmd/server                              # aplica as migrations e sobe em :8080
pnpm --dir web install && pnpm --dir web dev     # Vite em :5173, proxy de /api e /ws para :8080
```

Para testar no celular na mesma rede, abra `http://<ip-do-computador>:5173`. Com o binário de produção (`pnpm --dir web build && go build ./cmd/server`), tudo fica em `:8080`.

Valores curtos para testar tempo à mão: `TURN_TIME=5s RESERVE_TIME=5s IDLE_CLOSE=1m go run ./cmd/server`.

## Roteiro manual

1. **Criar**: no Início, toque em "Criar mesa", preencha nome, blinds 25/50 e 3 lugares, e toque em "Criar mesa". Aparece o link `/m/XXXXXXXX`. "Copiar link" vira "Copiado".
2. **Criadora senta**: toque em "Ir para a mesa", escolha o apelido "Ana" e toque em "Sentar na mesa". A mesa mostra "Esperando jogadores" e dois "Lugar vago". Tocar num lugar vago copia o convite.
3. **Convidado**: numa janela anônima (ou no celular), abra o link e tente o apelido "ANA" (deve ser recusado) e depois "Bia". A mão começa sozinha, cada um com 5.000.
4. **Mesa cheia**: com um terceiro navegador, sente "Caio". Num quarto navegador, o link mostra "Mesa cheia".
5. **Jogar**: jogue algumas mãos. O dealer gira, e depois do showdown o resultado fica 3 s e a próxima mão começa sozinha. Os botões batem com as ações permitidas.
6. **Ação repetida**: abra a mesa de "Bia" em duas abas e aja numa delas. A outra recebe o estado novo, e uma ação com o estado antigo é recusada sem mudar nada.
7. **Tempo**: deixe o relógio de "Caio" acabar. Ele passa ou desiste. Repita na mão seguinte, e na terceira ele aparece "De fora", sem cartas e sem pagar blinds. "Voltar ao jogo" o traz na próxima mão.
8. **Reconexão**: no celular, ative o modo avião no meio da sua vez e desative antes de o tempo acabar. A mesa volta igual, com o tempo restante. Feche a aba e abra o link de novo: você volta ao mesmo lugar.
9. **Novo stack e placar**: jogue até alguém zerar. Ele vê o botão de novo stack e toca nele. Abra "Placar": a pessoa aparece com 2 stacks, e a soma dos saldos é 0.
10. **Sair e voltar**: "Bia" toca em "Sair da mesa" no meio de uma mão. Ela desiste na vez, e o lugar vaga ao fim da mão. "Bia" continua no placar. Ao abrir o link de novo, senta com novo stack na mesma linha do placar.
11. **Remover**: "Ana" (criadora) toca na placa de "Caio" e escolhe "Tirar da mesa". Ao fim da mão, "Caio" sai, e o link dele mostra que foi removido.
12. **Queda do servidor**: no meio de uma mão, mate o processo (`Ctrl+C` ou `kill -9`) e suba de novo. Os jogadores reconectam sozinhos, a mão é anulada, as pilhas voltam ao início dela e uma nova mão começa.
13. **Fechar**: "Ana" usa "Fechar mesa" e confirma. Todos veem "Mesa fechada" com o placar final, e o link passa a mostrar "mesa fechada".
14. **Inatividade**: com `IDLE_CLOSE=1m`, crie uma mesa, sente e feche todas as abas. Depois de 1 min, o link mostra "mesa fechada".
15. **Layout**: confira a mesa em pé num celular real (390 px) e deitada no computador (1440×900) contra `design/screens/table.md`.

## Testes automáticos

```bash
go test -race ./...                                              # tudo; com TEST_DATABASE_URL roda também os de banco
TEST_DATABASE_URL=postgres://... go test -race ./internal/table   # mesa com Postgres: queda, gravação, placar
go test ./internal/table -run Conservation -v                     # muitas mãos, novos stacks e saídas: soma de fichas
go test ./internal/table ./internal/transport -run Leak -v        # vazamento de carta por mensagem, log e erro
pnpm --dir web test                                               # Vitest
pnpm --dir web exec playwright test                               # fluxo da mesa com duas abas e queda de conexão
```

## Antes da primeira noite

- [ ] O CI está verde na `main` e o deploy no ambiente de teste do Render terminou.
- [ ] Duas ou mais pessoas jogaram o roteiro acima no ambiente de teste.
- [ ] O deploy de produção foi feito do mesmo commit.
- [ ] A pergunta ao advogado sobre o ECA Digital para mesas privadas foi respondida (roadmap).
