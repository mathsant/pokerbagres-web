# Pesquisa: Cadastro e login com e-mail e senha

As decisões de produto foram tomadas no `/specify`. Aqui estão as técnicas.

## Dependência nova

| Módulo | Por quê |
|---|---|
| `golang.org/x/crypto` (só `argon2`) | A biblioteca padrão não tem Argon2id. É do time do Go. |

O envio de e-mail usa `net/smtp`, da biblioteca padrão. Nada novo no front.

### E1. Senha guardada

- **Decisão**: Argon2id com 19 MiB, 2 iterações e paralelismo 1, o mínimo do [OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), com sal de 16 bytes, no formato `$argon2id$v=19$m=…$sal$hash`. Os parâmetros ficam no texto, então podem subir depois.
- **Memória**: no máximo 4 cálculos por vez (76 MiB); os demais esperam a vez ou o fim do pedido.
- **Alternativas**: bcrypt ignora o que passa de 72 bytes, e a spec aceita 128 caracteres; PBKDF2 está na biblioteca padrão, mas resiste menos a placas de vídeo.

### E2. Senhas muito usadas

- **Decisão**: lista embutida no binário (`internal/account/common_passwords.txt`), das 10 mil mais usadas do [SecLists](https://github.com/danielmiessler/SecLists) (MIT) com 8 caracteres ou mais, e algumas em português. A comparação ignora maiúsculas.
- **Alternativa**: consultar o Have I Been Pwned. Cobre mais, mas faz o cadastro depender de um terceiro.

### E3. Envio de e-mail

- **Decisão**: SMTP, por `SMTP_ADDR`, `SMTP_USER`, `SMTP_PASSWORD` e `MAIL_FROM`. Qualquer provedor serve, e a escolha fica para a hora de ligar.
- **TLS**: direto na porta 465, `STARTTLS` obrigatório nas outras. Sem TLS, só em `localhost`.
- **Conferido**: o Render bloqueia a 25 em todos os planos, e a 465 e a 587 só no gratuito ([artigo](https://render.com/articles/can-i-send-email-over-smtp-from-render)). O `render.yaml` usa `starter`, que é pago.
- **Erros**: a resposta do servidor SMTP pode citar o endereço. Só a etapa e o código numérico vão para o log.
- **Alternativa**: API HTTP de um provedor. Prende o código a ele.

### E4. Um fluxo por navegador

- **Decisão**: cadastro, senha esquecida e criação de senha são linhas de `email_flows`. O navegador guarda um token aleatório no cookie `pb_email` (`HttpOnly`, `SameSite=Lax`), e o banco, só o SHA-256 dele. Sem o cookie, o código não vale.
- **Código**: 6 dígitos de `crypto/rand`. O banco guarda um HMAC com o segredo do servidor, porque um hash simples de 6 dígitos se descobre por tentativa.
- **Recarregar a página**: `GET /api/auth/email` diz em que etapa o navegador está.
- **Duas entidades viram uma**: `EmailCode` e `PendingSignup` da spec têm a mesma vida e a mesma chave.

### E5. Não revelar quem tem conta

- **Entrar**: sem conta ou sem senha, compara com um hash falso, para gastar o mesmo tempo.
- **Senha esquecida**: cria o fluxo do mesmo jeito, exista a conta ou não. O e-mail sai em segundo plano, só se ela existir. Sem conta, todo código é "errado".
- **Cadastro**: sempre envia, então pode esperar o envio e mostrar a falha.
- **Bloqueio e limites**: contam o e-mail digitado, com ou sem conta.

### E6. Limites em memória

- **Decisão**: envios, cadastros por endereço e senhas erradas ficam na memória do processo. Um reinício os zera. Os erros de cada código ficam no banco.
- **Por quê**: há um processo só, por regra da constituição; quem ataca não reinicia o servidor; e o endereço de rede nunca vai para o disco (RF-024).
- **Simultâneos**: a tentativa é contada antes de conferir a senha e devolvida se der certo. Muitos pedidos juntos não passam de 5 palpites.
- **Endereço**: o mesmo `clientAddress` das mesas públicas, com IPv6 por `/64`.
- **Alternativa**: tabela no banco. Mais uma migration e uma limpeza, para proteger de um caso que não acontece.

### E7. Uma conta por e-mail

- **Decisão**: `accounts.email_key`, em minúsculas e sem espaços nas pontas, com índice único. Quem perde a corrida cai na conta que já existe e se liga a ela.
- **Google**: a ordem é `sub`, depois e-mail verificado (`email_verified`). Conta sem Google é ligada; com outro Google, é recusada.
- **Endereço aceito**: só ASCII e domínio com ponto. E-mails com acento antes do `@` são raros e exigem suporte do provedor.

### E8. Trocar a senha encerra sessões

- **Decisão**: a mesma transação grava a senha e apaga as sessões, e o transporte derruba os WebSockets delas com o `4401` que já existe. Criar a primeira senha pela Carteira não encerra nada: nenhuma senha mudou.

### E9. Desligado por padrão

- **Decisão**: `PASSWORD_LOGIN=false`. Com `ACCOUNTS=true` e sem SMTP configurado, o servidor não sobe. Desligado, as rotas respondem `403 password_login_disabled`.
- **Limpeza**: fluxos vencidos são apagados ao subir e de hora em hora, mesmo com tudo desligado, para nenhum cadastro abandonado passar de 24 horas.

### E10. E-mail simulado

- **Decisão**: `internal/mail/mailtest` é um servidor SMTP mínimo que guarda as mensagens. Serve aos testes em Go e, por `web/e2e/fakemail`, ao Playwright e ao uso local, com uma página que as lista.

## Telas e divergências design × spec

| Tela | Cobertura | Divergência (a spec vence) |
|---|---|---|
| `home`, e o topo das outras | Entrada | Com senha ligada, o topo mostra "Entrar", que leva a `/login` com os dois modos |
| `join-table`, `create-table` | Entrada | Um segundo botão, "Entrar com e-mail", ao lado do Google |
| `wallet` | Seção Conta | Modos de entrar, criar e trocar a senha |
| sem design | `/login`, `/register`, `/forgot-password` | Montadas com os componentes que existem |
