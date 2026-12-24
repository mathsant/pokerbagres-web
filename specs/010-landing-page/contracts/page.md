# Contrato: página e arquivos estáticos

## `GET /`, `GET /m/{code}` e qualquer rota do front

`200`, `text/html; charset=utf-8`, `Cache-Control: no-cache`. O corpo é **idêntico** em todas as rotas, exista a mesa ou não.

Sempre no `<head>`:

| Etiqueta | Valor |
|---|---|
| `title` | PokerBagres |
| `og:title` | PokerBagres: poker com os amigos, sem valer dinheiro |
| `description`, `og:description` | Crie a mesa, mande o link no grupo e cada um entra só com um apelido. |
| `og:type`, `og:site_name`, `og:locale` | `website`, `PokerBagres`, `pt_BR` |

Só com `PUBLIC_URL`: `og:image` (`{PUBLIC_URL}/og.jpg`), `og:image:width` (1200), `og:image:height` (630) e `og:image:alt`.

Nunca: `og:url`, nome da mesa, jogadores ou código.

## Arquivos

| Caminho | Content-Type |
|---|---|
| `/favicon.svg` | `image/svg+xml` |
| `/apple-touch-icon.png` (180), `/icon-192.png`, `/icon-512.png`, `/icon-maskable-512.png` | `image/png` |
| `/og.jpg` (1200×630) | `image/jpeg` |
| `/manifest.webmanifest` | `application/manifest+json` |

Manifesto: `name` e `short_name` "PokerBagres", `lang` `pt-BR`, `start_url` `/`, `display` `browser`, `background_color` e `theme_color` `#0E1118`, ícones 192 e 512 (`any`) e 512 (`maskable`).
