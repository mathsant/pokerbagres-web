# Configuração do back-end

Tudo vem de variáveis de ambiente, lidas uma vez ao iniciar por `cmd/server/config.go`. O servidor não sobe com um valor inválido e diz qual é. Os exemplos comentados estão em [`.env.example`](../../.env.example).

Durações usam o formato do Go: `500ms`, `20s`, `5m`, `4h`.

## Servidor

| Variável | Padrão | O que faz |
|---|---|---|
| `DATABASE_URL` | obrigatória | Endereço do PostgreSQL |
| `GUEST_COOKIE_SECRET` | obrigatória | Assina e sela os cookies; ao menos 32 caracteres. Trocar encerra a identidade dos convidados |
| `ADDR` | `:8080` | Onde escutar |
| `COOKIE_SECURE` | `false` | `true` atrás de HTTPS |
| `PUBLIC_URL` | vazia | Origem do site, sem caminho, para a imagem da prévia do link |
| `CLIENT_IP_HEADER` | vazia | Cabeçalho em que o proxy põe o endereço da pessoa. Vazia, usa o da conexão |

Um `CLIENT_IP_HEADER` errado enfraquece todos os limites por endereço: atrás de um proxy, sem ele, todos parecem ser a mesma pessoa.

## Mesa

| Variável | Padrão | O que faz |
|---|---|---|
| `TURN_TIME` | `20s` | Tempo da vez |
| `RESERVE_TIME` | `30s` | Reserva por pessoa e mão |
| `DEAL_GRACE` | `2500ms` | Espera antes do relógio, depois de cartas novas |
| `FOLD_PAUSE` | `3s` | Pausa quando todos desistem |
| `SHOWDOWN_PAUSE` | `7500ms` | Pausa no showdown |
| `RUNOUT_STREET_PAUSE` | `2500ms` | A mais por rodada que saiu depois do all-in |
| `REACTION_INTERVAL` | `3s` | Entre duas reações da mesma pessoa |
| `STARTING_STACK_BB` | `100` | Pilha inicial, em big blinds |
| `BLIND_OPTIONS` | `10/20,25/50,50/100,100/200` | Pares oferecidos ao criar |
| `MIN_SEATS`, `MAX_SEATS` | `2`, `6` | Lugares; no máximo 9 |
| `TIMEOUTS_TO_SIT_OUT` | `2` | Mãos seguidas sem agir até ficar de fora |
| `IDLE_CLOSE` | `30m` | Fecha a mesa privada sem ninguém conectado |
| `RECAP_MIN_HANDS` | `10` | Mínimo de mãos terminadas para a mesa privada ter resenha |
| `PRIVATE_TABLES_PER_ADDRESS` | `20` | Mesas privadas criadas por endereço em 1 h |
| `NO_REBUY_LEVEL_TIME` | `5m` | Duração do nível de blinds na mesa sem reentrada |
| `NO_REBUY_START_DELAY` | `10s` | Da mesa pública cheia ao início da partida |
| `NO_REBUY_AWAY_TIME` | `1s` | Vez de quem está ausente na partida |
| `NO_REBUY_BLINDS` | uma escala para cada par de `BLIND_OPTIONS` | Escalas de blinds, separadas por `;`. Vale a que começa nos blinds da mesa; depois do último nível, ou sem escala, os blinds dobram |

Diminuir as pausas corta as animações do front.

## Bots

| Variável | Padrão | O que faz |
|---|---|---|
| `BOT_THINK_MIN`, `BOT_THINK_MAX` | `1s`, `4s` | Quanto o bot demora; o máximo fica abaixo de `TURN_TIME` |
| `BOT_STACK_BB` | `100` | Pilha, em big blinds |
| `BOT_NAMES` | Traíra, Dourado, Piaba, Pintado, Lambari, Cascudo, Tucunaré, Surubim | Nomes, ao menos `MAX_SEATS` |

## Mesas públicas

| Variável | Padrão | O que faz |
|---|---|---|
| `PUBLIC_TABLES` | `false` | Liga as mesas públicas |
| `PUBLIC_TABLES_PER_GUEST` | `1` | Abertas por pessoa |
| `PUBLIC_TABLES_PER_ADDRESS` | `5` | Abertas por endereço |
| `PUBLIC_ABSENCE_LIMIT` | `5m` | Ausência até perder o lugar |
| `PUBLIC_IDLE_CLOSE` | `5m` | Fecha sem ninguém presente |
| `BLOCKED_TERMS` | lista embutida | Termos bloqueados em nomes; substitui `internal/table/blocked_terms.txt` |

## Contas e carteira

| Variável | Padrão | O que faz |
|---|---|---|
| `ACCOUNTS` | `false` | Liga contas e carteira. Exige Google ou `PASSWORD_LOGIN` |
| `SESSION_DURATION` | `720h` | Duração da sessão, renovada com o uso |
| `WELCOME_CHIPS` | `15000` | Fichas da conta nova |
| `REFILL_CHIPS`, `REFILL_INTERVAL` | `15000`, `4h` | Recarga |
| `WALLET_BUY_IN_MIN_BB`, `WALLET_BUY_IN_MAX_BB` | `40`, `100` | Entrada em mesa de carteira, em big blinds |
| `WALLET_RETURN_WINDOW` | `30m` | Por quanto tempo vale voltar com a mesma pilha |
| `WALLET_ABSENCE_LIMIT` | `30m` | Ausência em mesa privada de carteira |

### Google

| Variável | Padrão | O que faz |
|---|---|---|
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | vazias | Credencial OAuth. Sem as duas, o Google fica desligado |
| `GOOGLE_REDIRECT_URL` | vazia | Obrigatória com o Google. O endereço do site seguido de `/api/auth/google/callback`, registrado no Google |
| `OIDC_ISSUER` | `https://accounts.google.com` | Só muda em testes |

### E-mail e senha

| Variável | Padrão | O que faz |
|---|---|---|
| `PASSWORD_LOGIN` | `false` | Liga a entrada com e-mail e senha. Exige `ACCOUNTS` |
| `EMAIL_CONFIRMATION` | `true` | Exige um código por e-mail. Com `false` não é preciso SMTP, mas senha esquecida não se recupera |
| `SMTP_ADDR` | vazia | `servidor:porta`; a 465 usa TLS direto, as outras exigem STARTTLS |
| `SMTP_USER`, `SMTP_PASSWORD`, `MAIL_FROM` | vazias | Conta e remetente |
| `EMAIL_CODE_TTL` | `15m` | Validade do código; até 1 h |
| `EMAIL_CODE_INTERVAL` | `1m` | Entre dois códigos |
| `EMAIL_CODE_ATTEMPTS` | `5` | Tentativas por código |
| `EMAIL_CODES_PER_EMAIL`, `EMAIL_CODES_PER_ADDRESS` | `5`, `20` | Códigos em 1 h |
| `SIGNUP_TTL` | `30m` | Do código certo ao apelido; até 12 h |
| `SIGNUPS_PER_ADDRESS` | `5` | Contas novas por endereço em 24 h |
| `LOGIN_ATTEMPTS`, `LOGIN_LOCK` | `5`, `15m` | Erros seguidos e tempo de bloqueio |

## Sit & Go

| Variável | Padrão | O que faz |
|---|---|---|
| `SIT_AND_GO` | `false` | Liga o Sit & Go. Exige `ACCOUNTS` |
| `SIT_AND_GO_MENU` | `500x2,1000x4,1000x6,5000x6` | Entrada x lugares |
| `SIT_AND_GO_STACK` | `1500` | Fichas iniciais |
| `SIT_AND_GO_BLINDS` | `10/20,15/30,25/50,50/100,75/150,100/200,150/300,200/400` | Níveis; depois do último, dobram |
| `SIT_AND_GO_LEVEL_TIME` | `5m` | Duração do nível |
| `SIT_AND_GO_PRIZES` | `2:100,3:100,4:65/35,5:65/35,6:50/30/20` | Jogadores: % de cada posição |
| `SIT_AND_GO_START_DELAY` | `10s` | Da fila cheia à primeira mão |
| `SIT_AND_GO_QUEUE_GRACE` | `2m` | Sem página aberta até sair da fila |
| `SIT_AND_GO_AWAY_TIME` | `1s` | Vez de quem está ausente |
| `SIT_AND_GO_RESUME_DELAY` | `30s` | Espera depois de reiniciar o servidor |

## Ligas

As partidas usam as fichas, os blinds e os tempos do Sit & Go, mesmo com ele desligado.

| Variável | Padrão | O que faz |
|---|---|---|
| `LEAGUES` | `false` | Liga as ligas. Exige `ACCOUNTS` |
| `LEAGUE_START_GRACE` | `10m` | Espera por quem confirmou |
| `LEAGUE_MATCH_SEATS` | `6` | Lugares por partida |
| `LEAGUE_MAX_MEMBERS` | `30` | Membros por liga |
| `LEAGUES_PER_ACCOUNT` | `10` | Ligas por conta |
| `LEAGUE_WIN_BONUS` | `3` | Pontos a mais para quem vence |

## Desligar um recurso

| Ao iniciar sem | Acontece |
|---|---|
| `PUBLIC_TABLES` | As mesas públicas abertas fecham |
| `ACCOUNTS` | As mesas de carteira fecham, com as fichas de volta à carteira. Sit & Go e ligas também ficam desligados |
| `SIT_AND_GO` | As filas e partidas são canceladas, com as fichas devolvidas |
| `LEAGUES` | As partidas em andamento são canceladas |

## Testes

| Variável | O que faz |
|---|---|
| `TEST_DATABASE_URL` | Liga os testes que usam o PostgreSQL |
| `BOT_SIM=full` | Simulação completa entre os níveis de bot |

## Produção

Os valores do Render estão no [`render.yaml`](../../render.yaml), e o motivo de cada um, em [Deploy](../deploy.md). Hoje ele liga mesas públicas, contas, e-mail e senha sem confirmação, Sit & Go e ligas. Os segredos e o endereço do banco são digitados no painel e nunca vão para o Git.
