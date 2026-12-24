# Plano de Implementação: Temas da mesa

**Branch**: `feat/table-themes` | **Data**: 2026-12-24 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/012-table-themes/spec.md`

## Resumo

Cada pessoa escolhe o cenário, a mesa e o verso das cartas numa tela aberta de dentro da mesa. A escolha fica no navegador.

Abordagem:

- **Só front.** O servidor não sabe do tema: nenhuma mensagem, tabela ou rota muda.
- **O padrão não passa por código novo.** Noite de torneio, Clássica e Bagre continuam desenhados como hoje. As artes entram só quando a parte é outra, e por isso o padrão não pode mudar sem querer.
- **As artes são arquivos de imagem**, baixados quando aparecem, nunca embutidos no JavaScript.
- **A mesa em pé tem arte própria**, gerada das deitadas por um script que redistribui os motivos na borda.
- **A prévia usa os componentes da mesa**, com jogadores de exemplo. Ela mostra o que a pessoa vai ver.
- **O reforço de contraste é uma cor atrás do texto**, transparente no padrão.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: TypeScript 6.0.3 estrito no front, Node 26.15.1; Go 1.27 (`toolchain go1.27.5`) sem mudança
**Dependências principais**: React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1; no servidor, chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21. Nenhuma nova
**Armazenamento**: `localStorage` do navegador; PostgreSQL 18.7 sem mudança
**Testes**: Vitest 5.1.2; Playwright 1.66.1; `go test -race ./...` com Postgres
**Plataforma-alvo**: navegadores de celular e computador; servidor Linux (container no Render)
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: até 3 artes baixadas ao abrir a mesa; 95% dos quadros em até 20 ms num celular intermediário
**Restrições**: servidor intocado; padrão igual ao de hoje; textos em pt-BR; contraste de 4,5:1 nos temas novos
**Escala/escopo**: 1 tela nova, 8 cenários, 8 mesas, 6 versos, 7 combinações

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** Ids do catálogo e nomes em inglês; textos da tela em pt-BR.
- [x] **Dúvidas com opções + texto livre.** Respondidas no `/specify`.
- [x] **1. O servidor decide.** O tema não toca em regra, tempo ou ação.
- [x] **2. Carta escondida não trafega.** O verso é o mesmo para toda carta virada, e a prévia só usa dados de exemplo.
- [x] **3. Fichas se conservam.** Nenhum valor muda.
- [x] **4. O motor é puro.** Não muda.
- [x] **5. Ficha não tem valor real.** Os temas são livres.
- [x] **6. O jogo vem antes da animação.** Aplicar um tema não remonta a mesa nem a cena em andamento.
- [x] **Restrições adicionais.** Nenhuma dependência nova.
- [x] **Fluxo de desenvolvimento.** Sem mudança em motor, carteira ou visão do jogador.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
web/scripts/portrait-tables.js                   + gera as mesas em pé
web/src/features/table/themes/art/               + scenes, tables, tables-portrait, card-backs
web/src/features/table/themes/catalog.ts         + catálogo, combinações e padrão
web/src/features/table/themes/themeStore.ts      + escolha em uso, guardada no navegador
web/src/features/table/themes/look.ts            + estilos da página para um tema
web/src/features/table/components/CustomizeTable.tsx, .module.css   + a tela
web/src/features/table/components/ThemePreview.tsx, .module.css     + prévia
web/src/features/table/components/ThemeOption.tsx, .module.css      + miniatura com nome
web/src/features/table/components/TableTop.tsx   borda e feltro do tema
web/src/features/table/components/PotDisplay, RevealedLabel, TournamentBar, seat (.module.css)   reforço de contraste
web/src/features/table/TablePage.tsx, .module.css   botão, tela e tema
web/src/shared/components/PlayingCard.tsx, cardBack.ts   verso por contexto
web/src/shared/styles/tokens.css                 anéis das miniaturas
web/e2e/table-themes.spec.ts                     +
```

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/customize-table.md` | `/m/:code`, por cima da mesa | `CustomizeTable.tsx` | ThemePreview, ThemeOption (criar); Button (reusar) |
| `design/screens/table.md` | `/m/:code` | `TablePage.tsx` | TableTop, PlayingCard, PotDisplay (ajustar) |

`Scene`, `TableSurface` e `CardBack` do inventário não viram componentes próprios: são o fundo da página, camadas de `TableTop` e o verso de `PlayingCard`, que já existem. Fonte visual: `design/tokens.css`.

## Fase 0: Pesquisa

Ver [research.md](./research.md).

## Fase 1: Design & Contratos

[data-model.md](./data-model.md), [contracts/theme-storage.md](./contracts/theme-storage.md) e [quickstart.md](./quickstart.md).

## Fase 2: Abordagem de Planejamento de Tarefas

Primeiro as artes e o catálogo, depois a mesa desenhada com tema, depois a tela, e por fim os testes no navegador e as capturas. Em cada fase, o teste vem antes.

## Rastreio de Complexidade

Sem violações.

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/`
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
