# Tarefas: Cadastro e login com e-mail e senha

**Entrada**: `plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md` de `specs/007-email-password-login/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si).

- **TDD**: toda tarefa "Teste" vem antes do código que a satisfaz.
- **Prazos**: relógio injetado, sem esperar de verdade. **Banco**: Postgres real, com `internal/dbtest`.
- **Sem regressão**: `internal/poker`, `internal/bot`, `internal/table` e `internal/wallet` não mudam. Teste antigo só muda onde a spec muda (campos novos de `account`, texto de entrada).
- **Visual**: `design/components.md` e os tokens de `web/src/shared/styles/tokens.css`. Nenhum token novo.

## Fase 1: Banco

Marco: uma conta pode existir com Google, com senha ou com os dois.

- [x] T001 Teste em `db/migrations/migrations_test.go`: `email_key` preenchido nas contas que existem; conta aberta sem nenhum modo de entrar recusada; e-mail repetido recusado; conta apagada sem nenhum dado; Down com conta só de senha.
- [x] T002 `db/migrations/00005_add_password_login.sql` conforme `data-model.md` (depende de T001).
- [x] T003 Consultas em `db/queries/accounts.sql` e `db/queries/email_flows.sql`, e regerar `internal/db/` (depende de T002).

## Fase 2: Senha, limites e e-mail

Marco: as três peças funcionam sozinhas, sem conta.

- [x] T004 [P] Teste em `internal/account/password_test.go`: tamanho em caracteres, lista, igual ao e-mail; hash certo, errado e corrompido; senhas longas e com acento.
- [x] T005 `internal/account/password.go` e `internal/account/common_passwords.txt`; `golang.org/x/crypto` no `go.mod` (depende de T004).
- [x] T006 [P] Teste em `internal/account/limits_test.go`: janela, intervalo mínimo, devolução; bloqueio no 5º erro, também com 50 tentativas simultâneas; fim do bloqueio; limpeza das chaves velhas.
- [x] T007 `internal/account/limits.go` (depende de T006).
- [x] T008 [P] SMTP simulado em `internal/mail/mailtest/mailtest.go`, e teste em `internal/mail/smtp_test.go`: assunto e texto com acento; recusa sem TLS; TLS com senha; erro sem o endereço; prazo.
- [x] T009 `internal/mail/smtp.go` (depende de T008).

## Fase 3: Conta com e-mail e senha

Marco: todas as regras da spec valem no servidor, ainda sem rota.

- [x] T010 Teste em `internal/account/google_test.go` e `internal/account/service_test.go`: Google não verificado não cria nem liga; Google liga a conta de mesmo e-mail; segundo Google recusado; apagar remove senha e fluxos (depende de T003).
- [x] T011 `internal/account/google.go`, `service.go` e `session.go` (depende de T010).
- [x] T012 Teste em `internal/account/email_login_test.go`: cadastro só vira conta com código e apelido; código errado, vencido, usado, substituído e com 5 erros; reenvio; limites; ligar à conta do Google sem novas fichas; simultâneos; entrar; bloqueio, Google e redefinição durante ele; redefinir, criar e trocar a senha; sessões encerradas; limpeza (depende de T005, T007, T011).
- [x] T013 `internal/account/email_login.go` (depende de T012).

## Fase 4: HTTP

Marco: `contracts/http-api.md` inteiro funciona.

- [x] T014 Tipos em `internal/transport/message.go` e `web/src/generated/messages.ts` regerado (depende de T011).
- [x] T015 Teste em `internal/transport/http_password_test.go`: cada rota e erro do contrato; cookies; respostas iguais com e sem conta; WebSocket encerrado na troca; desligado; e em `internal/transport/log_test.go`: senha, código e e-mail fora do log (depende de T013, T014).
- [x] T016 `internal/transport/http_password.go`, `http_auth.go`, `http_account.go`, `errors.go`, `router.go` (depende de T015).
- [x] T017 Teste em `cmd/server/config_test.go`: desligado por padrão; ligado exige SMTP; valores e limites (depende de T013).
- [x] T018 `cmd/server/config.go`, `cmd/server/main.go` com a limpeza de hora em hora, `.env.example` e comentário em `render.yaml` (depende de T009, T016, T017).

## Fase 5: Telas

Marco: dá para cadastrar, entrar e recuperar a senha no celular e no computador.

- [x] T019 Cliente em `web/src/shared/api/client.ts` e `queries.ts`; textos em `web/src/features/lobby/errors.ts`; `web/src/shared/returnTo.ts` (depende de T014).
- [x] T020 [P] `web/src/shared/components/PasswordInput.tsx`, com teste (`design/components.md#textinput`).
- [x] T021 [P] `web/src/shared/components/SignInButtons.tsx`, com teste (`design/components.md#button`) (depende de T019).
- [x] T022 Testes e páginas em `web/src/features/account/`: `LoginPage`, `RegisterPage`, `ForgotPasswordPage` e `components/CodeForm` (depende de T019, T020).
- [x] T023 `web/src/features/account/SignupPage.tsx`, `LoginNotice.tsx`, `PrivacyPage.tsx` e rotas em `web/src/app/router.tsx`, com testes (depende de T022).
- [x] T024 [P] `web/src/features/wallet/components/PasswordSettings.tsx`, com teste, em `AccountSettings.tsx` (`design/screens/wallet.md`) (depende de T020, T022).
- [x] T025 [P] Entradas em `TopBar.tsx`, `CreateTablePage.tsx`, `JoinTablePage.tsx` e `WalletPage.tsx`, com testes (`design/components.md#topbar`, `design/screens/create-table.md`, `join-table.md`, `wallet.md`) (depende de T021).

## Fase 6: Ponta a ponta e fechamento

- [x] T026 `web/e2e/fakemail/main.go` e `web/playwright.config.ts` (depende de T008, T018).
- [x] T027 `web/e2e/email-login.spec.ts`: cadastrar pelo convite, confirmar o código, sair, entrar, redefinir a senha, ligar com o Google (depende de T023, T024, T025, T026).
- [x] T028 Regressão: `go test -race ./...` com banco, `golangci-lint`, Vitest, ESLint, `tsc`, Playwright inteiro, sqlc e tygo sem diff (depende de T027).
- [x] T029 `CLAUDE.md`, `docs/roadmap.md` e `.specify/memory/architecture.md`: login também com e-mail e senha, e comandos novos (depende de T028).
- [x] T030 Conferir a Definição de Pronto em `spec.md` (depende de T028).

## Dependências

- Fase 1 antes da 3. A Fase 2 não depende da 1.
- T011 → T013 → T016 → T018 é o caminho crítico do servidor.
- O front (Fase 5) só precisa do contrato (T014), não do servidor pronto.
- A Fase 6 precisa de tudo.

## Exemplo de execução em paralelo

```
T004, T006, T008   # senha, limites e SMTP: três arquivos sem relação
T020, T021         # componentes, depois de T019
T024, T025         # carteira e entradas, depois dos componentes
```
