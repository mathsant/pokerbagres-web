# Plano de Implementação: Revelar as mãos no fim

**Branch**: `feat/reveal-hands` | **Data**: 2026-12-24 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/011-reveal-hands/spec.md`

## Resumo

Uma opção da mesa privada que, no fim de cada mão, mostra as cartas de todos.

Abordagem:

- **O motor só responde depois do fim.** `Hand.DealtHands()` devolve as mãos de todos, e nada enquanto a mão corre. A visão do jogador (`Hand.View`), que também alimenta os bots, não muda.
- **A mesa decide se inclui.** Só a mesa com `revealHands` põe essas mãos na visão, num campo novo do fim da mão. Sem a opção, o campo nem aparece na mensagem.
- **O front desenha a partir desse campo**, e não dos lugares: quem saiu já não tem lugar quando a mão acaba.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, go-oidc v3.22.0, golang.org/x/oauth2 v0.38.0, golang.org/x/crypto, golang.org/x/text; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1. Nenhuma nova
**Armazenamento**: PostgreSQL 18.7, uma coluna nova em `tables` (migration 00009)
**Testes**: `go test -race ./...` com Postgres; Vitest 5.1.2; Playwright 1.66.1
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: nenhuma nova; no fim da mão, até 6 mãos a mais por mensagem
**Restrições**: `internal/bot` intocado; `Hand.View` sem mudança; nada revelado antes do fim da mão; textos em pt-BR
**Escala/escopo**: 1 opção, 1 coluna, 1 campo novo no fim da mão, 3 telas

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `revealHands`, `DealtHands`; textos da tela em pt-BR.
- [x] **Dúvidas com opções + texto livre.** Respondidas no `/specify`.
- [x] **1. O servidor decide.** O servidor aceita ou recusa a opção, avalia as mãos e envia os nomes prontos para traduzir.
- [x] **2. Carta escondida não trafega.** Durante a mão nada muda. Depois do fim, a regra desta mesa é que todos podem ver, e todos foram avisados. Há teste da visão, da mensagem e do registro.
- [x] **3. Fichas se conservam.** Nenhum valor muda.
- [x] **4. O motor é puro.** `DealtHands` só lê o estado da mão.
- [x] **5. Ficha não tem valor real.** Só mesas com fichas da mesa.
- [x] **6. O jogo vem antes da animação.** A cena termina no estado do servidor, que já traz tudo.
- [x] **Restrições adicionais.** Nenhuma dependência nova.
- [x] **Fluxo de desenvolvimento.** Teste antes do código no motor e na visão do jogador.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
internal/poker/dealt.go                      + DealtHands
db/migrations/00009_add_reveal_hands.sql     +
db/queries/tables.sql                        CreateTable com a coluna (gera internal/db)
internal/table/store.go, pgstore.go          NewTable, TableRecord
internal/table/registry.go                   CreateConfig, Summary, recusa
internal/table/table.go, public.go           campo da mesa; resumo do convite
internal/table/lifecycle.go                  pausa quando todos desistem
internal/table/view.go                       HandView.Revealed
internal/transport/message.go, http_tables.go, errors.go   (gera web/src/generated)
web/src/features/lobby/CreateTablePage.tsx, JoinTablePage.tsx, errors.ts
web/src/features/table/TablePage.tsx, scene.ts, handSummary.ts, handName.ts
web/src/features/table/components/RevealedLabel.tsx, .module.css   + nome da mão junto da placa
web/src/features/table/components/HandCards.tsx, PlayerSeat.tsx, HandsPanel.tsx
web/e2e/reveal-hands.spec.ts                 +
```

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/create-table.md` | `/new` | `CreateTablePage.tsx` | segmentos já usados na tela |
| `design/screens/join-table.md` | `/m/:code` | `JoinTablePage.tsx` | nenhum novo |
| `design/screens/table.md` | `/m/:code` | `TablePage.tsx` | HandCards, PlayerSeat (reusar); RevealedLabel (criar) |

Fonte visual: `design/tokens.css`, sem token novo.

## Fase 0: Pesquisa

Ver [research.md](./research.md).

## Fase 1: Design & Contratos

[data-model.md](./data-model.md), [contracts/protocol.md](./contracts/protocol.md) e [quickstart.md](./quickstart.md).

## Fase 2: Abordagem de Planejamento de Tarefas

Do centro para fora: motor, mesa e banco, mensagens, criar e entrar, mesa no front, e2e. Em cada fase, o teste vem antes. Os testes de vazamento são escritos junto com a visão, porque são o critério principal da Definição de Pronto.

## Rastreio de Complexidade

Sem violações.

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/`
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
