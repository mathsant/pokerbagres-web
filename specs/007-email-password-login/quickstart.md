# Quickstart: Cadastro e login com e-mail e senha

## Subir com Google e e-mail simulados

```bash
docker compose up -d db
go run ./web/e2e/fakegoogle          # 127.0.0.1:8091
go run ./web/e2e/fakemail            # SMTP em 127.0.0.1:8093, mensagens em http://127.0.0.1:8092
ACCOUNTS=true OIDC_ISSUER=http://127.0.0.1:8091 GOOGLE_CLIENT_ID=fake GOOGLE_CLIENT_SECRET=fake \
  GOOGLE_REDIRECT_URL=http://localhost:5173/api/auth/google/callback \
  PASSWORD_LOGIN=true SMTP_ADDR=127.0.0.1:8093 MAIL_FROM='PokerBagres <no-reply@localhost>' \
  EMAIL_CODE_INTERVAL=5s LOGIN_LOCK=1m go run ./cmd/server
pnpm --dir web dev                   # http://localhost:5173
```

O Google simulado usa `<pessoa>@example.com`.

## Roteiro 1: cadastro

1. Em "Entrar" → "Criar conta", use `ana@example.com` e `12345678`: recusada. Com uma senha boa, a tela pede o código.
2. Recarregue: continua no código. Digite um errado, depois o de http://127.0.0.1:8092.
3. Escolha o apelido: 15.000 fichas.
4. Saia e entre com `ANA@example.com`: a mesma conta.
5. Entre pelo Google como `ana`: a mesma conta. Na Carteira, os dois modos aparecem.

## Roteiro 2: Google primeiro

1. Entre com o Google como `bia` e crie a conta. Na Carteira, crie uma senha com o código.
2. Saia e entre com `bia@example.com` e a senha: mesmo saldo.

## Roteiro 3: esquecer e errar

1. Erre a senha 5 vezes: bloqueio, com o tempo. "Esqueci minha senha" funciona e encerra o bloqueio.
2. Peça um código para um e-mail sem conta: mesma tela, e nenhuma mensagem chega.
3. Com a conta aberta em dois navegadores, troque a senha num deles: o outro sai.

## Só e-mail e senha, sem Google

Suba sem `GOOGLE_CLIENT_ID` e sem `GOOGLE_CLIENT_SECRET`: nenhuma tela mostra o Google, e `GET /api/auth/google` responde 403. Com só um dos dois, o servidor não sobe. Para voltar com o Google, preencha os três valores: quem já tem conta com o mesmo e-mail entra nela.

## Sem confirmação por e-mail

Suba com `EMAIL_CONFIRMATION=false`: não precisa de `SMTP_ADDR` nem de `MAIL_FROM`. O cadastro vai direto da senha para o apelido, um e-mail que já tem conta é recusado (o que revela que ela existe) e não há "Esqueci minha senha".

A conta nasce com `accounts.email_verified = false`, porque ninguém provou ser dono do e-mail. Para voltar com a confirmação, configure o serviço de e-mail e tire a variável. As contas continuam entrando com a senha; "Esqueci minha senha" prova o e-mail e encerra as outras sessões. O Google só entra numa conta depois dessa prova.

## Roteiro 4: desligar

Suba sem `PASSWORD_LOGIN`: só o Google aparece, e quem estava com a conta aberta continua.

## Automático

```bash
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./...
pnpm --dir web test && pnpm --dir web e2e
```

## Antes de ligar em produção

> Ligado no `render.yaml` em 2026-12-24 sem cumprir esta lista, por decisão registrada em `docs/deploy.md`. Os itens abertos continuam valendo como pendência.

- [ ] Tudo de `specs/006-accounts-wallet/quickstart.md`, com a senha e o serviço de e-mail na consulta ao advogado.
- [ ] Serviço de e-mail escolhido, com o domínio verificado (SPF e DKIM), e as credenciais só nas variáveis do Render. No plano gratuito do Render, use a porta 2525 ou 2587 do serviço: as 25, 465 e 587 são bloqueadas.
- [ ] Um código recebido numa caixa de entrada real, fora do spam.
- [ ] `/privacy` conferido, com o nome do serviço de e-mail e o contato preenchidos.
- [ ] `CLIENT_IP_HEADER` conferido: sem ele, todos contam como um endereço só, e o limite de 5 contas vale para o site inteiro.
