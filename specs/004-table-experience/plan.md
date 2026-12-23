# Plano de Implementação: Experiência da mesa

**Branch**: `feat/table-experience` | **Data**: 2026-12-23 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/004-table-experience/spec.md`

## Resumo

A mesa ganha movimento, som, reações e "Últimas mãos", e a tela sempre termina no estado do servidor.

Abordagem:

- **Cenas no front**: quando chega um `table_state`, uma função pura (`planScene`) compara o anterior com o novo e devolve uma lista curta de quadros. Cada quadro é uma visão completa para desenhar, com duração, movimentos e sons. Depois do último quadro a tela desenha o próprio `table_state`, então o estado final é certo por construção.
- **Corte simples**: estado novo da mão, ação do jogador, aba escondida, reconexão ou mudança de tamanho jogam a cena fora.
- **GSAP só para mover**: os movimentos usam `transform` e `opacity` em elementos que o React já desenhou no lugar final. Sem GSAP ("reduzir movimento") os quadros continuam, e o ritmo é o mesmo.
- **Servidor**: folga antes do relógio quando há cartas novas, pausa entre mãos conforme o final, comando `react` com limite, `playerId` público por mesa e `handNet` no resultado.
- **Nada no banco**: reações são passageiras; "Últimas mãos" vive na página; som e silenciados, no aparelho.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, golang.org/x/text v0.45.0; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9. Nova no front, já prevista na arquitetura: GSAP 3.15.1 (E1)
**Armazenamento**: PostgreSQL 18.7, sem migration nesta entrega; `localStorage` para som e silenciados
**Testes**: `go test -race ./...` (`testing/synctest` para folga e pausas); Vitest 5.1.2 (`planScene` é pura); Playwright 1.66.1
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: 95% dos quadros em até 20 ms na distribuição com 6 jogadores e no pagamento, num celular intermediário real; animar só `transform` e `opacity`
**Restrições**: `internal/poker` e `internal/bot` intocados; a tela termina no último `table_state`; a cena do final cabe na pausa do servidor; sem regra de poker no front; textos em pt-BR
**Escala/escopo**: 1 comando e 1 mensagem novos, 4 valores de configuração, 1 tela, 1 dependência

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `react`, `reaction`, `dealGrace`, `handNet`, `planScene`. Português só na tela.
- [x] **Dúvidas com opções + texto livre.** As de produto foram feitas no `/specify`. O usuário está ausente e delegou as restantes; cada uma está em `research.md`.
- [x] **1. O servidor decide.** Folga, pausa, limite de reações e ganho da mão são do servidor. O front só muda a hora de mostrar.
- [x] **2. Carta escondida não trafega.** Nenhum campo novo leva carta. Corrige um vazamento que já existia (E9), com teste antes do código.
- [x] **3. Fichas se conservam.** Nenhuma mudança em pilhas ou livro. `handNet` é só leitura.
- [x] **4. O motor é puro.** `internal/poker` não muda.
- [x] **5. Ficha não tem valor real.** Sem efeito.
- [x] **6. O jogo vem antes da animação.** É o centro do desenho (E2, E3).
- [x] **Restrições adicionais.** Um processo só; GSAP justificado em `research.md`.
- [x] **Fluxo de desenvolvimento.** Teste antes do código na visão do jogador; `-race` em tudo; sem migration.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

### Documentos desta feature (`specs/004-table-experience/`)

```
├── spec.md
├── plan.md              # este arquivo
├── research.md          # E1–E12, telas e divergências design × spec
├── data-model.md        # Rules, Player, Scene, HandSummary, armazenamento local
├── quickstart.md        # roteiro manual, comparação com o protótipo e medição
├── contracts/ws-protocol.md
└── tasks.md             # gerado pelo /tasks
```

### Código-fonte (raiz do repositório)

`+` marca arquivo novo.

```
internal/table/
├── rules.go                DealGrace, FoldPause, ShowdownPause, RunoutStreetPause, ReactionInterval
├── clock.go                folga na primeira vez depois de cartas novas
├── bots.go                 o tempo de pensar soma a folga
├── lifecycle.go            pausa conforme o final; pilhas iniciais e donos das cartas da mão
├── reactions.go            + React: lista fechada, limite, envio a todos
├── view.go                 GraceRemaining, HandNet, PlayerID; cartas só para quem as recebeu
└── *_test.go
internal/transport/         message.go, ws.go, errors.go, http_tables.go e testes
cmd/server/config.go        DEAL_GRACE, FOLD_PAUSE, RUNOUT_STREET_PAUSE, REACTION_INTERVAL
web/src/generated/messages.ts   regerado pelo tygo
web/src/features/table/
├── scene.ts                + planScene: anterior + novo → quadros (pura)
├── useScenePlayer.ts       + relógio dos quadros, sons, cortes
├── animations/playMotions.ts   + movimentos do quadro em GSAP
├── sound.ts                + os cinco sons, mudo e destravar no primeiro toque
├── mutedPlayers.ts         + silenciados por mesa no aparelho
├── handSummary.ts          + linha de "Últimas mãos" a partir do estado recebido
├── tableStore.ts           cena, reações, mãos
├── clock.ts                folga
├── TablePage.tsx           desenha o quadro atual
└── components/             + ReactionPicker, ReactionBubble, HandsPanel, PlayerDialog;
                              PlayerSeat, TableTop, PotDisplay, HostSeatDialog mudam
web/src/shared/components/PlayingCard.tsx   dim; + FlipCard.tsx
web/e2e/table-experience.spec.ts   +
.env.example, web/playwright.config.ts
```

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/table.md` | `/m/:code` | `features/table/TablePage.tsx` | PlayerSeat, PlayingCard, ChipStack, PotDisplay, ActionBar, Dialog (reusar); FlipCard, ReactionPicker, ReactionBubble, HandsPanel, PlayerDialog (criar) |

Fonte visual: `design/tokens.css` (cópia em `web/src/shared/styles/tokens.css`) e a seção Movimento de `design/design-system.md`.

## Fase 0: Pesquisa

Feita em `research.md` (E1–E12), sem `[NEEDS CLARIFICATION]`.

## Fase 1: Design & Contratos

Feita: `data-model.md`, `contracts/ws-protocol.md`, `quickstart.md`.

## Fase 2: Abordagem de Planejamento de Tarefas

O `/tasks` agrupa por capacidade: ritmo do servidor, reações e contrato no servidor, cenas, mesa animada, sons, reações no front, últimas mãos, fechamento. Em cada fase o teste vem antes. O contrato (Go → tygo) vem antes de qualquer tarefa de front.

## Rastreio de Complexidade

Sem violações.

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/`
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
