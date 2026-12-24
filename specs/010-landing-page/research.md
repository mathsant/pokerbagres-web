# Pesquisa: Landing page, marca e ícones

## L1. De onde vem o endereço da imagem

- **Decisão**: configuração `PUBLIC_URL` (ex.: `https://pokerbagres.example`), vazia por padrão. Só origem: `https`, ou `http` em `localhost`; com caminho, busca ou outro esquema, o servidor não sobe.
- **Justificativa**: `og:image` exige URL absoluta. O cabeçalho `Host` é dado de quem pede (RF-023).
- **Alternativas**: `Host` (recusada pela spec); `RENDER_EXTERNAL_URL` (prende o código a um provedor e não serve para domínio próprio).

## L2. Como a página recebe a imagem

- **Decisão**: ao montar o roteador, o servidor lê o `index.html`, insere as etiquetas antes de `</head>` e serve sempre esses bytes. O endereço é escapado com `html.EscapeString`.
- **Justificativa**: uma vez só, sem template e sem depender do caminho pedido. Assim é impossível a prévia de `/m/:code` diferir da de `/`.
- **Sem `og:url`**: apontá-la para "/" faria alguns aplicativos trocarem o link da mesa pelo do início, e apontá-la para a mesa repetiria o código.

## L3. Tipo do manifesto

- **Decisão**: o servidor define `application/manifest+json` para `.webmanifest`.
- **Justificativa**: o Go não conhece essa extensão, e a imagem de produção não tem `mime.types`. O arquivo sairia como `text/plain` e, com `nosniff`, pode ser recusado. `.svg`, `.png` e `.jpg` já vêm na tabela do Go.

## L4. Ícones

- **Decisão**: arquivos gerados uma vez dos artboards `IconKit` (favicon), `AppIcon`, `AppIconMaskable` e `ShareImage`, com o Chromium do Playwright, e versionados em `web/public/`.
- **Justificativa**: a pasta `web-public/` citada no pedido não veio no export. Os desenhos são os mesmos.
- **Alternativa**: gerar no build (traria um navegador para o build por arquivos que quase nunca mudam).

## L5. Escala das mesas ilustradas

- **Decisão**: desenho em tamanho fixo (1440×692 e 390×844) com `transform: scale`, medido por `ResizeObserver`, como no design. A altura vem de `aspect-ratio`, então a página não pula.
- **Alternativa**: dividir `100cqw` por `1440px` em CSS (ainda sem suporte em todos os navegadores).

## L6. Peças de exemplo

- **Decisão**: componente `Sample`, um `div` com `aria-hidden` e `inert`, e só `span` dentro, nunca `button` ou `input`.
- **Justificativa**: um lugar só garante o RF-013.

## L7. Topo

- **Decisão**: enquanto a configuração não chega, ou se ela falha, vale o topo simples. Com contas, Sit & Go ou ligas, entra a `TopBar`.
- **Consequência aceita**: com algum ligado, no celular, a página desce cerca de 45 px quando a configuração chega. "Criar mesa" tem 60 px e fica acima do convite, então o toque não cai em outro botão. Em produção tudo está desligado e nada se move.

## Telas do catálogo e divergências

Cobre `landing` e a marca de `table`. As divergências conhecidas estão na spec; as da implementação, no `quickstart.md`.

## L8. Modo do manifesto

- **Decisão**: `display: browser`. Salvo na tela inicial, o site abre no navegador.
- **Justificativa**: como aplicativo separado, no iOS ele teria cookies próprios, e o link do grupo abriria no navegador com outra sessão: a pessoa perderia o lugar na mesa.
