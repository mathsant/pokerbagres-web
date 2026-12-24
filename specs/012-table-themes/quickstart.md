# Quickstart: Temas da mesa

## Automático

```bash
docker compose up -d db
pnpm --dir web test
pnpm --dir web e2e
```

Para refazer as mesas em pé depois de mudar uma arte deitada:

```bash
node web/scripts/portrait-tables.js
```

## À mão

```bash
pnpm --dir web build
BOT_THINK_MIN=100ms BOT_THINK_MAX=200ms go run ./cmd/server
```

1. Crie uma mesa com bots e sente. A mesa é a de sempre.
2. Abra "Personalizar" (no celular, dentro de "Menu"). Toque numa combinação pronta: só a prévia muda.
3. Toque em "Usar na mesa" e feche. A mesa mudou.
4. Recarregue: o tema continua. Em outro navegador, a mesma mesa está no padrão.
5. Abra a tela de novo e espere a vez: aparece "Sua vez" com o tempo. "Voltar à mesa" deixa jogar.
6. Passe pelos 8 cenários e pelas 8 mesas, em pé e deitado, e leia o topo, o pote, as apostas e o aviso.
7. "Voltar ao padrão" e "Usar na mesa": a mesa de sempre.

## Fluidez (celular real)

Siga a medição de `specs/004-table-experience/quickstart.md` com a combinação "Boteco", que tem o cenário mais pesado. O critério é o mesmo: 95% dos quadros em até 20 ms.

| Aparelho | Navegador | Momento | Quadros | p95 (ms) | Até 20 ms |
|---|---|---|---|---|---|
| | | distribuição, 6 jogadores | | | |
| | | pagamento do pote | | | |

Sem chave de configuração: vale assim que o deploy sair, no padrão para todos.
