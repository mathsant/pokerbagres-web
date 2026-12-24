# Quickstart: Revelar as mãos no fim

## Automático

```bash
docker compose up -d db
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./...
pnpm --dir web test
pnpm --dir web e2e
```

## À mão

```bash
pnpm --dir web build
BOT_THINK_MIN=100ms BOT_THINK_MAX=200ms go run ./cmd/server
```

1. Em "Criar mesa", ligue "Revelar as mãos no fim", com 6 lugares e 5 bots. Vá para a mesa.
2. A tela de entrar avisa que as cartas abrem. Sente.
3. Desista: ninguém vê suas cartas, e você não vê as dos outros. No fim, abrem as de todos, com o nome de cada mão e "Desistiu" em quem desistiu.
4. Abra "Últimas mãos": a mão está lá, com as cartas de todos.
5. Aposte até todos desistirem: a mesa espera 7,5 s.
6. Reinicie o servidor e jogue outra mão: a opção continua ligada.
7. Crie outra mesa sem a opção: as cartas de quem desiste nunca aparecem.

Confira no celular em pé e no computador.

Sem chave de configuração: a opção vale assim que o deploy sair, desligada em toda mesa que não a escolher.
