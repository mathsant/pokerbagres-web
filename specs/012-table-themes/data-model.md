# Modelo de dados: Temas da mesa

Tudo no front. O servidor não muda.

## Catálogo (`catalog.ts`, fixo)

| Tipo | Campos |
|---|---|
| `Scene` | `id`, `name`, `focus` (posição horizontal da arte no celular), `art` |
| `TableStyle` | `id`, `name`, `felt` (claro, médio, escuro), `edge` (lateral), `art`, `portrait` (vazio na Clássica, que não usa arte na mesa) |
| `CardBack` | `id`, `name`, `art` |
| `ThemePreset` | `name` e as três partes de `TableTheme` |

Os ids, nomes, cores e combinações são os de `design/assets/themes/themes.json`. Um teste compara os dois.

## `TableTheme` (a escolha)

| Campo | Padrão | Regra |
|---|---|---|
| `scene` | `tournament-night` | id de cenário do catálogo |
| `table` | `classic` | id de mesa do catálogo |
| `cardBack` | `bagre` | id de verso do catálogo |

Cada campo inválido volta ao padrão sem afetar os outros.

## Estados na tela

- **Em uso**: `themeStore.theme`. Muda só com "Usar na mesa".
- **Rascunho**: estado local de `CustomizeTable`. Começa igual ao em uso e some ao fechar.
- **Aplicado**: verdadeiro logo depois de "Usar na mesa"; volta a falso em qualquer nova escolha.
