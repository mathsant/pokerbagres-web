# Plano de Implementação: Cadastro e login com e-mail e senha

**Branch**: `feat/email-password-login` | **Data**: 2026-12-23 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/007-email-password-login/spec.md`

## Resumo

Um segundo modo de entrar na mesma conta da entrega 6: e-mail e senha, com o e-mail confirmado por um código antes de a conta existir. Desligado por padrão.

Abordagem:

- **Mesma conta, mesma sessão.** A senha é uma coluna de `accounts`. Carteira, mesas e WebSocket não mudam.
- **Um fluxo só para os três códigos.** Cadastro, senha esquecida e criação de senha usam a mesma tabela e as mesmas rotas de confirmar e reenviar.
- **Respostas iguais.** Nada diz se um e-mail tem conta antes do código certo.
- **Limites em memória.** Um processo só, e nenhum endereço de rede no disco.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, go-oidc v3.22.0, golang.org/x/oauth2 v0.38.0, golang.org/x/text; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1. Nova: golang.org/x/crypto (Argon2id); e-mail por `net/smtp`
**Armazenamento**: PostgreSQL 18.7, com a migration `00005_add_password_login.sql`; limites de tentativa só em memória
**Testes**: `go test -race ./...` com Postgres, relógio injetado e SMTP simulado; Vitest 5.1.2; Playwright 1.66.1 com Google e e-mail simulados
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: N/A
**Restrições**: `ACCOUNTS` e `PASSWORD_LOGIN` desligadas por padrão em todos os ambientes até a resposta do advogado; `internal/poker`, `internal/bot`, `internal/table` e `internal/wallet` intocados; um processo só; senha, código e e-mail fora de logs; textos em pt-BR
**Escala/escopo**: 1 migration, 9 rotas novas, 0 mensagens novas de WebSocket, 14 valores de configuração, 3 telas novas sem design e 4 do design alteradas

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `email_flows`, `password_hash`. Português só na tela, nos e-mails e nestes documentos.
- [x] **Dúvidas com opções + texto livre.** Feitas no `/specify`; nenhuma nova no plano.
- [x] **1. O servidor decide.** Regra de senha, código, bloqueio e limites são do servidor.
- [x] **2. Carta escondida não trafega.** Nenhuma mensagem de mesa muda.
- [x] **3. Fichas se conservam.** As boas-vindas usam o lançamento idempotente que já existe, na transação que cria a conta.
- [x] **4. O motor é puro.** `internal/poker` não muda.
- [x] **5. Ficha não tem valor real.** Nenhuma rota de fichas. O limite por rede freia várias contas.
- [x] **6. O jogo vem antes da animação.** Sem efeito.
- [x] **Restrições adicionais.** Um processo só; a dependência está justificada em `research.md`.
- [x] **Fluxo de desenvolvimento.** `-race`; migration reversível.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

### Documentos desta feature (`specs/007-email-password-login/`)

```
├── spec.md
├── plan.md              # este arquivo
├── research.md          # E1–E10, telas e divergências design × spec
├── data-model.md
├── quickstart.md        # quatro roteiros, e o que falta para ligar
├── contracts/http-api.md
└── tasks.md             # gerado pelo /tasks
```

### Código-fonte (raiz do repositório)

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
db/migrations/00005_add_password_login.sql   +
db/queries/accounts.sql                      colunas novas; email_flows.sql + (internal/db regerado)
internal/mail/smtp.go                        + envio por SMTP
internal/mail/mailtest/mailtest.go           + servidor SMTP simulado
internal/account/
├── password.go, common_passwords.txt        + regra da senha e Argon2id
├── limits.go                                + limites em memória
├── email_login.go                           + entrar, fluxos com código, trocar a senha
├── google.go, service.go, session.go        e-mail verificado, ligação por e-mail, modos de entrar
internal/transport/
├── http_password.go                         + rotas novas
├── http_auth.go, http_account.go, message.go, errors.go, router.go
cmd/server/config.go, main.go
.env.example, render.yaml (só comentário)
web/src/generated/messages.ts                regerado pelo tygo
web/src/shared/api/                          client.ts, queries.ts
web/src/shared/returnTo.ts                   + (sai de SignupPage)
web/src/shared/components/                   PasswordInput +, SignInButtons +, TopBar
web/src/features/account/                    LoginPage +, RegisterPage +, ForgotPasswordPage +, components/CodeForm +, SignupPage, LoginNotice, PrivacyPage
web/src/features/wallet/                     WalletPage, components/PasswordSettings +, AccountSettings
web/src/features/lobby/                      CreateTablePage, JoinTablePage, errors.ts
web/src/app/router.tsx                       /login, /register, /forgot-password
web/e2e/fakemail/main.go                     +
web/e2e/email-login.spec.ts                  +
```

`internal/mail/` é um pacote novo, fora da tabela de `architecture.md`: envio de e-mail não é regra de conta.

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/home.md` | `/` | `HomePage.tsx` | TopBar (alterar) |
| `design/screens/create-table.md` | `/new` | `CreateTablePage.tsx` | SignInButtons (criar) |
| `design/screens/join-table.md` | `/m/:code` | `JoinTablePage.tsx` | SignInButtons |
| `design/screens/wallet.md` | `/wallet` | `WalletPage.tsx` | SignInButtons, PasswordSettings (criar), Panel, TextInput, Button (reusar) |
| sem design | `/login`, `/register`, `/forgot-password` | `LoginPage`, `RegisterPage`, `ForgotPasswordPage` (criar) | PasswordInput, CodeForm (criar), GoogleButton, TextInput, Button (reusar) |

Fonte visual: `design/tokens.css` (cópia em `web/src/shared/styles/tokens.css`) e `design/components.md`. Nenhum token novo.

## Fase 0: Pesquisa

Feita em `research.md` (E1–E10), sem `[NEEDS CLARIFICATION]`.

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/http-api.md`, `quickstart.md`.

**Diferença da spec**: das cinco entidades, `PasswordCredential` é uma coluna, `EmailCode` e `PendingSignup` são uma tabela só, e `LoginThrottle` fica em memória. O comportamento é o mesmo.

## Fase 2: Abordagem de Planejamento de Tarefas

O `/tasks` segue esta ordem, com o teste antes do código:

1. Banco → migration nas duas direções.
2. Peças sem banco: senha, limites, SMTP.
3. Conta: ligar pelo e-mail, fluxos, entrar, trocar.
4. HTTP e tipos do tygo → contratos, respostas iguais, log sem segredos.
5. Telas → Vitest.
6. Playwright, regressão, documentação.

O contrato (Go → tygo) vem antes de qualquer tarefa de front.

## Rastreio de Complexidade

Sem violações.

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/`
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
