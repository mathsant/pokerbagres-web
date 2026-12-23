# Pesquisa: Mesas públicas

As decisões de produto foram tomadas no `/specify`. Aqui estão as técnicas. Nenhuma dependência nova.

### P1. Limites e lugar único no `Registry`

- **Decisão**: o `Registry` guarda, sob o mutex que já tem, quantas mesas públicas abertas cada criador e cada endereço têm, e em qual mesa pública cada pessoa está (sentada ou esperando). A vaga no limite é reservada antes de gravar a mesa e devolvida se a gravação falha ou quando a mesa fecha. O lugar é pedido pela goroutine da mesa, dentro de `sit`, e devolvido em `unseat` ou ao sair da fila. `Load` refaz tudo do banco.
- **Por quê**: reservar sob o mutex torna os pedidos simultâneos seguros. O servidor é um processo só (constituição), então a memória basta. O mutex continua sem proteger estado de mesa.
- **Regra contra travamento**: o `Registry` nunca chama uma mesa com o mutex na mão. A goroutine da mesa pode pegar o mutex, por pouco tempo.
- **Alternativas**: contar no banco (precisaria de trava ou transação serializável, sem ganho com um processo só); perguntar a cada mesa (lento e com corrida entre a pergunta e a resposta).

### P2. Lista pronta em memória

- **Decisão**: a goroutine da mesa pública entrega ao `Registry` um `Listing` novo em `changed`, `Connect` e `dropConn`, ou avisa que ela não deve aparecer. `GET /api/tables` copia e ordena esse mapa.
- **Por quê**: a lista é pública e consultada a cada 3 s por todos no Início. Assim ela não toca no banco nem espera as mesas.
- **Ordem**: com lugar primeiro; mais pessoas; mais nova (`id` maior).
- **Alternativas**: `exec` em cada mesa por pedido (qualquer visitante ocuparia todas as mesas); consulta ao banco (não sabe quem está conectado).

### P3. Atualização por consulta periódica

- **Decisão**: `refetchInterval` de 3 s no TanStack Query, que já pausa com a aba escondida.
- **Por quê**: cumpre os 5 s de RF-014 sem outro WebSocket.
- **Alternativa**: WebSocket ou SSE para o Início (mais código e conexões, sem necessidade).

### P4. `host` atual separado do criador

- **Decisão**: `host_guest_id` passa a significar "quem cuida dos bots agora", e `creator_guest_id` guarda quem criou. Na mesa privada os dois são sempre iguais. Em `unseat`, na mesa pública, o `host` passa à pessoa sentada com menor `SatSeq`. Em `seatPerson`, quem senta assume se o `host` não está sentado.
- **Por quê**: as verificações de `host` que existem continuam valendo sem mudança. `SatSeq` já ordena quem sentou antes e sobrevive à queda, o que dispensa o `seated_at` da spec.
- **Aviso**: a tela percebe `you.isHost` passando de falso a verdadeiro. Não precisa de mensagem nova.

### P5. Ausência com um timer por pessoa

- **Decisão**: `syncPresence` roda nos mesmos pontos de P2. Para cada pessoa sentada numa mesa pública, liga um timer quando ela passa a estar ausente e o desliga quando volta. Mudar de um tipo de ausência para outro não o reinicia. Ao vencer, usa o caminho de `doLeave`, e a conexão, se houver, recebe `seat_lost`.
- **Durante a mão**: a saída fica pedida como em "Sair da mesa". A partir daí não se desfaz, mesmo que a pessoa volte.
- **Depois de cair**: quem reconecta tarde demais já não tem lugar. `you.lostSeat` no resumo faz a tela "Entrar na mesa" explicar o motivo. Vive na memória: depois de o servidor reiniciar, a pessoa vê a tela comum.
- **Alternativa**: varredura periódica (menos precisa, com mais um relógio para testar).

### P6. Fechamento da mesa pública

- **Decisão**: fecha após `PUBLIC_IDLE_CLOSE` sem nenhuma pessoa sentada, ou esperando lugar, com conexão. Usa um timer que só recomeça quando a condição muda. A mesa privada mantém a regra atual, por conexões.
- **Por quê**: quem saiu pode deixar a conexão aberta por um tempo, e isso não deve segurar a mesa.

### P7. Desligar fecha no `Load`

- **Decisão**: com `PUBLIC_TABLES=false`, `Load` monta cada mesa pública aberta, fecha-a e grava antes de o servidor escutar. Se a gravação falha, o servidor não sobe.
- **Por quê**: o fechamento comum só registra a falha de gravação. Aqui, seguir em frente deixaria uma mesa pública aberta no banco.
- **Mão anulada**: vem de graça, porque o banco só tem o estado do início da mão.

### P8. Filtro de palavras

- **Decisão**: `BlockedTerms`, função pura em `internal/table/wordfilter.go`. Texto e termos passam pela mesma normalização: minúsculas, sem acento, trocas comuns (`0→o`, `1`/`!→i`, `3→e`, `4`/`@→a`, `5`/`$→s`, `7→t`) e letras repetidas viram uma. Bloqueia se o termo é uma palavra do texto, uma sequência de letras soltas ("p u t a") ou o texto todo sem separadores.
- **Lista**: `blocked_terms.txt`, embutida no binário, em pt-BR. `BLOCKED_TERMS`, separada por vírgulas, a substitui, como `BOT_NAMES`.
- **Limite conhecido**: um termo colado a outra palavra passa. É o preço de não recusar palavras comuns que o contêm (RF-019).
- **Alternativa**: biblioteca pronta (dependência nova, e as listas em pt-BR são fracas).

### P9. Endereço de quem cria

- **Decisão**: `CLIENT_IP_HEADER` diz de qual cabeçalho ler. Vazio (padrão) usa o endereço da conexão. No `render.yaml`, `True-Client-IP`. Valor ausente ou inválido no cabeçalho cai no endereço da conexão, que atrás do proxy é comum a todos: o limite fica mais rígido, nunca mais frouxo.
- **Por quê**: no Render, quem chama controla o primeiro valor de `X-Forwarded-For`. Um [teste público](https://github.com/johnbeynon/header-test) mostra que a borda sobrescreve `True-Client-IP`.
- **Não confirmado**: não achei documentação oficial do Render que garanta isso. Conferir no próprio serviço, com um cabeçalho forjado, é condição para ligar em produção (`quickstart.md`).
- **IPv6**: conta o bloco `/64`, porque uma casa recebe muitos endereços. IPv4 embutido em IPv6 é tratado como IPv4.
- **Privacidade**: gravado só na linha da mesa pública aberta, para o limite sobreviver a um reinício. Apagado na mesma gravação que fecha a mesa. Nunca vai a log ou resposta.

### P10. Desligado em todos os ambientes

- **Decisão**: `render.yaml` não define `PUBLIC_TABLES` em nenhum dos dois serviços, então vale o padrão, desligado.
- **Por quê**: qualquer pessoa com o endereço do ambiente de teste entra nele. A validação é local até a resposta do advogado.

## Telas e divergências design × spec

| Tela | Cobertura | Divergência (a spec vence) |
|---|---|---|
| `home` | "Mesas abertas" e o filtro | A linha mostra pessoas e bots; bolinhas acesas são só pessoas. Estados carregando, vazia, filtrada e erro não estão no design. |
| `create-table` | "Só com o link" e "Qualquer pessoa" | "Só contas" fora, entrega 6. |
| `join-table` | Destino de "Sentar" | Texto sem "chamou você"; avisos de lugar perdido e de outra mesa. |
| `table` | Controles por tipo de mesa | Sem "Remover" e "Fechar mesa" na pública. |
