# Plano de Implementação: Landing page, marca e ícones

**Branch**: `feat/landing-page` | **Data**: 2026-12-24 | **Spec**: [spec.md](./spec.md)
**Entrada**: especificação de feature em `specs/010-landing-page/spec.md`

## Resumo

Uma página inicial que explica o site, a marca nova, os ícones e a prévia do link.

Abordagem:

- **A landing é só front.** `HomePage` continua dona do convite, do aviso de entrada e de "Mesas abertas", e ganha as seções novas, que são estáticas.
- **As ilustrações são componentes parados**, montados com `PlayingCard`, `ChipStack`, `MiniTable` e os tokens. Nenhuma usa a `TablePage` ou WebSocket.
- **O servidor só acrescenta a imagem da prévia.** Título e descrição são fixos no `index.html`. Com `PUBLIC_URL`, o servidor insere `og:image` uma vez, ao subir. A mesma página serve a todos os caminhos, então a prévia não tem como citar uma mesa.

## Contexto Técnico

<!-- Esta seção é lida pelo update-agent-context.sh para atualizar o CLAUDE.md do projeto. -->

**Linguagem/versão**: Go 1.27 (`toolchain go1.27.5`); TypeScript 6.0.3 estrito no front, Node 26.15.1
**Dependências principais**: chi v5.5.0, coder/websocket v1.8.17, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, tygo v0.2.21, go-oidc v3.22.0, golang.org/x/oauth2 v0.38.0, golang.org/x/crypto, golang.org/x/text; React 19.3.1, Vite 8.4.5, React Router 8.5.5, Zustand 5.1.0, TanStack Query 5.108.9, GSAP 3.15.1. Nenhuma nova
**Armazenamento**: PostgreSQL 18.7, sem mudança
**Testes**: `go test -race ./...` com Postgres; Vitest 5.1.2; Playwright 1.66.1
**Plataforma-alvo**: servidor Linux (container no Render); navegadores de celular e computador
**Tipo de projeto**: web (backend Go + SPA embutida no mesmo binário)
**Metas de performance**: imagem da prévia abaixo de 300 KB, para o WhatsApp a carregar
**Restrições**: `PUBLIC_URL` vazia por padrão, e sem ela a prévia sai sem imagem; `internal/poker`, `internal/bot` e o banco intocados; sem service worker; textos em pt-BR
**Escala/escopo**: 1 valor de configuração, 1 tela, 3 componentes novos de ilustração e marca, 6 arquivos de ícone e imagem, 1 manifesto

## Verificação da Constituição

**Inicial (antes da Fase 0)**

- [x] **Idioma do código: inglês.** `HeroTable`, `PublicURL`; textos da tela em pt-BR.
- [x] **Dúvidas com opções + texto livre.** Respondidas no `/specify`.
- [x] **1. O servidor decide.** Nenhuma regra nova. As ilustrações são texto fixo.
- [x] **2. Carta escondida não trafega.** A prévia é igual para toda mesa, com teste.
- [x] **3. Fichas se conservam.** Nada muda.
- [x] **4. O motor é puro.** Nada muda.
- [x] **5. Ficha não tem valor real.** A página diz isso; sem linguagem de aposta.
- [x] **6. O jogo vem antes da animação.** As cenas da mesa não mudam.
- [x] **Restrições adicionais.** Um processo, nenhuma dependência.
- [x] **Fluxo de desenvolvimento.** `-race`; teste antes do código no servidor e no convite.

**Pós-design (após a Fase 1)**: mantida, sem violações.

## Estrutura do Projeto

`+` marca arquivo novo. Os testes ficam ao lado de cada arquivo.

```
cmd/server/config.go, main.go                PUBLIC_URL
internal/transport/router.go                 página com og:image; tipo do manifesto
internal/transport/static_test.go            +
web/index.html                               descrição, prévia, ícones, manifesto
web/public/                                  + favicon.svg, apple-touch-icon.png, icon-192.png,
                                               icon-512.png, icon-maskable-512.png, og.jpg,
                                               manifest.webmanifest
web/src/shared/components/Brand.tsx          +
web/src/shared/components/TopBar.tsx         marca
web/src/features/table/TablePage.tsx         marca
web/src/features/lobby/HomePage.tsx          topo, abertura e seções
web/src/features/landing/
├── HeroTable.tsx, .module.css               + mesa ilustrada (computador)
├── PhoneTable.tsx, .module.css              + mesa em pé, na moldura de celular
├── Sample.tsx                               + envolve o que é só ilustração
└── LandingSections.tsx, landing.module.css  + seções depois da abertura
web/src/shared/styles/tokens.css             cópia dos tokens novos
web/e2e/landing.spec.ts                      +
.env.example, render.yaml, docs/deploy.md
```

### Telas → rotas e componentes

| Tela | Rota | Página | Componentes |
|---|---|---|---|
| `design/screens/landing.md` | `/` | `HomePage.tsx` | Brand, HeroTable (criar); TopBar, Button, TextInput, MiniTable, PlayingCard, Chip, ChipStack, BotBadge (reusar) |
| `design/screens/table.md` | `/m/:code` | `TablePage.tsx` | Brand |

Fonte visual: `design/tokens.css`, com seis tokens novos.

## Fase 0: Pesquisa

Ver [research.md](./research.md).

## Fase 1: Design & Contratos

[data-model.md](./data-model.md), [contracts/page.md](./contracts/page.md) e [quickstart.md](./quickstart.md).

## Fase 2: Abordagem de Planejamento de Tarefas

Servidor e arquivos estáticos primeiro, porque não dependem da tela. Depois a marca, a landing e, no fim, e2e, comparação com o design e documentação. Teste antes do código onde há comportamento; a parte visual é conferida por captura.

## Rastreio de Complexidade

Sem violações.

## Progresso

- [x] Fase 0: pesquisa completa (`research.md`)
- [x] Fase 1: design completo (`data-model.md`, `contracts/`, `quickstart.md`, `CLAUDE.md`)
- [x] Fase 1: telas mapeadas contra `design/`
- [x] Verificação da Constituição: inicial aprovada
- [x] Verificação da Constituição: pós-design aprovada
- [x] Nenhum `[NEEDS CLARIFICATION]` restante
