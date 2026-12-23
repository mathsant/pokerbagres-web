# Quickstart: Experiência da mesa

## Subir

```bash
docker compose up -d db
go run ./cmd/server
pnpm --dir web install && pnpm --dir web dev   # http://localhost:5173
```

No celular, na mesma rede: `http://<ip do computador>:5173`.

## Roteiro 1: comparação com o protótipo

Abra `docs/brief/reference/prototype.html` ao lado da mesa. Confira cada linha no computador **e** no celular e marque as duas colunas.

| # | O que conferir | Computador | Celular |
|---|---|---|---|
| 1 | Blinds saem da frente dos jogadores | [ ] | [ ] |
| 2 | Distribuição: do dealer, girando, duas voltas; som de carta | [ ] | [ ] |
| 3 | Só as próprias cartas viram | [ ] | [ ] |
| 4 | Aposta: fichas vão à frente; som de ficha | [ ] | [ ] |
| 5 | Passar: som de batida | [ ] | [ ] |
| 6 | Desistir: cartas vão ao centro e somem | [ ] | [ ] |
| 7 | Fim da rodada: apostas vão juntas ao pote | [ ] | [ ] |
| 8 | Flop, turn e river: chegam viradas e giram uma a uma | [ ] | [ ] |
| 9 | Showdown: abre uma pessoa por vez; as cartas crescem | [ ] | [ ] |
| 10 | Mão vencedora brilha, as outras escurecem; som de vitória se foi você | [ ] | [ ] |
| 11 | Pote vai ao vencedor, e só então a pilha sobe | [ ] | [ ] |
| 12 | Botão do dealer desliza na mão seguinte | [ ] | [ ] |
| 13 | Som "sua vez" | [ ] | [ ] |
| 14 | Relógio esvazia e muda de cor na reserva | [ ] | [ ] |

Aprovado por: ____________ em ____/____/______

## Roteiro 2: o que o protótipo não tem

1. **Folga**: sendo o primeiro a agir depois do flop, os botões aparecem na hora e o relógio fica cheio uns 2,5 s.
2. **All-in antes do flop**: as cartas abrem, a mesa vira rua por rua, e nada mostra o vencedor antes da última carta (aviso, pilhas, placar, painel de novo stack).
3. **Corte**: aja no meio da animação; ela pula para o final.
4. **Aba escondida**: troque de aba; só "sua vez" toca. Ao voltar, a mesa está no estado atual.
5. **Reduzir movimento**: ligue no sistema; nada se desloca, e o ritmo é o mesmo.
6. **Mudo**: toque em "Som", recarregue; continua "Mudo".
7. **Reações**: mande uma; o botão volta em 3 s. Toque na placa da pessoa, "Silenciar reações", e recarregue: continua silenciada.
8. **Últimas mãos**: confira cartas, ganho e a mão de quem abriu. Recarregue: a lista começa vazia.

## Medição de fluidez (celular real)

1. Ligue a depuração USB, abra a mesa no Chrome do celular e, no computador, `chrome://inspect` → **inspect**.
2. Numa mesa de 6 lugares com 5 bots, cole no console e jogue 3 mãos até o showdown:

```js
(() => {
  const d = []; let last = performance.now(), on = true
  const tick = (t) => {
    if (document.querySelector('[data-scene]')) d.push(t - last)
    last = t
    if (on) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
  window.stopFps = () => { on = false; d.sort((a, b) => a - b)
    return { frames: d.length, p95: d[Math.floor(d.length * 0.95)], ok: d.filter((x) => x <= 20).length / d.length } }
})()
```

3. Rode `stopFps()`. O critério é `ok >= 0.95`.

| Aparelho | Navegador | Quadros | p95 (ms) | Até 20 ms |
|---|---|---|---|---|
| _a preencher_ | | | | |

## Testes automáticos

```bash
go test -race ./internal/table ./internal/transport ./cmd/server
pnpm --dir web test
pnpm --dir web e2e          # inclui web/e2e/table-experience.spec.ts
```
