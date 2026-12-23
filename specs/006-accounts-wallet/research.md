# Pesquisa: Conta, carteira e recarga

As decisões de produto foram tomadas no `/specify`. Aqui estão as técnicas.

## Dependências novas

| Módulo | Versão | Por quê |
|---|---|---|
| `github.com/coreos/go-oidc/v3` | v3.22.0 | Confere assinatura, emissor, público e validade do ID token. Já prevista em `architecture.md`. |
| `golang.org/x/oauth2` | v0.38.0 | Troca do código e PKCE. Já prevista em `architecture.md`. |

As duas foram conferidas no proxy.golang.org em 2026-12-23. Nada novo no front.

### W1. Identidade na mesa

- **Decisão**: na mesa "Só contas", a pessoa é o id sintético `acct:<id>`, no mesmo tipo `account.GuestID` que a mesa já usa. É a técnica dos bots (`bot:`): `:` não existe no alfabeto do cookie, então um convidado não consegue forjar esse id. O transporte resolve as duas identidades do pedido (`Visitor`), e a mesa diz qual vale.
- **Por quê**: goroutine, visão, placar, relógio e reações funcionam sem mudança. O lugar fica com a conta em qualquer aparelho (RF-032).
- **Mesa comum**: continua com o id do navegador, mesmo com a conta aberta. Só o apelido vem preenchido. Assim ela nunca toca na carteira (RF-038).
- **Alternativa**: trocar `GuestID` por um tipo soma em toda a mesa. Mexeria em quase todos os arquivos e testes das entregas 2 a 5.

### W2. Livro da carteira

- **Decisão**: `wallet_entries` só recebe `INSERT`, com `seq` por conta, `balance_after` e `idempotency_key` única. O saldo é o `balance_after` do último lançamento; não há coluna de saldo para divergir. `CHECK (balance_after >= 0)`, e um gatilho recusa `UPDATE` e `DELETE`.
- **Concorrência**: todo lançamento trava antes a linha da conta com `FOR NO KEY UPDATE`. Se há várias contas na transação, a trava é em ordem crescente de id, para duas mesas não travarem uma à outra. A variante `NO KEY` não briga com a checagem de chave estrangeira.
- **Repetição**: chave que já existe não lança de novo nem confere saldo.
- **Alternativas**: coluna `balance` na conta (segunda fonte de verdade); somar tudo a cada leitura (cresce sem limite).

| Lançamento | Chave |
|---|---|
| Boas-vindas | `welcome:<conta>` |
| Recarga | `refill:<conta>:<seq da boas-vindas ou recarga anterior>` |
| Entrada e saída da mesa | `table:<mesa>:<seq do livro da mesa>` |
| Encerramento | `close:<conta>` |

### W3. Carteira e mesa na mesma transação

- **Decisão**: `PgStore.SaveBetweenHands`, que já grava mesa, jogadores e livro da mesa numa transação, passa a lançar também na carteira os `buy_in` e `cash_out` novos, só quando `chip_kind = 'wallet'`. É o único lugar em que ficha passa de um lado para o outro. `cash_out` zero não gera movimento.
- **Por quê**: ou tudo é gravado, ou nada. Não existe estado intermediário para consertar depois de uma queda (RF-028).
- **Alternativa**: debitar antes e sentar depois, com estorno. Cada queda no meio exigiria reconciliação.

### W4. Falha ao gravar numa mesa "Só contas"

Hoje, se o banco falha, a mesa segue em memória e grava depois. Com fichas que duram, isso não basta: uma queda anularia várias mãos, e um tempo esgotado não diz se a transação valeu ou não.

- **Decisão**: a mesa marca `unsaved` e repete a **mesma** gravação a cada 2 s, até uma resposta certa. Enquanto isso:
  - nenhuma mão começa, e a tela diz que a mesa está salvando;
  - ninguém senta nem pega novo stack (`503 try_again`);
  - quem estava sentando fica `unconfirmed`: tem o lugar reservado, mas não joga nem sai;
  - o lugar único da conta (W7) só é liberado depois de gravado.
- **Resposta certa de recusa** (sem saldo, sentada em outra mesa, conta apagada ou com apelido trocado): a entrada é desfeita na memória, e o resto é gravado.
- **Por quê funciona**: as chaves de W2 tornam a repetição inofensiva, tenha a primeira valido ou não. Como só há uma entrada nova por gravação, a recusa sempre se refere a ela.
- **Fechar**: a goroutine só termina depois de gravar as saídas.
- **Mesa comum**: segue como hoje.

### W5. Fim da mão antes de fechar ou remover

- **Decisão**: na mesa "Só contas", `requestClose` durante a mão só liga `closing`, que é gravado. A mão acaba, a pausa mostra o resultado e então a mesa fecha. Remover liga só `removeAfterHand`, sem o `leaveAfterHand` que faz desistir. O fechamento por falta de gente usa o mesmo caminho.
- **Depois de uma queda**: `Load` fecha a mesa que estava `closing`.

### W6. Volta em 30 min

- **Decisão**: `unseat` grava `left_at` e `left_stack` na linha do jogador. Ao sentar, o mínimo é `left_stack` se ela tem 40 big blinds ou mais e ainda não passaram 30 min, e o máximo nunca fica abaixo do mínimo. Vai para o banco para valer depois de um reinício.

### W7. Uma mesa "Só contas" por conta

- **Decisão**: mapa no índice do `Registry` (resposta com o nome da mesa) e índice único parcial em `table_players (account_id) WHERE seat IS NOT NULL` (garantia final).
- **Mesa pública comum e "Só contas" pública ao mesmo tempo**: são duas identidades da mesma pessoa. O transporte pergunta ao `Registry` pela outra antes de sentar. Dois pedidos no mesmo instante podem passar pela checagem; não afeta fichas, e é aceito.

### W8. Entrada com Google

- **Decisão**: fluxo de código no servidor, com `state`, `nonce` e PKCE `S256`, e escopo `openid email`. O que a volta precisa conferir fica num cookie assinado, `HttpOnly`, `SameSite=Lax`, de 10 min, apagado no primeiro uso.
- **Conferido**: o [documento de descoberta do Google](https://accounts.google.com/.well-known/openid-configuration) lista `S256`. O escopo `email` já põe `email` no ID token, e o Google manda usar `sub`, nunca o e-mail, como identificador ([guia](https://developers.google.com/identity/openid-connect/openid-connect)). O go-oidc **não** confere o `nonce`: quem chama compara ([pacote](https://pkg.go.dev/github.com/coreos/go-oidc/v3/oidc)).
- **Cancelar**: o exemplo do Google volta com `error=access_denied`. Qualquer outro erro vira "não deu certo".
- **Endereço de volta**: `GOOGLE_REDIRECT_URL`, fixo na configuração, sem confiar no cabeçalho `Host`.
- **`returnTo`**: só caminhos conhecidos (`/`, `/new`, `/wallet`, `/m/<código>`). O resto vira `/`, para o site não servir de redirecionador.
- **Google fora do ar**: a descoberta é feita na primeira entrada, não ao subir. O jogo não depende do Google.

### W9. Conta só depois do apelido

- **Decisão**: na primeira entrada, `sub` e e-mail voltam ao próprio navegador num cookie assinado, `HttpOnly`, de 30 min. O servidor não grava nada. `POST /api/account` cria conta, boas-vindas e sessão numa transação. Se o `sub` já tem conta (dois pedidos), abre a sessão dela.

### W10. Sessão

- **Decisão**: 32 bytes aleatórios no cookie `pb_session` (`HttpOnly`, `SameSite=Lax`); no banco, só o SHA-256. O prazo de 30 dias é renovado no máximo uma vez por hora. Sair apaga a linha e derruba os WebSockets daquela sessão com o código `4401`; apagar a conta faz isso com todas.
- **Por quê**: cookie assinado sem registro no servidor não pode ser revogado na hora (RF-008).
- **Pedidos forjados por outro site**: além do `SameSite`, `http.CrossOriginProtection` da biblioteca padrão em `/api`. O proxy do Vite passa a manter o `Host` original, senão o celular na rede local seria recusado.

### W11. Recarga

- **Decisão**: sob a trava da conta, compara o relógio do servidor, injetado, com a data da última boas-vindas ou recarga. O front recebe quanto falta (`availableInMs`), não um instante, e por isso o relógio do aparelho não importa.

### W12. Apagar a conta

- **Decisão**: a linha de `accounts` fica, sem `google_subject`, `email` e `nickname`, com `deleted_at`. Um lançamento `account_closed` zera o saldo. As sessões são apagadas, e as linhas de `table_players` da conta perdem o apelido e ganham `anonymized`. Tudo numa transação, que antes confere se a conta não está sentada.
- **Mesa aberta com o apelido na memória**: o `Registry` avisa as mesas, e o `UPSERT` nunca devolve apelido a uma linha `anonymized`.
- **"Conta apagada"** é escrito pelo front, a partir de `isDeleted`: tem 13 letras, e a coluna aceita 12.

### W13. Pacotes, sem ciclo

- **Decisão**: `wallet` só conhece o banco e define `AccountID`. `account` usa `wallet`. `table` usa os dois. As regras de apelido e o filtro moram em `table`, então `account` as recebe como função, ligada em `cmd/server`.

### W14. Google simulado

- **Decisão**: `internal/account/googletest` é um emissor OIDC mínimo (descoberta, chaves, autorização e token), assinado com a biblioteca padrão. Serve aos testes em Go e, por `web/e2e/fakegoogle/main.go`, ao Playwright. `OIDC_ISSUER` aponta para ele; endereço `http` só é aceito em `localhost` ou `127.0.0.1`.
- **A confirmar na primeira tarefa dele**: o go-oidc aceitar emissor `http`. A documentação não diz. Se não aceitar, o teste em Go usa `oidc.NewVerifier` com `StaticKeySet`, e o emissor do Playwright usa TLS com um cliente injetado.

### W15. Desligado por padrão

- **Decisão**: `ACCOUNTS=false`. Ligar sem as credenciais do Google impede a subida. `render.yaml` não define `ACCOUNTS`. Ao subir desligado, `Load` fecha as mesas "Só contas" pelo mesmo caminho das públicas, e a gravação devolve as pilhas.

## Telas e divergências design × spec

| Tela | Cobertura | Divergência (a spec vence) |
|---|---|---|
| `wallet` | Tudo | Mais: fichas em jogo, apelido, apagar conta, privacidade, carregando, vazio e erro |
| `create-table` | "Só contas" | Segunda escolha: só com o link ou em "Mesas abertas" |
| `join-table` | Botão do Google | Valor a levar no lugar do apelido em "Só contas" |
| `home` | Saldo, entrada com Google | Marca "Só contas" na linha da mesa |
| `table` | Novo stack pela carteira | Avisos "fecha ao fim da mão" e "salvando" |
| sem design | Escolher apelido (`/signup`), Privacidade (`/privacy`) | Montadas com os componentes que existem |
