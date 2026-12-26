# Dados e estado do front-end

Cada tipo de dado tem um dono:

| Dado | Dono | Onde |
|---|---|---|
| Respostas da API HTTP | TanStack Query | `shared/api/queries.ts` |
| Mesa ao vivo | Zustand | `features/table/tableStore.ts` |
| Som e tema | Zustand, com `localStorage` | `features/table/sound.ts` e `themes/themeStore.ts` |
| Formulários e diálogos | `useState` | No próprio componente |

```mermaid
flowchart LR
  API[API HTTP] --> C[client.ts] --> Q[queries.ts] --> P[Páginas]
  WS["/ws/tables"] --> S[socket.ts] --> ST[tableStore] --> T[TablePage]
  T -->|comando| ST --> S
  ME["/ws/me"] --> W[SitAndGoWatcher] --> Q
```

## Chamadas à API

`shared/api/client.ts` tem o objeto `api`, com uma função por rota. Um erro vira `ApiError`:

| Campo | O que tem |
|---|---|
| `code`, `status` | Código estável e status HTTP |
| `scoreboard` | Placar final, com `table_closed` |
| `table` | Onde a pessoa está, com `seated_elsewhere` e `seated` |
| `min`, `forMs` | Limite e espera, nos erros que os trazem |

O texto em português sai de `errorText`, em `features/lobby/errors.ts`. Um código novo do servidor precisa de um texto ali.

## Consultas

| Hook | Chave | Atualização |
|---|---|---|
| `useConfig` | `config` | Uma vez por página aberta |
| `useMe` | `me` | Ao voltar para a aba, e depois de cada ação que mexe na conta |
| `useOpenTables` | `open-tables` | A cada 3 s |
| `useTableSummary` | `table`, código | Uma vez, sem repetir um erro. A cada 3 s para quem cuida, sem lugar, de uma mesa sem reentrada que não começou |
| `useWalletEntries` | `wallet-entries` | Em páginas; ao voltar para a aba |
| `useSitAndGoList` | `sit-and-go` | A cada 3 s |
| `useSitAndGoResult` | `sit-and-go-result`, código | A cada 3 s enquanto a partida corre |
| `useLeagues` | `leagues`, `list` | Ao voltar para a aba |
| `useLeague` | `leagues`, `league`, id | A cada 5 s |
| `useLeagueInvite` | `leagues`, `invite`, código | Uma vez |
| `useLeagueResult` | `leagues`, `result`, código | A cada 3 s enquanto a partida corre |
| `useEmailStep` | `email-step` | Uma vez; sobrevive a um recarregamento porque o pedido está no servidor |

As consultas periódicas param com a aba escondida.

As mutações ficam no mesmo arquivo. Todas seguem uma de duas formas: gravam a resposta no cache, quando ela é o dado novo, ou invalidam a consulta.

**Trocou de pessoa.** Ao entrar, sair, criar ou apagar a conta, `signedAs` tira do cache o extrato, os resultados e as ligas, e consulta de novo as mesas. Nada de quem usava antes fica na tela. Uma consulta nova com dados pessoais precisa entrar nessa função.

## Conexões

`ServerSocket`, em `shared/api/socket.ts`, cuida de conectar e reconectar. As esperas são de 0,5, 1, 2, 4 e 5 s, e continuam em 5 s. `TableSocket` é a mesma coisa para uma mesa.

| Situação (`SocketStatus`) | Significado |
|---|---|
| `connecting` | Primeira tentativa |
| `open` | Conectado |
| `reconnecting` | Caiu, e vai tentar de novo |
| `closed` | O servidor encerrou de vez: 4401, 4403, 4404 ou 4410 |

As mensagens estão em [WebSocket](../backend/websocket.md).

**Conta**: `SitAndGoWatcher` mantém `/ws/me` aberta em todas as páginas quando há conta e o Sit & Go ou as ligas estão ligados. Ela atualiza `me` no cache e, quando uma partida começa, leva a pessoa à mesa. Quem está jogando em outra recebe só um aviso, com som.

## Estado da mesa

`useTableSocket` abre a conexão e entrega cada mensagem a `useTableStore`.

| Campo | O que é |
|---|---|
| `view` | O último `table_state`, trocado inteiro a cada mensagem |
| `receivedAt`, `clockTotals` | Para desenhar o relógio |
| `status`, `closeCode` | Situação da conexão |
| `rejected` | Motivo da última recusa |
| `ending` | Mesa fechada, com placar e resenha; pessoa removida; ou lugar perdido |
| `scene` | Animação em curso; nulo quando a tela mostra o próprio `view` |
| `resync` | O próximo estado vem sem animação |
| `hands`, `handNames` | Até 20 últimas mãos vistas, e os nomes da mão atual |
| `reactions`, `coolingDown`, `muted` | Reações na tela, espera e pessoas silenciadas |
| `becameHost` | A pessoa passou a cuidar dos bots de uma mesa pública |

| Função | O que faz |
|---|---|
| `receive` | Aplica uma mensagem do servidor |
| `send` | Manda um comando, com o `stateSeq` atual em `actionSeq` |
| `react` | Reage, se não estiver em espera |
| `advanceScene`, `finishScene` | Avança ou encerra a animação |
| `toggleMuted` | Silencia ou volta a mostrar as reações de alguém |
| `reset` | Volta ao início, ao abrir outra mesa |

O navegador nunca antecipa o resultado de uma jogada: o botão manda o comando e a tela muda quando chega o estado novo.

O **saldo** não vem pela conexão da mesa. Em mesa de carteira, `TablePage` consulta `me` de novo quando fichas podem ter mudado de lugar.

## Guardado no navegador

| Chave do `localStorage` | O que tem |
|---|---|
| `pokerbagres.sound` | `muted` ou `on` |
| `pokerbagres.volume` | De 1 a 100, também enquanto está mudo; sem ela, 100 |
| `pokerbagres.muted.<código>` | Quem está silenciado naquela mesa |
| `pokerbagres.recapShow.<código>` | `seen`, se o show da resenha daquela mesa já foi visto ou pulado |
| `pokerbagres.theme` | Cenário, mesa e verso escolhidos |

Use sempre `readStored` e `writeStored`. Em janela anônima ou com o armazenamento bloqueado, a escolha só não dura. Mudar o nome ou o formato de uma chave perde a escolha das pessoas.

Os cookies são do servidor e o código da página não os lê.
