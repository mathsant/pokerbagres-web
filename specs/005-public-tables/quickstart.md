# Quickstart: Mesas públicas

## Subir

```bash
docker compose up -d db
PUBLIC_TABLES=true PUBLIC_ABSENCE_LIMIT=30s PUBLIC_IDLE_CLOSE=30s go run ./cmd/server
pnpm --dir web install && pnpm --dir web dev   # http://localhost:5173
```

Os tempos curtos são só para testar à mão. Use dois navegadores, ou um normal e um anônimo: cada um é uma pessoa.

## Roteiro 1: ligada

1. **A** cria uma mesa de 3 lugares, "Qualquer pessoa", com 2 bots. Antes de A sentar, ela não aparece no Início de **B**.
2. A senta. Em até 5 s, B vê a mesa com 1 pessoa, 2 bots e "Sentar", também com o filtro ligado.
3. B toca em "Sentar". O texto não diz que alguém o chamou. Um apelido bloqueado é recusado sem repetir a palavra.
4. B senta no lugar de um bot, e os dois jogam uma mão.
5. Uma terceira pessoa senta: a mesa aparece como "Cheia" e some com o filtro.
6. A não vê "Remover" nas pessoas nem "Fechar mesa".
7. A sai (com três pessoas os bots já cederam o lugar; ponha um se quiser ver os controles). B, sentado há mais tempo, vê que agora cuida dos bots.
8. A tenta criar outra mesa pública com a primeira aberta: recusada. Uma privada é criada.
9. B tenta sentar em outra mesa pública: recusado, com link para a dele.
10. B fecha a aba. Passado o limite, o lugar vaga. Sem ninguém, a mesa some da lista e fecha.

## Roteiro 2: desligada

1. Com uma mesa pública aberta, pare o servidor e suba sem `PUBLIC_TABLES`.
2. O Início não tem "Mesas abertas", e "Criar mesa" mostra só "Só com o link", sem "Qualquer pessoa".
3. O link da mesa pública mostra que ela fechou, com o placar final.
4. `curl -i localhost:8080/api/tables` responde 403.
5. Uma mesa privada funciona do começo ao fim.

## Automático

```bash
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./...
pnpm --dir web test && pnpm --dir web e2e
```

## Antes de ligar em produção

> Ligado no `render.yaml` em 2026-12-24 sem cumprir esta lista, por decisão registrada em `docs/deploy.md`. Os itens abertos continuam valendo como pendência.

- [ ] Resposta do advogado sobre o ECA Digital registrada em `docs/`.
- [ ] No Render, um pedido com `True-Client-IP` forjado não muda o endereço visto pelo servidor. Conferir criando mesas até o limite, com valores forjados diferentes: a sexta deve ser recusada. Isso exige ligar as mesas públicas no ambiente de teste por um momento, ou com o acesso restrito.
