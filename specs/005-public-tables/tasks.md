# Tarefas: Mesas públicas

**Entrada**: `plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md` de `specs/005-public-tables/`
**Convenção**: `[P]` = pode rodar em paralelo (arquivos diferentes, sem dependência entre si).

- **TDD**: toda tarefa "Teste" é escrita, e falha, antes do código que a satisfaz.
- **Tempo no Go**: `testing/synctest`, sem esperar de verdade. **Motor e bots**: `internal/poker` e `internal/bot` não mudam.
- **Mesa privada**: nenhum teste das entregas 2 a 4 muda de resultado esperado. Se um precisar mudar, pare e avalie.
- **Visual**: os arquivos de `design/` citados em cada tarefa e os tokens de `web/src/shared/styles/tokens.css`. Nenhum token novo.

## Fase 1: Base (banco, configuração e filtro)

Marco: o servidor sabe guardar uma mesa pública, tem os valores novos e recusa palavras. Nada muda para quem usa.

- [x] T001 Teste em `db/migrations/migrations_test.go`: o Up preenche `creator_guest_id` nas mesas que já existem e as deixa `private`; o `CHECK` recusa endereço em mesa privada ou fechada; o Down fecha as públicas e mantém as privadas.
- [x] T002 Criar `db/migrations/00003_add_public_tables.sql` (depende de T001).
- [x] T003 `CreateTable` e `UpdateTable` em `db/queries/tables.sql`, e regerar `internal/db/` com o sqlc (depende de T002).
- [x] T004 [P] Teste em tabela em `internal/table/wordfilter_test.go`: maiúsculas, acentos, letras repetidas, trocas por número ou símbolo, letras separadas, texto todo colado, e palavra comum que contém um termo aceita (P8).
- [x] T005 `BlockedTerms` em `internal/table/wordfilter.go`, com a lista padrão em `internal/table/blocked_terms.txt` (depende de T004).
- [x] T006 [P] Teste em `internal/table/rules_test.go`: padrões (com `PublicTables` falso) e validação dos valores novos.
- [x] T007 Campos e validação em `internal/table/rules.go` (depende de T005, T006).
- [x] T008 Teste em `cmd/server/config_test.go`: desligada sem nada configurado, valor inválido de `PUBLIC_TABLES` recusado, `BLOCKED_TERMS` substitui a lista, `CLIENT_IP_HEADER` lido (depende de T007).
- [x] T009 Ler os valores em `cmd/server/config.go` e documentá-los em `.env.example` (depende de T008).
- [x] T010 Teste em `internal/table/pgstore_test.go`: visibilidade, criador, `host` trocado e endereço vão e voltam; fechar apaga o endereço (depende de T003).
- [x] T011 Campos em `internal/table/store.go`, e leitura e escrita em `internal/table/pgstore.go` e `internal/table/tabletest/memstore.go` (depende de T010).

## Fase 2: Regras da mesa pública

Marco: uma mesa pública se cuida sozinha: passa o controle, libera lugares e fecha.

- [x] T012 Teste em `internal/table/public_test.go`: `remove_player` e `close_table` recusados até para o `host`; bots só para o `host`; mesa privada como antes (depende de T011).
- [x] T013 `visibility` e `creator` em `internal/table/table.go`, e a recusa em `internal/table/commands.go` (depende de T012).
- [x] T014 Teste em `internal/table/public_test.go`: `host` passa a quem tem menor `SatSeq` ao sair, não passa ao cair, não volta, vai a quem senta se o criador não sentou ou se não há ninguém, e sobrevive a reinício (depende de T013).
- [x] T015 Troca de `host` em `internal/table/public.go`, chamada em `unseat` (`internal/table/commands.go`) e `seatPerson` (depende de T014).
- [x] T016 Teste em `internal/table/public_test.go`: ausência "de fora", sem fichas, desconectado e combinada; volta zera a contagem; quem nunca conectou perde o lugar; vencimento no meio da mão, na vez e fora dela; `SeatLost` enviado; volta com stack novo na mesma linha; na privada, nada acontece (depende de T015).
- [x] T017 `syncPresence`, timers e `SeatLost` em `internal/table/public.go`, chamados em `internal/table/table.go` e `internal/table/commands.go` (depende de T016).
- [x] T018 Teste em `internal/table/public_test.go`: fecha após `PublicIdleClose` sem pessoa sentada e conectada, com bots, com conexão de quem já saiu, e recém-criada em que ninguém senta; não fecha se alguém volta antes; a privada segue em 30 min (depende de T017).
- [x] T019 Fechamento conforme a visibilidade em `internal/table/lifecycle.go` e `internal/table/public.go` (depende de T018).
- [x] T020 [P] Saídas por ausência e fechamentos em `internal/table/conservation_test.go`: fichas conservadas e placar somando zero (depende de T019).
- [x] T021 Apelido bloqueado em mesa pública: teste em `internal/table/public_test.go` e recusa em `sit` (`internal/table/commands.go`) (depende de T019).
- [x] T022 Visibilidade na visão: teste, incluindo vazamento de carta em mesa pública, em `internal/table/view_test.go`, e campo em `internal/table/view.go` (depende de T013).

## Fase 3: Registry (limites, lugar único, lista e desligar)

Marco: o conjunto de mesas públicas respeita os limites e tem uma lista sempre atual.

- [x] T023 Teste em `internal/table/publicindex_test.go`: limite por criador e por endereço, com pedidos simultâneos; vaga devolvida ao fechar e quando a gravação falha; mesa privada não conta; limites refeitos no `Load` (depende de T019).
- [x] T024 Contadores e reserva em `internal/table/publicindex.go`, e `Create` com visibilidade, nome bloqueado e configuração desligada em `internal/table/registry.go` (depende de T023).
- [x] T025 Teste em `internal/table/publicindex_test.go`: uma mesa pública por pessoa, contando a espera por lugar de bot; mesma mesa devolve o lugar; livre após sair, perder o lugar ou a mesa fechar; dois pedidos simultâneos em mesas diferentes; privadas não contam (depende de T024).
- [x] T026 `publicSeat` em `internal/table/publicindex.go`, pedido em `sit` e devolvido em `unseat` e na saída da fila (`internal/table/commands.go`) (depende de T021, T025).
- [x] T027 Teste em `internal/table/publicindex_test.go`: só entram mesas públicas com pessoa sentada e conectada; somem ao cair a última e voltam com ela; pessoas e bots separados; `CanSit` com bot que cede o lugar; ordem de RF-013; privada nunca aparece (depende de T026).
- [x] T028 `Listing` e a lista em `internal/table/publicindex.go`, entregue por `syncPresence` em `internal/table/public.go` (depende de T027).
- [x] T029 Teste em `internal/table/registry_test.go`: `Load` desligado fecha as públicas, com placar final e endereço apagado, e mantém as privadas; falha de gravação devolve erro (depende de T028).
- [x] T030 Fechamento no `Load` em `internal/table/registry.go` (depende de T029).
- [x] T031 Resumo do convite: teste em `internal/table/registry_test.go` e código em `internal/table/registry.go` de visibilidade, `HostNickname` nulo em pública e `You.LostSeat` (depende de T030).

## Fase 4: API e contrato

Marco: tudo está disponível por HTTP e WebSocket, com os tipos do front gerados.

- [x] T032 [P] Teste em `internal/transport/clientip_test.go`: cabeçalho configurado, ausente e inválido; `X-Forwarded-For` ignorado; IPv6 em `/64`; IPv4 embutido em IPv6 (P9).
- [x] T033 `clientAddress` em `internal/transport/clientip.go` (depende de T032).
- [x] T034 Teste de contrato em `internal/transport/http_tables_test.go`: `GET /api/config`, `GET /api/tables` ligado, vazio e desligado, e todos os códigos novos de `POST /api/tables`, `GET /api/tables/{code}` e `POST /api/tables/{code}/seat` de `contracts/http-api.md`; nenhuma resposta tem endereço, id de convidado ou a palavra bloqueada (depende de T031, T033).
- [x] T035 Teste de contrato em `internal/transport/message_test.go` e `internal/transport/ws_test.go`: `table.visibility`, `seat_lost` seguido do fechamento `4403`, `not_allowed_in_public`, e vazamento conforme `contracts/ws-protocol.md` (depende de T031).
- [x] T036 DTOs em `internal/transport/message.go` e códigos em `internal/transport/errors.go` (depende de T034, T035).
- [x] T037 Handlers e rota em `internal/transport/http_tables.go` e `internal/transport/router.go`, `seat_lost` em `internal/transport/ws.go`, e `ClientIPHeader` ligado em `cmd/server/main.go` (depende de T009, T036).
- [x] T038 Regerar `web/src/generated/messages.ts` com o tygo (depende de T036).
- [x] T039 Teste em `internal/table/log_test.go`: criar, falhar ao gravar e fechar mesa pública não escrevem o endereço em log (depende de T037).

## Fase 5: Achar, criar e entrar

Marco: uma pessoa abre uma mesa a todos, e outra a acha no Início e senta.

- [x] T040 [P] `SeatDots`, com teste, em `web/src/shared/components/SeatDots.tsx` e `SeatDots.module.css` (`design/components.md#seatdots`).
- [x] T041 `api.openTables` em `web/src/shared/api/client.ts` (com a mesa de `seated_elsewhere` no `ApiError`) e `useOpenTables`, com consulta a cada 3 s, em `web/src/shared/api/queries.ts` (depende de T038).
- [x] T042 [P] Textos dos erros novos em `web/src/features/lobby/errors.ts` (depende de T038).
- [x] T043 Teste em `web/src/features/lobby/components/OpenTables.test.tsx`: linha com pessoas e bots, "Sentar" e "Cheia", filtro, ordem do servidor mantida, e estados carregando, vazia, vazia pelo filtro e erro com "Tentar de novo" (depende de T040, T041).
- [x] T044 `web/src/features/lobby/components/OpenTables.tsx` e `OpenTables.module.css` (`design/screens/home.md`) (depende de T043).
- [x] T045 Seção em `web/src/features/lobby/HomePage.tsx`, com teste em `HomePage.test.tsx`: some com `publicTables` falso, e um erro na lista não atrapalha o convite (`design/screens/home.md`) (depende de T044).
- [x] T046 [P] "Quem pode entrar" em `web/src/features/lobby/CreateTablePage.tsx`, com teste em `CreateTablePage.test.tsx`: "Só com o link" já escolhida, oculto quando desligada, erros de nome e de limite (`design/screens/create-table.md`) (depende de T042).
- [x] T047 [P] Mesa pública em `web/src/features/lobby/JoinTablePage.tsx`, com teste em `JoinTablePage.test.tsx`: texto sem convite, apelido bloqueado, aviso de lugar perdido e link para a mesa em que a pessoa já está (`design/screens/join-table.md`) (depende de T042).

## Fase 6: Mesa pública na tela

Marco: na mesa, cada um vê só o que pode fazer e entende o que mudou.

- [x] T048 Teste em `web/src/features/table/tableStore.test.ts`: `seat_lost` encerra sem reconectar; ganhar o `host` gera o aviso uma vez, e não na primeira visão (depende de T038).
- [x] T049 `seat_lost` e aviso de `host` em `web/src/features/table/tableStore.ts` (depende de T048).
- [x] T050 Teste em `web/src/features/table/TablePage.test.tsx`: `host` de mesa pública sem "Fechar mesa" nem "Remover", com bots e silenciar; mesa privada como antes; avisos na tela (depende de T049).
- [x] T051 Controles por visibilidade e avisos em `web/src/features/table/TablePage.tsx`, com `PlayerDialog` no lugar de `RemovePlayerDialog`, e ida a "Entrar na mesa" ao perder o lugar (`design/screens/table.md`) (depende de T050).

## Fase 7: Fechamento

- [x] T052 Ligar as mesas públicas, com tempos curtos, em `web/playwright.config.ts`, e escrever `web/e2e/public-tables.spec.ts`: uma pessoa cria e senta; a outra a acha na lista, senta sem convite, e jogam uma mão; `host` passa ao sair; lugar perdido por ausência; no celular e no computador (depende de T045, T046, T047, T051).
- [x] T053 [P] `CLIENT_IP_HEADER=True-Client-IP` nos dois serviços de `render.yaml`, com um comentário de por que `PUBLIC_TABLES` não está lá (depende de T037).
- [x] T054 Rodar os roteiros 1 e 2 do `quickstart.md` no navegador, nas duas composições (depende de T052).
- [x] T055 Atualizar "Situação" e "Comandos úteis" em `CLAUDE.md` e o status em `docs/roadmap.md` (depende de T054).
- [x] T056 Rodar todas as checagens do CI (Go com `-race` e banco, golangci-lint, sqlc, tygo, ESLint, Prettier, tsc, Vitest, Playwright, imagem Docker) e conferir a Definição de Pronto em `spec.md` (depende de T053, T055).

**Fora destas tarefas**, como condições para ligar em produção: a resposta do advogado registrada em `docs/` e a conferência de `True-Client-IP` no Render (`quickstart.md`, "Antes de ligar em produção").

## Dependências

- Fase 1 → Fase 2 → Fase 3 → Fase 4 → Fases 5 e 6 → Fase 7.
- As fases 5 e 6 não dependem entre si: a 5 mexe em `features/lobby`, a 6 em `features/table`.
- Na fase 1, o banco (T001 a T003) e o filtro e a configuração (T004 a T009) são trilhas separadas.
- As fases 2 e 3 são quase todas em sequência, porque escrevem em `public_test.go`, `publicindex_test.go` e `commands.go`.
- T038 (tipos gerados) vem antes de toda tarefa de front, menos T040.

## Exemplo de execução em paralelo

```
T001 (migrations_test.go), T004 (wordfilter_test.go) e T006 (rules_test.go) no começo
T032 (clientip_test.go) a qualquer momento
T040 (SeatDots) a qualquer momento
T046 (CreateTablePage) e T047 (JoinTablePage) depois de T042
```
