# Especificação de Feature: Temas da mesa

**Branch**: `feat/table-themes`
**Criado em**: 2026-12-24
**Status**: Pronta para o `/plan`
**Entrada**: descrição original do usuário: "Faz o design-import do caminho […] nela contem os temas novos e designs novos de mesas, ambiente e cartas. Depois disso abra um spec pra implementarmos"

## Contexto

Hoje toda mesa tem a mesma aparência: fundo escuro, feltro verde-petróleo e verso vinho. Esta entrega deixa cada pessoa montar a sua, com 8 cenários, 8 mesas e 6 versos de carta, ou escolher uma das 7 combinações prontas.

O que guia as escolhas:

- **É gosto pessoal.** Cada um vê a sua escolha. Ela não aparece para os outros nem muda o jogo.
- **O jogo vem primeiro.** Escolher tema não faz ninguém perder a vez, e nenhum tema atrapalha a leitura da mesa.
- **Quem não mexe não percebe.** O padrão é a mesa de hoje.

**Fica fora**: tema escolhido por quem cria a mesa e visto por todos; guardar a escolha na conta ou levá-la para outro aparelho; temas pagos, com fichas ou desbloqueados; enviar imagem própria; trocar fichas, frente das cartas, cadeiras, placas, cores dos botões ou sons; mudar a aparência das páginas fora da mesa, inclusive a mesa ilustrada da landing e as miniaturas de mesa; animação nos cenários.

**Depende de**: entregas 2 e 4, já prontas.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Rafa está numa mesa com os amigos e abre "Personalizar". Toca em "Arraiá", e a prévia mostra a festa junina com a mesa e o verso de chita. Troca só o verso para "Cordel" e toca em "Usar na mesa". No meio disso chega a vez dele: um aviso mostra o tempo que resta, ele volta à mesa, já com o tema novo, e joga. Bia, na mesma mesa, continua vendo a mesa de sempre. Na semana seguinte, no mesmo celular, a mesa do Rafa já abre com o tema dele.

### Cenários de aceitação

**Abrir e escolher**

1. **Dado** alguém na mesa, jogando ou assistindo, **quando** procura a personalização, **então** encontra "Personalizar" no topo da mesa no computador e no "Menu" no celular.
2. **Dado** alguém que nunca escolheu, **quando** abre a tela, **então** ela mostra selecionados Noite de torneio, Clássica e Bagre.
3. **Dado** a tela aberta, **quando** a pessoa toca num cenário, numa mesa ou num verso, **então** só essa parte muda na prévia, e a mesa de verdade continua igual.
4. **Dado** a tela aberta, **quando** a pessoa toca numa combinação pronta, **então** as três partes mudam, e a combinação fica marcada.
5. **Dado** uma combinação marcada, **quando** a pessoa troca uma das partes, **então** a combinação deixa de estar marcada, a não ser que o resultado seja igual a outra combinação pronta.
6. **Dado** a tela aberta, **quando** a pessoa toca em "Sortear", **então** as três partes mudam para outras, diferentes das que estavam.
7. **Dado** a tela aberta, **quando** a pessoa toca em "Voltar ao padrão" ("Padrão" no celular), **então** a prévia volta a Noite de torneio, Clássica e Bagre.

**Aplicar**

8. **Dado** uma escolha na prévia, **quando** a pessoa toca em "Usar na mesa", **então** a mesa passa a usá-la, o botão diz "Pronto, já está na mesa" e a tela continua aberta.
9. **Dado** uma escolha não aplicada, **quando** a pessoa fecha a tela, **então** a mesa fica como estava, e na próxima abertura a tela mostra o tema em uso.
10. **Dado** um tema aplicado, **quando** a pessoa recarrega, entra em outra mesa ou volta outro dia no mesmo navegador, **então** a mesa já aparece com ele.
11. **Dado** um tema aplicado por uma pessoa, **quando** os outros olham a mesa, **então** nada mudou para eles.

**Durante a mão**

12. **Dado** a tela aberta, **quando** chega a vez da pessoa, **então** aparece "Sua vez", com o tempo que resta e o botão "Voltar à mesa", e o som da vez toca se estiver ligado.
13. **Dado** o aviso "Sua vez", **quando** a pessoa toca em "Voltar à mesa", **então** a tela fecha e ela pode agir; a escolha não aplicada é descartada.
14. **Dado** o aviso "Sua vez", **quando** a vez passa, porque o tempo acabou, **então** o aviso some e a tela continua aberta.
15. **Dado** uma animação em andamento na mesa, **quando** um tema é aplicado, **então** a mão segue sem reiniciar, repetir ou perder nada.

**Mesas de todo tipo**

16. **Dado** um tema aplicado, **quando** a pessoa joga em mesa privada, pública, "Só contas", Sit & Go ou liga, **então** ele aparece em todas.

### Casos de borda

- **Armazenamento bloqueado** (janela privada, por exemplo): o tema vale até a página ser recarregada; nada quebra e não há mensagem de erro.
- **Escolha guardada que não existe mais ou está corrompida**: cada parte inválida volta ao padrão, e as válidas ficam.
- **Arte que ainda não carregou ou falhou**: a mesa continua jogável e legível, com o fundo e as cores básicas do tema; nunca fica em branco.
- **Duas abas abertas**: a outra aba usa o tema novo quando for recarregada.
- **A mesa fecha, a partida acaba ou a pessoa é removida com a tela aberta**: ela vê o mesmo aviso que veria na mesa.
- **A conexão cai com a tela aberta**: escolher e aplicar continuam funcionando; o aviso de reconexão aparece.
- **Girar o celular ou mudar o tamanho da janela**: a tela troca de composição sem perder a escolha da prévia.
- **Tela baixa** (celular deitado): a prévia pode encolher, mas "Usar na mesa", "Fechar" e o aviso "Sua vez" continuam alcançáveis.
- **Carta virada**: o verso escolhido nunca indica qual é a carta, e o leitor de tela continua dizendo "Carta virada".
- **"Reduzir movimento" ligado**: a troca de tema é imediata, sem transição.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Catálogo**

- **RF-001**: O sistema DEVE oferecer os 8 cenários, as 8 mesas, os 6 versos e as 7 combinações prontas do catálogo do design, com os nomes de lá.
- **RF-002**: Cenário, mesa e verso DEVEM ser independentes: qualquer combinação dos três é válida.
- **RF-003**: Todos os temas DEVEM estar disponíveis para qualquer pessoa, convidada ou com conta, sem gastar fichas.

**Tela "Personalizar mesa"**

- **RF-004**: "Personalizar" DEVE estar disponível na mesa para quem joga e para quem assiste, no topo no computador e no "Menu" no celular.
- **RF-005**: A tela DEVE mostrar uma prévia com o cenário, a mesa e o verso escolhidos, atualizada a cada toque. A prévia usa jogadores e cartas de exemplo, nunca os da mesa real.
- **RF-006**: A tela DEVE indicar a opção selecionada em cada parte, e a combinação pronta quando as três partes batem com ela.
- **RF-007**: A tela DEVE oferecer "Sortear", que troca as três partes por outras, e a volta ao padrão. Os dois mudam só a prévia.
- **RF-008**: A mesa DEVE mudar só com "Usar na mesa". Fechar sem aplicar descarta a escolha, sem pedir confirmação.
- **RF-009**: A tela DEVE dizer que a escolha é individual: "Só você vê. Cada um na mesa escolhe a sua."

**Durante a mão**

- **RF-010**: Com a tela aberta, a pessoa DEVE continuar na mesa: não perde o lugar, e o tempo dela corre como sempre.
- **RF-011**: Quando for a vez da pessoa, ou se já for ao abrir a tela, DEVE aparecer "Sua vez" com o tempo que resta e "Voltar à mesa", visível sem rolar. O aviso não cobre "Usar na mesa" nem "Fechar", e some quando a vez passa.
- **RF-012**: Aplicar um tema NÃO DEVE interromper, repetir ou atrasar a mão, as animações, os sons ou o relógio.

**Guardar**

- **RF-013**: A escolha aplicada DEVE ficar guardada no navegador e valer em todas as mesas abertas nele, até ser trocada.
- **RF-014**: A escolha NÃO DEVE ser enviada ao servidor nem aos outros jogadores.
- **RF-015**: Valor guardado inválido DEVE ser trocado pelo padrão só na parte inválida.

**Aparência da mesa**

- **RF-016**: O tema DEVE valer em toda mesa de jogo, no computador e no celular: o cenário no fundo, a mesa na borda, no feltro e na lateral, e o verso em toda carta virada, inclusive durante as animações.
- **RF-017**: Posições, tamanhos, placas, fichas, frente das cartas, botões e textos da mesa NÃO DEVEM mudar com o tema.
- **RF-018**: Com o padrão, a mesa DEVE continuar igual à de hoje.
- **RF-019**: Com uma mesa que não seja a Clássica, todo texto sobre o feltro DEVE ter contraste de pelo menos 4,5:1. Com um cenário que não seja o Noite de torneio, o mesmo vale para todo texto sobre o cenário. Se faltar, o sistema reforça o fundo atrás do texto, sem trocar as cores do tema.
- **RF-020**: Em qualquer tema, o anel da vez, o destaque da mão vencedora e os lugares vazios DEVEM continuar distinguíveis do feltro e da borda, com contraste de pelo menos 3:1 em relação ao que está ao lado, exceto onde o padrão de hoje já não chega a isso.
- **RF-021**: Na mesa em pé do celular, a borda de cada tema DEVE manter o desenho sem distorção visível, como nas prévias do design.

**Peso**

- **RF-022**: Abrir uma mesa DEVE baixar só as artes do tema em uso. As outras são baixadas só ao abrir "Personalizar mesa".
- **RF-023**: Enquanto as artes não chegam, a mesa DEVE ser jogável e cumprir o RF-019.

**Acesso**

- **RF-024**: A tela DEVE funcionar só com teclado e com leitor de tela: opções com nome e estado, foco dentro da tela enquanto aberta e de volta ao botão de origem ao fechar, e os avisos "Sua vez" e "Pronto, já está na mesa" anunciados.
- **RF-025**: Os textos novos DEVEM estar em pt-BR, e todo alvo de toque DEVE ter pelo menos 44 px de altura.

### Entidades-chave

- **Scene**: um cenário do catálogo: `id`, nome e o ponto da arte que fica no centro no celular.
- **TableStyle**: uma mesa do catálogo: `id`, nome, cores do feltro e cor da lateral.
- **CardBack**: um verso do catálogo: `id` e nome.
- **ThemePreset**: uma combinação pronta: nome e um `scene`, um `table` e um `cardBack`.
- **TableTheme**: a escolha da pessoa: `scene`, `table` e `cardBack`. Fica só no navegador.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

- [ ] **Fluxo completo**: um teste no navegador, em 390 e em 1440 px, abre "Personalizar", escolhe cenário, mesa e verso, aplica, vê a mesa mudar, recarrega e confere que o tema ficou. Outro prova que a segunda pessoa da mesma mesa não vê mudança.
- [ ] **Vez durante a escolha**: um teste no navegador abre a tela, recebe a vez, vê "Sua vez" com o tempo, volta à mesa e age.
- [ ] **Legibilidade**: um teste automático confere o RF-019 em cada cenário e em cada mesa, e capturas em 390 e 1440 px de cada cenário, de cada mesa e das 7 combinações foram revisadas, sem texto difícil de ler.
- [ ] **Peso**: um teste prova que abrir a mesa baixa só as artes do tema em uso.
- [ ] **Fluidez**: num celular intermediário real, com o cenário mais pesado, pelo menos 95% dos quadros levam até 20 ms na distribuição com 6 jogadores e no pagamento do pote. Aparelho, navegador e números ficam registrados na pasta da spec.
- [ ] **Padrão intacto**: capturas da mesa padrão antes e depois da entrega, em 390 e 1440 px, são iguais, fora o botão "Personalizar".
- [ ] **Checagens verdes**: `go test -race ./...`, `golangci-lint`, `pnpm --dir web` com `test`, `lint`, `typecheck` e `e2e`, e o CI do PR passam.

---

## Divergências em relação ao design

A spec vence. O design não mostra:

- **por onde se entra** na tela: RF-004;
- **a vez do jogador** com a tela aberta: RF-011;
- **reforço atrás dos textos**: medindo as cores do design, o rótulo "Pote" e o aviso ficam entre 4,26:1 e 4,49:1 no centro do feltro em Sinuca, Palhinha, Pedra portuguesa, Azulejo e Couro de vaqueiro. O RF-019 pede ajuste nesses casos;
- **o contraste da Clássica**, que é de 3,27:1 nos mesmos textos. Fica como está, por decisão do usuário;
- **a arte da mesa em pé**, que só aparece montada nas prévias. O pacote traz apenas a arte deitada, e o `/plan` decide como chegar ao RF-021.

A tela abre no design com o Boteco selecionado, como exemplo. Aqui ela abre com o tema em uso.

---

## Esclarecimentos

### Sessão 2026-12-24

- P: Onde a escolha fica guardada? → R: No aparelho, igual para convidado e conta.
- P: Por onde se abre a tela? → R: Só dentro da mesa: topo no computador, "Menu" no celular.
- P: O que acontece quando chega a vez da pessoa com a tela aberta? → R: Aviso "Sua vez" com o tempo e um botão para voltar à mesa.
- P: O que é primordial para estar pronto? → R: Fluxo completo testado, legibilidade em todos os temas, sem perda de fluidez nem peso, padrão intacto e checagens verdes.
- P: A mesa atual não chega a 4,5:1. O que vence, o contraste ou o padrão intacto? → R: 4,5:1 só nos temas novos; o padrão fica como hoje.

### Definido ao escrever a spec, a partir do design e do que já foi decidido

- O catálogo entra inteiro nesta entrega, porque as artes já vieram prontas.
- Aplicar não fecha a tela, e fechar sem aplicar descarta a escolha sem perguntar, como nos artboards.
- O tema vale só na mesa de jogo, porque o design só o mostra ali.
- Todos os temas são livres, porque ficha não pode comprar nada fora do jogo.

---

## Checklist de Revisão

### Qualidade do conteúdo

- [x] Sem detalhes de implementação (linguagens, frameworks, APIs), fora os comandos de teste da Definição de Pronto
- [x] Focado em valor para o usuário e necessidades de negócio
- [x] Escrito para stakeholders não-técnicos
- [x] Todas as seções obrigatórias preenchidas

### Completude dos requisitos

- [x] Nenhum marcador `[NEEDS CLARIFICATION]` remanescente
- [x] Requisitos são testáveis e não-ambíguos
- [x] Critérios de sucesso são mensuráveis
- [x] Escopo está claramente delimitado
- [x] Dependências e premissas identificadas
- [x] Definição de Pronto preenchida, com critérios objetivos e verificáveis (não vagos)
