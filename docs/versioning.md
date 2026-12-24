# Versões e documentação

O back-end e o front-end têm cada um a sua versão, o seu changelog e a sua documentação. Toda implementação atualiza os três do lado em que mexeu, no mesmo pull request.

| | Back-end | Front-end |
|---|---|---|
| Versão | `cmd/server/version.go` | `version` em `web/package.json` |
| Changelog | [`docs/backend/CHANGELOG.md`](backend/CHANGELOG.md) | [`docs/frontend/CHANGELOG.md`](frontend/CHANGELOG.md) |
| Documentação | [`docs/backend/`](backend/README.md) | [`docs/frontend/`](frontend/README.md) |
| Tag | `server-v1.2.3` | `web-v1.2.3` |

Os dois saem no mesmo binário e vão para o ar juntos. As versões são separadas para dizer o que mudou em cada lado, e podem ter números diferentes.

## Que número aumentar

As versões seguem o [SemVer](https://semver.org/lang/pt-BR/): `maior.menor.correção`. Ao aumentar um número, os da direita voltam a zero.

| Aumente | Quando | Exemplos no back-end | Exemplos no front-end |
|---|---|---|---|
| **Correção** (1.0.0 → 1.0.1) | Nada de novo para quem usa: conserto, desempenho, dependência, refatoração | Bug no pote dividido | Texto errado, layout quebrado |
| **Menor** (1.0.1 → 1.1.0) | Algo novo, e o que existia continua funcionando | Rota, campo ou variável nova com padrão | Página, componente ou opção nova |
| **Maior** (1.1.0 → 2.0.0) | Algo que existia deixa de funcionar como antes | Remover ou renomear rota, campo ou variável; mudar o sentido de um campo; variável nova obrigatória | Remover ou renomear uma rota, como a do convite; perder o que está guardado no navegador |

Um pull request sobe a versão uma vez, pela maior mudança que traz.

## Passo a passo

1. Faça a mudança no código.
2. Suba a versão do lado que mudou. Se mudaram os dois, suba os dois.
3. No changelog desse lado, abra uma seção no topo, com a versão e a data:

   ```markdown
   ## [1.1.0] - 2027-01-15

   ### Adicionado

   - O que a pessoa ou quem desenvolve passa a ter.
   ```

   Os títulos são os do [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/): **Adicionado**, **Alterado**, **Corrigido**, **Removido** e **Segurança**. Use só os que tiverem itens.
4. Atualize a documentação desse lado. A tabela abaixo diz onde.
5. Faça o commit e confira: `bash scripts/check-versions.sh`. Ele compara os commits do branch com `origin/main`, e não vê o que ainda não foi commitado.

| Mudou | Atualize |
|---|---|
| Rota HTTP, código de erro, cookie | [`backend/http-api.md`](backend/http-api.md) |
| Mensagem do WebSocket, motivo de recusa, código de fechamento | [`backend/websocket.md`](backend/websocket.md) |
| Migration ou consulta | [`backend/database.md`](backend/database.md) |
| Variável de ambiente | [`backend/configuration.md`](backend/configuration.md) e `.env.example` |
| Regra do jogo, da mesa, da carteira, do Sit & Go ou da liga | [`backend/domain.md`](backend/domain.md) |
| Pacote, início do servidor, log, segurança | [`backend/README.md`](backend/README.md) |
| Rota, pasta, build ou teste do front | [`frontend/README.md`](frontend/README.md) |
| Consulta, store, conexão ou `localStorage` | [`frontend/state.md`](frontend/state.md) |
| Mesa, animação, som, layout ou tema | [`frontend/table.md`](frontend/table.md) |
| Página ou componente | [`frontend/components.md`](frontend/components.md) |

## O que o CI confere

O workflow [`versions.yml`](../.github/workflows/versions.yml) roda [`scripts/check-versions.sh`](../scripts/check-versions.sh) em cada pull request. Para cada lado com código de produção alterado, ele exige:

1. uma versão maior que a do branch de destino;
2. o changelog alterado, com a seção `## [versão]`;
3. outro arquivo da documentação desse lado alterado.

Conta como código de produção:

- **Back-end**: `cmd/`, `internal/`, `db/`, `go.mod`, `go.sum` e `web/embed.go`.
- **Front-end**: `web/src/`, `web/public/`, `web/index.html`, `web/package.json`, `web/pnpm-lock.yaml` e `web/vite.config.ts`.

Testes, os pacotes que só servem a eles e os tipos gerados em `web/src/generated/` não contam.

**Quando a documentação não muda.** Um conserto pode não alterar nada do que está escrito. Nesse caso, ponha a etiqueta `docs-unchanged` no pull request: ela dispensa só o item 3. No computador, use `DOCS_UNCHANGED=true bash scripts/check-versions.sh`.

A verificação sabe que a documentação foi mexida, não se ela está certa. Isso continua sendo trabalho de quem revisa.

## Tags

Depois do merge na `main`, marque cada versão nova:

```bash
git switch main && git pull
git tag -a server-v1.1.0 -m "server 1.1.0"
git tag -a web-v1.1.0 -m "web 1.1.0"
git push origin server-v1.1.0 web-v1.1.0
```

Crie a tag só do lado que mudou.

## Que versão está no ar

O servidor escreve a sua no log ao subir:

```json
{"level":"INFO","msg":"listening","addr":":8080","version":"1.0.0"}
```

A do front é a de `web/package.json` no mesmo commit, que o Render mostra em cada deploy.
