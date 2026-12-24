# Especificação de Feature: Landing page, marca e ícones

**Branch**: `feat/landing-page`
**Criado em**: 2026-12-24
**Status**: Rascunho
**Entrada**: descrição original do usuário: "Quero trazer o design novo do PokerBagres para o projeto e implementar a landing page, a marca e os ícones", com a lista "O que deve mudar" (marca, landing em "/", ícones e manifesto, prévia do link no WhatsApp e testes). As decisões técnicas dessa lista ficam para o `/plan`.

## Contexto

O site hoje abre numa tela que já serve para criar a mesa ou usar um convite, mas não explica o que é o PokerBagres a quem chega pelo link de um amigo. Também não tem símbolo próprio: a marca é texto, a aba do navegador não tem ícone e o link enviado no grupo aparece sem título, descrição nem imagem.

Três princípios guiam a entrega:

- **Jogar continua a um toque.** A página explica mais, mas criar a mesa e usar o convite seguem no topo.
- **Nada do que a página já faz se perde**, inclusive o que só aparece com configuração ligada.
- **A prévia do link não conta nada da mesa.** Ela é igual para qualquer mesa.

**Fica fora**: regras do jogo e bots; mudança no banco de dados; ligar qualquer configuração desligada; deploy; escolher o domínio; funcionar sem internet; a opção de revelar as mãos ao fim de cada mão, que terá spec própria depois desta.

**Depende de**: entrega 2. Convive com as entregas 5 a 8, ligadas ou não.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Matheus manda o link de uma mesa no grupo, e a conversa mostra a marca, uma frase que explica o site e a imagem da mesa. Bia ainda não conhece o PokerBagres e abre a página inicial. Vê "Poker com os amigos, sem valer dinheiro" e a mesa ilustrada, entende em três passos como funciona e confere que não precisa de conta nem de dinheiro. Cria a mesa dela ali mesmo. Na aba do navegador, e na tela inicial do celular se ela salvar o site, aparece o bagre de espadas.

### Cenários de aceitação

**Página inicial**

1. **Dado** alguém que abre "/" num computador de 1280x720 ou num celular de 390x844, **quando** a página termina de carregar, **então** "Criar mesa" e o campo do convite aparecem sem rolar.
2. **Dado** a página inicial, **quando** a pessoa a percorre, **então** encontra, nesta ordem: topo, abertura, "Do link à mesa em três passos", "O que tem na mesa", "Aqui a ficha é de mentira", "Perguntas curtas", fechamento e rodapé.
3. **Dado** qualquer "Criar mesa" da página, **quando** a pessoa o aciona, **então** vai para a criação de mesa.
4. **Dado** um link ou código de convite válido, **quando** a pessoa toca em "Entrar", **então** vai para aquela mesa.
5. **Dado** um texto que não é convite, **quando** a pessoa toca em "Entrar", **então** continua na página e vê "Não reconhecemos esse link ou código.", que some quando ela muda o texto.

**O que depende da configuração**

6. **Dado** contas, Sit & Go e ligas desligados, **quando** a página abre, **então** o topo tem só a marca e "Criar mesa".
7. **Dado** contas, Sit & Go ou ligas ligados, **quando** a página abre, **então** o topo é a barra das outras páginas, com as abas e a área da conta que estiverem ligadas.
8. **Dado** mesas públicas ligadas, **quando** a página abre, **então** "Mesas abertas" aparece logo depois da abertura. Desligadas, a seção não existe.
9. **Dado** uma entrada com o Google que falhou ou foi cancelada, **quando** a pessoa volta à página, **então** vê o mesmo aviso de hoje, sem precisar rolar.

**Acesso**

10. **Dado** alguém que navega só pelo teclado ou com leitor de tela, **quando** percorre a página, **então** passa apenas pelo que funciona: nenhuma peça de exemplo recebe foco nem é lida.
11. **Dado** alguém com "reduzir movimento" ligado, **quando** abre a página, **então** a mesa ilustrada já aparece pronta, sem animação.
12. **Dado** uma tela de 320 px de largura, **quando** a pessoa percorre a página, **então** não há rolagem lateral e nenhum texto fica cortado.

**Marca e ícones**

13. **Dado** qualquer página com a barra do topo ou a mesa no computador, **quando** ela abre, **então** a marca nova aparece no lugar do texto, lida como "PokerBagres".
14. **Dado** o site aberto, **quando** a pessoa olha a aba do navegador, **então** vê o bagre de espadas na versão simplificada.
15. **Dado** alguém que põe o site na tela inicial do celular, **quando** o ícone aparece, **então** é o do app, com o nome "PokerBagres" e sem o desenho cortado pela máscara do sistema.

**Prévia do link**

16. **Dado** o endereço público configurado, **quando** alguém envia o link da página inicial ou de uma mesa numa conversa, **então** a prévia tem título, descrição e a imagem de compartilhamento.
17. **Dado** o endereço público não configurado, **quando** alguém envia o link, **então** a prévia tem título e descrição, sem imagem quebrada.
18. **Dado** links de duas mesas diferentes, ou de uma mesa que não existe, **quando** são enviados, **então** as prévias são iguais, sem nome da mesa, jogadores ou código.

### Casos de borda

- **A configuração ainda não chegou ou falhou**: a página funciona como se tudo estivesse desligado. Criar mesa e o convite não dependem dela.
- **A configuração chega depois da página**: a troca do topo não tira a abertura do lugar a ponto de a pessoa tocar no botão errado.
- **Janela baixa ou texto ampliado**: a garantia do cenário 1 vale para os dois tamanhos citados. Fora deles a página rola, sem sobrepor conteúdo.
- **Barra com abas ou aviso de entrada no celular**: podem empurrar a abertura. O cenário 1 vale com tudo desligado, que é a situação de hoje em produção.
- **Host longo no exemplo de link**: quebra a linha dentro do balão, sem rolagem lateral.
- **Endereço público configurado de forma inválida**: o servidor recusa a configuração ao subir, com mensagem clara, em vez de publicar uma prévia quebrada.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Marca**

- **RF-001**: A marca nova (símbolo e nome) DEVE substituir o texto "PokerBagres" na barra do topo e na mesa, com o nome acessível "PokerBagres". Na barra, continua levando ao início.
- **RF-002**: O bagre das fichas e do verso das cartas NÃO DEVE mudar.

**Página inicial**

- **RF-003**: "/" DEVE mostrar as seções na ordem do cenário 2, com os textos do design.
- **RF-004**: A abertura DEVE ter "Criar mesa" como ação principal e o convite por link ou código como secundária, visíveis sem rolar em 1280x720 e 390x844 (com tudo desligado).
- **RF-005**: O convite DEVE aceitar os mesmos formatos e mostrar a mesma mensagem de erro de hoje.
- **RF-006**: O aviso do resultado da entrada com o Google DEVE continuar aparecendo, antes da abertura.
- **RF-007**: "Mesas abertas" DEVE aparecer logo depois da abertura só com mesas públicas ligadas, com o comportamento da entrega 5.
- **RF-008**: O topo DEVE ser marca e "Criar mesa" quando contas, Sit & Go e ligas estão desligados. Com qualquer um ligado, DEVE ser a barra atual, com as abas e a área da conta correspondentes.
- **RF-009**: A página DEVE dizer que é para maiores de 18 anos e que as fichas não têm valor real, sem compra, venda, saque ou prêmio.
- **RF-010**: O rodapé DEVE ter o link "Privacidade".
- **RF-011**: O exemplo de link DEVE usar o endereço em que o site está aberto e um código fictício no formato real.
- **RF-012**: A página NÃO DEVE conter depoimento, número de jogadores, avaliação ou selo, nem linguagem de aposta ou cassino, nem citar recurso desligado.

**Acesso e uso**

- **RF-013**: As peças de exemplo (mesa ilustrada, blinds, mensagem do grupo, apelido, bots, cartas, fichas, reações e telas do celular e do computador) DEVEM ser só ilustração: sem foco, sem ação e fora do leitor de tela.
- **RF-014**: Abrir a página inicial NÃO DEVE entrar em mesa nenhuma nem abrir conexão de jogo.
- **RF-015**: Textos e controles DEVEM ter contraste AA; o que se toca DEVE ter ao menos 44 px; o foco DEVE ser o contorno âmbar de 3 px.
- **RF-016**: Com "reduzir movimento", a página NÃO DEVE animar.
- **RF-017**: NÃO DEVE haver rolagem lateral a partir de 320 px de largura.

**Ícones**

- **RF-018**: O site DEVE ter ícone de aba, ícone para a tela inicial do iOS e ícones para Android, incluindo o que aceita máscara, todos da direção C, "Bagre de espadas".
- **RF-019**: O site DEVE se identificar ao ser salvo no aparelho com o nome "PokerBagres" e as cores do tema. NÃO DEVE funcionar sem internet nem guardar páginas.
- **RF-020**: Cada ícone e a identificação do site DEVEM ser entregues com o tipo de conteúdo correto, para o navegador não os recusar.

**Prévia do link**

- **RF-021**: A resposta de "/" e do link de uma mesa DEVE trazer título e descrição já no conteúdo entregue pelo servidor, sem depender de o aplicativo de conversa executar a página.
- **RF-022**: Com o endereço público configurado, a prévia DEVE trazer também a imagem de compartilhamento, com endereço completo. Sem ele, a imagem DEVE ser omitida.
- **RF-023**: O endereço da imagem NÃO DEVE vir de dado enviado por quem faz o pedido.
- **RF-024**: A prévia do link de uma mesa DEVE ser genérica e idêntica para qualquer código, existente ou não, sem nome da mesa, jogadores ou código.
- **RF-025**: A documentação de configuração e de publicação DEVE explicar o endereço público e o que acontece sem ele.

### Entidades-chave

Nenhuma. A entrega não guarda dado novo. O único valor novo é de configuração, o endereço público do site (`publicUrl`), vazio por padrão.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Definida pelo usuário em "Pronto quando" e "Testes" do pedido:

- [x] `go test -race ./...`, `golangci-lint` e `pnpm --dir web` com `test`, `lint`, `typecheck` e `e2e` passam.
- [x] A landing foi comparada com o design em 1280 px e 390 px, com capturas de tela.
- [x] As diferenças em relação ao design estão listadas, com o motivo.
- [x] Testes automáticos cobrem: convite válido e inválido; "Mesas abertas" ligada e desligada; abas conforme a configuração; peças de exemplo fora do teclado.
- [x] Testes automáticos cobrem: tipo de conteúdo dos ícones e da identificação do site; prévia de "/" e do link de uma mesa sem dados da mesa.
- [x] Os testes que procuravam "Criar mesa" foram limitados à abertura e continuam conferindo o mesmo que antes.
- [x] `.env.example`, `render.yaml` e `docs/deploy.md` explicam o endereço público.

---

## Divergências em relação ao design

A spec vence. Cada uma volta na lista final de diferenças.

- **Código de exemplo**: o design mostra `[SEU DOMÍNIO]/m/7K2Q`; a página usa o endereço atual e um código de 8 caracteres (RF-011).
- **Topo**: o design só tem marca e "Criar mesa"; com contas, Sit & Go ou ligas, vale a barra atual (RF-008).
- **"Mesas abertas" e aviso de entrada**: não estão na landing do design; permanecem (RF-006 e RF-007).

---

## Esclarecimentos

### Sessão 2026-12-24

- P: A opção de revelar as mãos no fim entra nesta entrega? → R: Não. Terá spec e branch próprias, depois da landing.
- P: O que ela revela? → R: As cartas de todos, inclusive de quem desistiu e de quem ganhou sem mostrar, só depois que a mão acaba. Muda os RF-015, RF-019 e RF-025 da spec 001.
- P: Em quais mesas? → R: Só nas mesas privadas por link, à escolha de quem cria.

---

## Checklist de Revisão

### Qualidade do conteúdo

- [x] Sem detalhes de implementação (linguagens, frameworks, APIs), fora os comandos de teste que o usuário pôs na Definição de Pronto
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
