# PokerBagres: pacote de partida

O repositório já foi criado a partir do `sdd-kit`, com o `CLAUDE.md` preenchido e o plugin `stripe` desligado. Abra o Claude Code na raiz do projeto e siga a ordem abaixo.

## Ordem dos comandos

```
/constitution   Use docs/brief/constitution.md. Os princípios já foram validados por mim.
/architecture   Projeto novo. Use docs/brief/architecture.md como resposta às suas perguntas; pergunte só o que faltar.
/localdev       Só PostgreSQL, em Docker.
/design-import  docs/brief/design
/specify        Use docs/brief/spec-001-poker-engine.md. Tipo feat, slug poker-engine.
/plan
/tasks
/analyze
/implement
```

## O que tem aqui

| Arquivo | Para quê |
|---|---|
| `constitution.md` | Princípios do projeto |
| `architecture.md` | Stack, pastas e convenções |
| `spec-001-poker-engine.md` | Descrição da primeira entrega |
| `design/` | Fontes do design, no formato que o `/design-import` lê |
| `reference/engine.js` e `engine.test.js` | Motor do protótipo e testes. Servem de conferência, não para portar linha a linha |
| `reference/prototype.html` | Protótipo jogável. Referência de animações, tempos e bots |

O plano completo, com regras de fichas e roadmap, está no documento "PokerBagres: plano do MVP".
