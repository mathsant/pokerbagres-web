# Front-end

Aplicação de página única em React e TypeScript. Mostra o que o servidor manda e pede ações: não tem regra de poker nem decide quem ganhou.

- **Versão**: `version` em `web/package.json`. As mudanças estão no [changelog](CHANGELOG.md).
- **Como manter esta documentação**: [Versões e documentação](../versioning.md).

| Documento | O que tem |
|---|---|
| Este | Tecnologias, pastas, rotas, estilo, build e testes |
| [Dados e estado](state.md) | Chamadas à API, cache, conexões, store e `localStorage` |
| [Mesa](table.md) | Layout, animações, sons, relógio e temas |
| [Páginas e componentes](components.md) | O que cada um faz |

As telas aprovadas, os componentes e os tokens do design ficam em [`design/`](../../design/).

## Tecnologias

| Tecnologia | Para quê |
|---|---|
| React 19 e TypeScript estrito | Interface |
| Vite | Servidor de desenvolvimento e build |
| React Router | Rotas |
| TanStack Query | Dados da API HTTP |
| Zustand | Estado da mesa ao vivo, som e tema |
| GSAP | Animações da mesa e do show da resenha |
| Three.js | Cenas 3D do show da resenha, em um arquivo separado do build |
| CSS Modules | Estilo por componente |
| Vitest e Testing Library | Testes de unidade e de componente |
| Playwright | Testes no navegador |

As versões exatas estão em `web/package.json`.

## Pastas

| Pasta | O que tem |
|---|---|
| `web/src/app` | Entrada, provedores e rotas |
| `web/src/features/landing` | Partes da página inicial |
| `web/src/features/lobby` | Início, mesas, criar mesa, entrar na mesa e textos de erro |
| `web/src/features/table` | A mesa ao vivo |
| `web/src/features/recap` | Resenha da noite, a imagem e o show 3D dela |
| `web/src/features/account` | Entrada, cadastro, senha e privacidade |
| `web/src/features/wallet` | Carteira e ajustes da conta |
| `web/src/features/sitgo` | Sit & Go |
| `web/src/features/league` | Ligas |
| `web/src/shared` | API, componentes comuns, formatos e estilo |
| `web/src/generated` | Tipos gerados do Go. Não edite |
| `web/src/test` | Ajudas dos testes |
| `web/public` | Ícones, manifesto e imagem da prévia |
| `web/e2e` | Testes do Playwright, com Google e e-mail simulados |

Uma parte (`features/x`) guarda as suas páginas, os seus `components/` e o seu estilo. O que duas ou mais partes usam vai para `shared`.

## Rotas

| Caminho | Página | Observação |
|---|---|---|
| `/` | `HomePage` | Também para qualquer caminho desconhecido |
| `/tables` | `TablesPage` | As mesas abertas e "Criar mesa" |
| `/new` | `TablesPage` | A mesma página, com a janela de criar mesa aberta |
| `/m/:code` | `TableRoute` | Decide entre a mesa, o convite e o resultado |
| `/sit-and-go` | `SitAndGoPage` | |
| `/sit-and-go/:code` | `SitAndGoResultPage` | |
| `/league` | `LeaguesPage` | |
| `/league/:id` | `LeaguePage` | |
| `/league/invite/:code` | `LeagueInvitePage` | |
| `/league/result/:code` | `LeagueResultPage` | |
| `/wallet` | `WalletPage` | |
| `/login` | `LoginPage` | |
| `/register` | `RegisterPage` | |
| `/forgot-password` | `ForgotPasswordPage` | |
| `/signup` | `SignupPage` | Escolha do apelido, depois do Google ou do e-mail |
| `/privacy` | `PrivacyPage` | |

Os caminhos fazem parte do contrato: convites e links já enviados dependem deles.

**`/m/:code`** consulta o convite e mostra:

| Situação | O que aparece |
|---|---|
| A pessoa tem lugar ou espera um | `TablePage` |
| O Sit & Go acabou | Vai para `/sit-and-go/:code` |
| A partida de liga acabou | Vai para `/league/result/:code` |
| Qualquer outra | `JoinTablePage`, que também explica mesa cheia, fechada ou inexistente |

Todas as páginas ficam dentro de `Shell`, que inclui o `SitAndGoWatcher`: ele leva a pessoa à mesa quando a partida dela começa.

**`/tables` e `/new`** são a mesma página, que não é remontada entre um e outro. Por isso o voltar do navegador, recarregar e a volta da entrada funcionam com a janela. Fechar a janela leva a `/tables`.

**Voltar para onde estava**: as páginas de entrada recebem `returnTo`. `safeReturnTo` só aceita páginas do próprio site. A lista se repete no servidor, em `account.SafeReturnTo`: mude as duas juntas.

## Recursos desligados

`GET /api/config` diz o que está ligado. A interface esconde o que não está: abas, botões, formas de entrada e opções ao criar uma mesa. Quem decide mesmo assim é o servidor.

## Estilo

- `shared/styles/tokens.css` tem cores, espaços, raios, sombras e tempos. É cópia de `design/tokens.css`: mude os dois juntos.
- `global.css` tem o que vale para tudo.
- Cada componente tem o seu `.module.css`.
- As páginas usam unidades de contêiner (`cqw`), a partir da classe `page-root`.
- A mesa tem duas composições, uma para computador e outra para celular. Veja [Mesa](table.md#layout).
- Áreas de toque têm ao menos 44 px.
- `prefers-reduced-motion` desliga os movimentos.

## Convenções

- **Código em inglês; textos da interface em português.**
- **Nenhuma regra de poker.** Botões e limites vêm de `you.legal`.
- **Nenhum valor corrigido em silêncio.** Um valor digitado fora do limite é recusado com uma explicação.
- **Tipos do servidor** vêm de `generated/messages.ts`. Não os escreva à mão.
- **Fichas** são mostradas com `formatChips`: 15.000.
- **Acessibilidade**: rótulos em tudo que se aciona, avisos em `role="status"`, foco visível e uso completo pelo teclado.
- **Links** entre partes usam o React Router. Só a ida ao Google sai da aplicação.

Funções comuns, em `shared/`:

| Função | O que faz |
|---|---|
| `formatChips`, `parseChips`, `formatNet` | Fichas: `15.000`, o caminho de volta e com sinal |
| `formatCode`, `codeFromInvite`, `inviteUrl` | Código do convite: `7K2Q-M9XA`, a partir de um link ou texto, e o link |
| `formatWait`, `formatTime`, `formatWhen`, `formatDay` | Esperas e datas |
| `copyText` | Copia para a área de transferência |
| `readStored`, `writeStored` | `localStorage` que nunca lança erro |
| `useCountdown`, `useElapsed` | Quanto falta, ou quanto passou, de um tempo vindo do servidor |
| `handsWonColumn` | Coluna "Mãos ganhas" das tabelas de jogadores |
| `safeReturnTo`, `withReturnTo` | Volta depois da entrada |

## Desenvolvimento

```bash
pnpm --dir web install
pnpm --dir web dev         # :5173, com /api e /ws indo para o servidor em :8080
pnpm --dir web build       # confere os tipos e gera web/dist/app
pnpm --dir web format      # Prettier
```

O servidor Go embute `web/dist/app`. Depois de um build, basta reiniciá-lo para ver o front em `:8080`.

Quando os tipos do Go mudarem, gere-os de novo:

```bash
go run github.com/gzuidhof/tygo@v0.2.21 generate
```

## Testes

```bash
pnpm --dir web test        # Vitest, com jsdom
pnpm --dir web lint
pnpm --dir web typecheck
pnpm --dir web e2e         # build e Playwright; precisa do banco no ar
```

Os testes ficam ao lado do arquivo que testam. As ajudas de `src/test` são `renderPage` e `mockFetch`, uma conta pronta e estados de mesa.

O Playwright sobe três processos: o servidor em `:8090`, com tempos curtos e tudo ligado, um Google simulado em `:8091` e um e-mail simulado em `:8092` (SMTP em `:8093`).

| Arquivo em `web/e2e` | O que joga |
|---|---|
| `private-table.spec.ts` | Uma mesa privada, da criação ao fechamento |
| `table-bots.spec.ts` | Bots completando a mesa |
| `table-experience.spec.ts` | Animações, reações, som e últimas mãos |
| `typed-bet.spec.ts` | Valor digitado |
| `reveal-hands.spec.ts` | Mãos reveladas |
| `no-rebuy.spec.ts` | Mesa sem reentrada, do início ao campeão |
| `night-recap.spec.ts` | Resenha, show, imagem e link depois de fechar |
| `table-comforts.spec.ts` | Volume, relógio, mãos ganhas e a imagem, no computador e no celular |
| `table-themes.spec.ts` | Temas |
| `public-tables.spec.ts` | Mesa pública, ausência e troca de quem cuida dos bots |
| `accounts-wallet.spec.ts` | Contas e fichas da carteira |
| `email-login.spec.ts` | Cadastro, senha esquecida e ligação com o Google |
| `sit-and-go.spec.ts` | Da fila ao prêmio |
| `leagues.spec.ts` | Do convite ao campeão |
| `tables-page.spec.ts` | Página "Mesas" e janela de criar mesa: foco, voltar, larguras e entrada |
| `landing.spec.ts` | Página inicial, ícones, prévia e acessibilidade |

O CI roda lint, Prettier, tipos, testes, build e Playwright.
