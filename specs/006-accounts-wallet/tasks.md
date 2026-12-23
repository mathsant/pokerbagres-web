# Tarefas: Conta, carteira e recarga

**Entrada**: `plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md` de `specs/006-accounts-wallet/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si).

- **TDD**: toda tarefa "Teste" é escrita, e falha, antes do código que a satisfaz.
- **Prazos no Go**: relógio injetado ou `testing/synctest`, sem esperar de verdade. **Livro da carteira**: sempre no Postgres real, com `internal/dbtest`.
- **Mesa comum**: nenhum teste das entregas 2 a 5 muda de resultado esperado. Se um precisar mudar, pare e avalie. `internal/poker` e `internal/bot` não mudam.
- **Visual**: os arquivos de `design/` citados e os tokens de `web/src/shared/styles/tokens.css`. Nenhum token novo.

## Fase 1: Livro da carteira

Marco: o banco guarda fichas que não se perdem nem se repetem. Nada muda para quem usa.

- [x] T001 Teste em `db/migrations/migrations_test.go`: Up mantém as mesas como `table`; `CHECK` de conta apagada; gatilho recusa `UPDATE` e `DELETE` em `wallet_entries`; saldo negativo e segundo lugar da mesma conta recusados; Down fecha as mesas `wallet` e volta ao esquema anterior.
- [x] T002 Criar `db/migrations/00004_add_accounts_wallet.sql` conforme `data-model.md` (depende de T001).
- [x] T003 Consultas em `db/queries/accounts.sql`, `db/queries/wallet.sql` e `db/queries/tables.sql` (`UPSERT` que preserva `anonymized`), e regerar `internal/db/` com o sqlc (depende de T002).
- [x] T004 Teste em `internal/wallet/ledger_test.go`: saldo é o último `balance_after` e a soma; chave repetida não lança nem confere saldo; sem saldo não grava nada; 50 débitos simultâneos nunca passam do saldo; lotes com as mesmas contas em ordens diferentes não travam; conta apagada recusada (depende de T003).
- [x] T005 `AccountID`, `Entry` e `Post` em `internal/wallet/ledger.go` (depende de T004).
- [x] T006 Teste em `internal/wallet/service_test.go`: primeira recarga só 4 h depois da criação; um segundo antes recusa; três dias dão uma só; coletas simultâneas geram um lançamento; páginas de movimentos; "em jogo" (depende de T005).
- [x] T007 `Get`, `Entries` e `CollectRefill`, com relógio injetado, em `internal/wallet/service.go` (depende de T006).

## Fase 2: Conta e sessão

Marco: uma pessoa entra com o Google, cria a conta com 15.000 fichas, sai e a apaga, ainda sem tela.

- [x] T008 [P] Emissor simulado em `internal/account/googletest/googletest.go`, com teste em `googletest_test.go` que faz o fluxo completo com o go-oidc por `http`. Adiciona `go-oidc` e `oauth2` ao `go.mod`. Se `http` não for aceito, seguir a alternativa de W14.
- [x] T009 [P] Teste em `internal/account/signed_test.go`: ida e volta, assinatura errada, prazo vencido, e valor de um uso (login, cadastro, convidado) recusado em outro.
- [x] T010 Cookies assinados de vida curta em `internal/account/signed.go` (depende de T009).
- [x] T011 Teste em `internal/account/google_test.go`: conta reconhecida pelo `sub`; `state`, `nonce`, público, emissor ou assinatura errados, token vencido e volta repetida recusados; cancelar distinto de falhar; `returnTo` externo vira `/`; Google fora do ar não impede criar o cliente (depende de T008, T010).
- [x] T012 Início e volta, com descoberta na primeira entrada, em `internal/account/google.go` (depende de T011).
- [x] T013 Teste em `internal/account/session_test.go`: só o hash no banco; prazo renovado com o uso; vencida e encerrada recusadas; sair não afeta outro aparelho (depende de T003).
- [x] T014 `Sessions` em `internal/account/session.go` (depende de T013).
- [x] T015 Teste em `internal/account/service_test.go`: criar dá 15.000 uma vez, também com pedidos simultâneos do mesmo Google; apelido repetido sem diferenciar caixa e acento, inválido e bloqueado; renomear e apagar recusados sentado; apagar remove dados, sessões e apelido no placar, zera o saldo e permite recomeçar; `slog` de uma conta não mostra e-mail nem `sub` (depende de T007, T014).
- [x] T016 `Create`, `Rename`, `Delete` e `LogValue` em `internal/account/service.go`, com a regra de apelido recebida como função (depende de T015).

## Fase 3: Mesa "Só contas"

Marco: fichas saem da carteira, são jogadas e voltam, sem erro em nenhuma queda.

- [x] T017 Teste em `internal/table/rules_test.go` e campos em `internal/table/rules.go`: `Accounts` desligado e os quatro valores da carteira, com validação.
- [x] T018 Teste em `internal/table/pgstore_test.go`: `chip_kind`, `closing`, `left_at`, `left_stack` e conta vão e voltam; `buy_in` e `cash_out` lançam na carteira na mesma transação; repetir não duplica; sem saldo não grava nada; saída com zero não lança; mesa comum nunca lança; apelido trocado ou conta apagada recusam a entrada; `anonymized` preservado (depende de T005, T017).
- [x] T019 Campos em `internal/table/store.go`, e gravação com a carteira em `internal/table/pgstore.go` e em `internal/table/tabletest/memstore.go` (depende de T018).
- [x] T020 Teste em `internal/table/wallet_test.go`: entrada de 40 a 100 big blinds, limites e valor inteiro; apelido da conta; convidado e bot recusados; sentado de novo devolve o lugar sem cobrar; novo stack só com a pilha zerada; conta em dois aparelhos no mesmo lugar (depende de T019).
- [x] T021 `Visitor` em `internal/table/visitor.go`, entrada e novo stack em `internal/table/wallet.go`, com as recusas em `internal/table/commands.go` e `internal/table/bots.go` (depende de T020).
- [x] T022 Teste em `internal/table/wallet_test.go`, com um `Store` que falha antes e depois de gravar: ninguém joga sem confirmação; a repetição confirma ou desfaz; nenhuma mão nem entrada enquanto `unsaved`; quem está `unconfirmed` não sai; a mesa volta sozinha (depende de T021).
- [x] T023 `unsaved`, `unconfirmed` e a repetição da gravação em `internal/table/wallet.go`, chamados em `internal/table/table.go` e `internal/table/lifecycle.go` (depende de T022).
- [x] T024 Teste em `internal/table/wallet_test.go`: volta em até 30 min exige a pilha da saída, acima e abaixo de 100 big blinds; livre com menos de 40, sem fichas ou depois do prazo; vale após reinício e após sair por ausência (depende de T023).
- [x] T025 Regra de volta em `internal/table/wallet.go`, com `left_at` e `left_stack` gravados em `unseat` (`internal/table/commands.go`) (depende de T024).
- [x] T026 Teste em `internal/table/wallet_test.go`: fechar e remover no meio da mão não mudam a mão nem fazem desistir; nenhuma mão nova depois do pedido; o resultado aparece antes de fechar; pilhas devolvidas a quem está desconectado; `closing` sobrevive à queda; a goroutine só termina com as saídas gravadas; a mesa comum fecha como antes (depende de T025).
- [x] T027 `requestClose` e remoção ao fim da mão em `internal/table/wallet.go`, `internal/table/commands.go` e `internal/table/lifecycle.go` (depende de T026).
- [x] T028 Teste em `internal/table/wallet_test.go`: ausência de 30 min na privada e 5 min na pública devolve a pilha; voltar zera a contagem; a mesa comum privada continua sem limite (depende de T027).
- [x] T029 Ausência também para a "Só contas" privada em `internal/table/public.go` e `internal/table/lifecycle.go` (depende de T028).
- [x] T030 Teste em `internal/table/publicindex_test.go` e `internal/table/registry_test.go`: uma mesa "Só contas" por conta, também com pedidos simultâneos, liberada só depois de gravar; checagem da outra identidade em mesa pública; `Listing.Wallet`; criação recusada com contas desligadas ou com bots; `Load` fecha as "Só contas" com contas desligadas, só as públicas com `PUBLIC_TABLES` desligada, e as que estavam `closing`; falha ao fechar impede a subida (depende de T029).
- [x] T031 Lugar único em `internal/table/publicindex.go`, e criação, `Load`, resumo com `BuyIn` e aviso de conta apagada em `internal/table/registry.go` (depende de T030).
- [x] T032 [P] Teste em `internal/table/view_test.go` e `internal/table/ledger_test.go`: `Wallet`, `Closing`, `Saving` e `Deleted`, sem carta alheia, saldo, e-mail ou id de conta em nenhuma fase (depende de T031).
- [x] T033 Campos em `internal/table/view.go` e `internal/table/ledger.go` (depende de T032).
- [x] T034 Conservação em `internal/table/wallet_conservation_test.go`, no Postgres: várias contas e mesas, milhares de passos aleatórios (mãos, entradas, saídas, recargas, remoções, fechamentos, contas apagadas) com falhas e quedas em cada gravação; as cinco invariantes de `data-model.md` valem depois de cada passo gravado (depende de T016, T033).
- [x] T035 Queda real em `internal/table/crash_test.go`: servidor derrubado no meio da mão "Só contas"; pilhas do início da mão, saldos iguais, e a saída devolve essa pilha (depende de T033).

## Fase 4: API e contrato

Marco: tudo está disponível por HTTP e WebSocket, com os tipos do front gerados.

- [x] T036 Teste em `cmd/server/config_test.go`: os 13 valores; ligado sem credenciais do Google recusado; `OIDC_ISSUER` `http` só em endereço local (depende de T017).
- [x] T037 Ler os valores em `cmd/server/config.go` e documentá-los em `.env.example` (depende de T036).
- [x] T038 Teste de contrato em `internal/transport/http_auth_test.go`: início, volta (os quatro destinos) e saída, com o Google simulado; atributos dos cookies; `403` com contas desligadas (depende de T016).
- [x] T039 Teste de contrato em `internal/transport/http_account_test.go`: `POST`, `PATCH` e `DELETE /api/account` e `GET /api/me`, com todos os códigos; pedido de outro site recusado (depende de T016).
- [x] T040 Teste de contrato em `internal/transport/http_wallet_test.go`: recarga e movimentos com páginas; sem sessão; e a lista completa de rotas do servidor comparada com a esperada, sem compra, venda, transferência ou saque (depende de T016).
- [x] T041 Teste de contrato em `internal/transport/http_tables_test.go`: `chipKind`, `buyIn` e todos os códigos novos de criar, ver e sentar; repetir depois de `503` não cobra duas vezes (depende de T031).
- [x] T042 Teste de contrato em `internal/transport/ws_test.go` e `internal/transport/message_test.go`: `rebuy` com valor, recusas novas, campos novos, `4401` ao sair da conta só na sessão encerrada, volta ao lugar em outro aparelho, e vazamento (depende de T033).
- [x] T043 DTOs em `internal/transport/message.go`, códigos em `internal/transport/errors.go` e `ChipKind` e `RejectReason` em `tygo.yaml` (depende de T038, T039, T040, T041, T042).
- [x] T044 Sessão do pedido, `Visitor` e WebSockets por sessão em `internal/transport/sessions.go` (depende de T043).
- [x] T045 [P] Handlers em `internal/transport/http_auth.go` (depende de T044).
- [x] T046 [P] Handlers em `internal/transport/http_account.go` (depende de T044).
- [x] T047 [P] Handlers em `internal/transport/http_wallet.go` (depende de T044).
- [x] T048 Identidade por tipo de ficha em `internal/transport/http_tables.go` e `internal/transport/ws.go` (depende de T044).
- [x] T049 Rotas e `http.CrossOriginProtection` em `internal/transport/router.go`, ligação de tudo em `cmd/server/main.go`, e `Host` mantido no proxy de `web/vite.config.ts` (depende de T037, T045, T046, T047, T048).
- [x] T050 Regerar `web/src/generated/messages.ts` com o tygo (depende de T043).
- [x] T051 Teste em `internal/transport/log_test.go`: entrar, falhar, jogar, sair e apagar não escrevem e-mail, `sub`, token nem saldo em log (depende de T049).

## Fase 5: Telas da conta e da carteira

Marco: a pessoa entra, vê o saldo, coleta a recarga e cuida da conta.

- [x] T052 Rotas novas em `web/src/shared/api/client.ts` e consultas `useMe`, `useWalletEntries` e ações em `web/src/shared/api/queries.ts`; `useMe` só pergunta com `accounts` ligado (depende de T050).
- [x] T053 [P] `GoogleButton`, com teste, em `web/src/shared/components/GoogleButton.tsx`: leva a página atual em `returnTo` (depende de T052).
- [x] T054 Variante conta da barra em `web/src/shared/components/TopBar.tsx` e `TopBar.module.css`, com teste em `TopBar.test.tsx`: saldo com `ChipStack` e link à Carteira; convidado com o botão do Google; nada com contas desligadas (`design/components.md#topbar`) (depende de T053).
- [x] T055 [P] `SignupPage`, com teste, em `web/src/features/account/SignupPage.tsx`: apelido, erros, cadastro vencido, link de privacidade e volta à origem (depende de T052).
- [x] T056 [P] `PrivacyPage` em `web/src/features/account/PrivacyPage.tsx`: o que é guardado, para quê, por quanto tempo e como apagar, com o contato marcado para preencher antes de ligar (depende de T050).
- [x] T057 [P] `LoginNotice`, com teste, em `web/src/features/account/LoginNotice.tsx`: entrada cancelada ou com falha, a partir de `?login=` (depende de T050).
- [x] T058 [P] `RefillPanel`, com teste, em `web/src/features/wallet/components/RefillPanel.tsx`: disponível, esperando com barra, tempo e horário local, virada sem recarregar, e relógio do aparelho errado (`design/screens/wallet.md`) (depende de T052).
- [x] T059 [P] `EntriesTable`, com teste, em `web/src/features/wallet/components/EntriesTable.tsx`: descrições em pt-BR, sinais, saldo, "Ver mais", vazio e erro (`design/screens/wallet.md`) (depende de T052).
- [x] T060 [P] `AccountSettings`, com teste, em `web/src/features/wallet/components/AccountSettings.tsx`: apelido, sair, e apagar com confirmação e recusa quando sentado, com o caminho para a mesa (depende de T052).
- [x] T061 `WalletPage`, com teste, em `web/src/features/wallet/WalletPage.tsx` e `WalletPage.module.css`: saldo, fichas em jogo, aviso de fichas fictícias, sem sessão, carregando e erro sem saldo zero falso (`design/screens/wallet.md`) (depende de T054, T058, T059, T060).
- [x] T062 Rotas `/wallet`, `/signup` e `/privacy` em `web/src/app/router.tsx`, com teste em `router.test.tsx`, e `LoginNotice` em `web/src/features/lobby/HomePage.tsx` (depende de T055, T056, T057, T061).

## Fase 6: Telas da mesa "Só contas"

Marco: criar, entrar, jogar e sair de uma mesa paga pela carteira.

- [x] T063 [P] Textos dos erros novos em `web/src/features/lobby/errors.ts` (depende de T050).
- [x] T064 [P] `BuyInField`, com teste, em `web/src/features/lobby/components/BuyInField.tsx`: mínimo, máximo e saldo do servidor, pilha de volta com o prazo, e saldo insuficiente com a próxima recarga (depende de T052).
- [x] T065 "Só contas" em `web/src/features/lobby/CreateTablePage.tsx`, com teste em `CreateTablePage.test.tsx`: segunda escolha só com mesas públicas ligadas, bots somem com o aviso, convidado vê o botão do Google (`design/screens/create-table.md`) (depende de T053, T063).
- [x] T066 `web/src/features/lobby/JoinTablePage.tsx`, com teste em `JoinTablePage.test.tsx`: valor no lugar do apelido em "Só contas", entrada com Google, apelido preenchido na mesa comum, `LoginNotice`, outra mesa e `try_again` (`design/screens/join-table.md`) (depende de T057, T063, T064).
- [x] T067 [P] Marca "Só contas" na linha de `web/src/features/lobby/components/OpenTables.tsx`, com teste em `OpenTables.test.tsx` (`design/screens/home.md`) (depende de T050).
- [x] T068 `4401` sem reconexão em `web/src/shared/api/socket.ts`, com teste em `socket.test.ts`, e em `web/src/features/table/tableStore.ts`, com teste em `tableStore.test.ts` (depende de T050).
- [x] T069 [P] Novo stack com `BuyInField` em `web/src/features/table/components/RebuyPanel.tsx`, e "Conta apagada" em `ScoreboardPanel.tsx`, com teste em `panels.test.tsx` (`design/screens/table.md`) (depende de T064).
- [x] T070 `web/src/features/table/TablePage.tsx`, com teste em `TablePage.test.tsx`: sem bots na "Só contas", avisos "fecha ao fim da mão" e "salvando", saldo buscado de novo ao sentar, repor, sair ou fechar, e mesa comum como antes (`design/screens/table.md`) (depende de T068, T069).

## Fase 7: Fechamento

- [x] T071 Emissor simulado executável em `web/e2e/fakegoogle/main.go`, ligado com `ACCOUNTS` em `web/playwright.config.ts` (depende de T049).
- [x] T072 `web/e2e/accounts-wallet.spec.ts`: duas contas entram, uma cria a mesa "Só contas", as duas sentam, jogam uma mão, saem e conferem saldo e movimentos; recarga em duas abas; convidado recusado; sair da conta e voltar ao lugar; no celular e no computador (depende de T062, T065, T066, T067, T070, T071).
- [x] T073 Rodar os três roteiros e a conferência do livro de `quickstart.md` no navegador, nas duas composições (depende de T072).
- [x] T074 [P] Comentário em `render.yaml` sobre por que `ACCOUNTS` não está lá e o que falta para ligar (depende de T049).
- [x] T075 Atualizar "Situação" e "Comandos úteis" em `CLAUDE.md` e o status em `docs/roadmap.md` (depende de T073).
- [x] T076 Rodar todas as checagens do CI (Go com `-race` e banco, golangci-lint, sqlc, tygo, ESLint, Prettier, tsc, Vitest, Playwright, imagem Docker) e conferir a Definição de Pronto em `spec.md` (depende de T034, T035, T051, T074, T075).

**Fora destas tarefas**, como condições para ligar em produção: a lista "Antes de ligar em produção" de `quickstart.md`, que inclui a resposta do advogado, o contato em `/privacy` e a entrada com uma conta Google real.

## Dependências

- Fase 1 → Fase 2 e Fase 3 → Fase 4 → Fases 5 e 6 → Fase 7.
- As fases 2 e 3 são trilhas separadas depois de T005 e se juntam em T034.
- A fase 3 é quase toda em sequência, porque escreve em `wallet.go`, `wallet_test.go` e `commands.go`.
- As fases 5 e 6 se cruzam em poucos pontos: T052, T053 e T057 vêm antes de T064 a T066.
- T050 (tipos gerados) vem antes de toda tarefa de tela.

## Exemplo de execução em paralelo

```
T008 (googletest), T009 (signed_test.go) e T001 (migrations_test.go) no começo
Trilha da conta (T013 a T016) ao lado da trilha da mesa (T018 a T033)
T045, T046 e T047 (handlers) depois de T044
T055 a T060 (páginas e painéis) depois de T052
T063, T064 e T067 (lobby) depois de T052
```
