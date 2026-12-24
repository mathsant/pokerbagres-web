# Quickstart: Landing page, marca e ícones

## Automático

```bash
docker compose up -d db
TEST_DATABASE_URL=postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable go test -race ./...
pnpm --dir web test
pnpm --dir web e2e
```

## À mão

Com `PUBLIC_URL=http://localhost:8080` no `.env`, gere o front (`pnpm --dir web build`) e suba o servidor (`go run ./cmd/server`).

1. Abra `http://localhost:8080` em 1280 e em 390 px e compare com `design/screens/landing.md`.
2. Confira o ícone na aba do navegador, com tema claro e escuro.
3. `curl -s http://localhost:8080/m/7K2QM9XA | grep og:` mostra título, descrição e imagem, sem nada da mesa.

## Depois do deploy

- [ ] `PUBLIC_URL` preenchida no Render (`docs/deploy.md`).
- [ ] Link de uma mesa mandado no WhatsApp mostra a imagem. O WhatsApp guarda a prévia: para testar de novo, mude o link (`?v=2`).
- [ ] "Adicionar à tela de início" no Android e no iPhone mostra o ícone. O atalho abre no navegador, não como app separado (`research.md`, L8).

## Diferenças em relação ao design

| Onde | Design | Site | Motivo |
|---|---|---|---|
| Link de exemplo | `[SEU DOMÍNIO]/m/7K2Q` | Endereço atual e `7K2Q-M9XA` | Formato real do código (RF-011) |
| Topo | Marca e "Criar mesa" | Barra das outras telas, com contas, Sit & Go ou ligas | RF-008. No celular a barra é mais alta, e a página desce cerca de 45 px quando a configuração chega (`research.md`, L7) |
| "Mesas abertas" e aviso de entrada | Não aparecem | Continuam, quando se aplicam | RF-006 e RF-007 |
| Fichas | Bagre acima do número | Só o número | O componente de ficha do site já é assim, e o pedido era não mudá-lo |
| Bots, de 761 a 1000 px | Um bot sairia da tela | O degrau entre eles diminui | O design só cobre 1280 e 390 px |
| Celular da ilustração, de 761 a 1000 px | Invadiria a faixa de feltro | Usa o tamanho do celular | Idem |
| Marca do topo, leque de cartas e fichas, até 360 px | Não desenhado | Menores | Caber em 320 px |
| Ícones | Pasta `web-public/` citada no pedido | Gerados das folhas do design | A pasta não veio na exportação |
