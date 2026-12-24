# Pesquisa: Ligas

Decisões técnicas tomadas pelo agente, com o usuário ausente.

## L1. A partida é uma linha de `tournaments` com `buy_in = 0`

- **Por quê**: a mesa, a retomada, a classificação e a gravação já existem e estão testadas. Com entrada zero, todo prêmio é zero, e a gravação não lança nada na carteira.
- **Alternativa**: tabelas próprias de partida e jogador. Duplicaria a gravação e a retomada da mesa.

## L2. Limite de um torneio por conta só no Sit & Go

- `tournament_players` ganha a coluna `league`, e o índice único de participação ativa passa a valer só com `league = false`. As consultas da fila ignoram as partidas de liga.
- Mudar apelido e apagar a conta olham os dois tipos.

## L3. Pontos e ranking calculados na leitura

- **Por quê**: uma liga tem no máximo 30 partidas de 6 por temporada. Guardar pontos criaria uma segunda verdade.
- O bônus do vencedor é gravado na temporada, então mudar a configuração não muda o passado.
- "Jogada" e "terminada" vêm do `status` do torneio. A temporada está encerrada com `ended_at` ou quando as jogadas chegam ao total. Assim, nada precisa ser gravado na liga quando a mesa termina.

## L4. Agendador

- Uma goroutine espera até a próxima hora marcada (no máximo 1 min), ou ser acordada por partida marcada, confirmação ou presença. Com partida na tolerância, olha a cada segundo.
- O fim da tolerância é `max(starts_at, início do servidor) + 10 min`. Se o servidor subiu mais de 1 h depois da hora, a partida não acontece.
- **Alternativa**: um `time.Timer` por partida. Exigiria manter memória e banco iguais em cada mudança.

## L5. Presença

- `account.Presence` guarda quem tem `/ws/me` aberto e acorda as páginas. O `lobby` recebe dela o aviso de saída e de volta, para o prazo da fila; a liga pergunta quem está conectado.
- `/ws/me` passa a abrir com o Sit & Go **ou** as ligas ligados.

## L6. Ordem das travas

Sempre contas (em ordem de id), depois liga, depois partida. O início lê os confirmados, trava as contas e a liga e confere se a lista ainda é a mesma; se mudou, tenta de novo na próxima volta. Assim, ninguém apaga a conta no meio.

## L7. Sem pausa na liga

A mesa só pausa se houver entrada. Com todos ausentes, os blinds continuam subindo e passam das fichas em menos de 1 h, o que força o fim.

## L8. Convite

Código de 8 caracteres, como o das mesas (40 bits), com índice único. Trocar grava outro; o antigo deixa de existir. Quem não é membro recebe 404 em toda rota da liga.

## L9. Datas

`timestamptz` no banco, ISO 8601 em UTC no JSON. O campo `datetime-local` do navegador dá a hora local, e o front converte.

## L10. Telas

- `league.md` cobre a página da liga. As demais usam os componentes do catálogo.
- **Divergências**: várias partidas marcadas (o design tem uma); nomes dos confirmados aparecem no painel; administração num painel só para o organizador, no fim da página.
- Quem não joga acompanha pelo resultado, que se atualiza, e não pela mesa.
