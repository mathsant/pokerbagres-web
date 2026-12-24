# Pesquisa: Temas da mesa

## R1. Onde a escolha fica

- **Decisão**: store Zustand lida do `localStorage` uma vez, quando a página carrega, como já faz o som (`sound.ts`).
- **Justificativa**: vale para convidado e conta, e `readStored`/`writeStored` já toleram armazenamento bloqueado. Ler só ao carregar dá de graça o caso das duas abas.
- **Alternativas**: conta no servidor (recusada na spec); cookie, que iria ao servidor a cada pedido.

## R2. O padrão

- **Decisão**: C0, M0 e V0 continuam no CSS e no SVG embutido de hoje. Os arquivos `tournament-night.svg`, `classic.svg` e `bagre.svg` servem só às miniaturas.
- **Justificativa**: os arquivos são parecidos, mas não idênticos (`design/design-system.md`). O RF-018 pede a mesa igual, e quem não escolhe nada também não baixa nada.
- **Alternativas**: usar os arquivos em tudo, com menos caminhos no código e o padrão levemente diferente.

## R3. Artes como arquivos

- **Decisão**: SVGs em `web/src/features/table/themes/art/`, importados com `?url&no-inline` e mostrados como fundo CSS ou `<img>`.
- **Justificativa**: sem `no-inline`, o Vite embute no JavaScript todo arquivo com menos de 4 KB, e os versos seriam baixados por todos, contra o RF-022. Como imagem, os ids repetidos entre os SVGs não se chocam e o navegador os trata como uma camada pronta durante as animações. A política de conteúdo do servidor já aceita imagens do próprio site.
- **Alternativas**: SVG embutido no React (ids em conflito, mais elementos por quadro); PNG ou WebP (maiores e sem nitidez em tela densa).

## R4. Mesa em pé

- **Decisão**: `web/scripts/portrait-tables.js` lê as sete artes deitadas e grava as em pé, num plano de 900×1500 com raio 400, na escala do plano do celular (360×600, raio 160). Os retângulos são refeitos com a mesma distância da borda. Os motivos são recolocados ao longo da borda, com espaçamento próximo do original e um número que fecha a sequência de cores. As ondas da pedra portuguesa são refeitas com o mesmo perfil e comprimento.
- **Justificativa**: o pacote não trouxe essa arte. Girar e esticar deformaria motivos e largura da borda (RF-021).
- **Alternativas**: pedir a arte ao Claude Design (para a entrega por algo que se calcula); desenhar a borda em CSS (não reproduz os motivos).

## R5. Contraste

- **Decisão**: cada texto solto ganha `background` e um contorno da mesma cor, vindos de três variáveis: sobre o feltro, sobre o cenário e nas bordas, onde o texto pode cair em qualquer um dos dois. As variáveis só têm cor quando a parte correspondente não é a padrão. Sobre o feltro, a cor escura do próprio feltro a 55%; nas outras, `#0E1118` a 82%.
- **Justificativa**: a 82%, o pior fundo possível, branco puro, ainda dá mais de 4,5:1 com todos os textos da mesa. A prova não depende de onde o texto cai na arte. No padrão a cor é transparente, então nada muda de lugar nem de aparência.
- **Alternativas**: sombra no texto, que não dá para medir; escurecer as artes, que muda o tema.

## R6. A prévia

- **Decisão**: `ThemePreview` monta `TableTop`, `PlayerSeat`, `HandCards` e `PotDisplay` com dados fixos e reduz tudo com `transform: scale`.
- **Justificativa**: o pacote não trouxe as imagens da prévia, e uma cópia da mesa sairia de sincronia. Os componentes já recebem tudo por parâmetro.
- **Cuidado**: a prévia fica fora do elemento que o tocador de animações vasculha. Dentro dele, a animação da mesa mexeria nas cartas de exemplo.

## R7. A tela por cima da mesa

- **Decisão**: a tela é um diálogo irmão da mesa, que fica `inert` enquanto ela está aberta. A mesa continua montada.
- **Justificativa**: a conexão, a cena, o som da vez e o relógio não são interrompidos (RF-010, RF-012), e `inert` prende o foco sem código próprio.
- **Alternativas**: uma rota, que desmontaria a mesa e fecharia a conexão.

## R8. Verso

- **Decisão**: um contexto React com o endereço da arte. Sem ele, `PlayingCard` desenha o Bagre.
- **Justificativa**: o verso aparece dentro de `FlipCard`, `HandCards` e `TableTop`. Passar por parâmetro mudaria os três. A landing não fornece o contexto e continua igual.

## Telas cobertas e divergências

`customize-table` inteira e `table` com temas. As divergências estão na spec. Uma a mais, da implementação: as miniaturas de mesa e de combinação, que no design são imagens prontas, são montadas com a arte deitada inclinada por CSS. No celular deitado, as combinações prontas aparecem com miniaturas menores.
