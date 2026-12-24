# Especificação de Feature: Revelar as mãos no fim

**Branch**: `feat/reveal-hands`
**Criado em**: 2026-12-24
**Status**: Pronta para o `/plan`
**Entrada**: descrição original do usuário: "coloca a feature de deixar a mao revelada dps do jogo, fica bom pra quem ta aprendendo, deixa como opcao de configuracao de partida"

## Contexto

Hoje as cartas só abrem no showdown, e só as de quem chegou até ele. Quem está aprendendo não descobre se fez bem em desistir nem se o outro blefava. Esta entrega dá a quem cria uma mesa privada a opção de abrir as cartas de todos quando a mão acaba.

O que guia as escolhas:

- **Só depois do fim.** Com a mão em andamento, nada muda: carta alheia continua sem trafegar.
- **Ninguém é pego de surpresa.** Quem entra sabe que as cartas serão abertas.
- **O jogo é o mesmo.** Regras, apostas, potes e vencedores não mudam.

**Fica fora**: mesas públicas, "Só contas", Sit & Go e liga; mudar a opção depois de criar a mesa; cada jogador escolher se mostra as suas cartas; mostrar as cartas da mesa que não chegaram a sair; dicas, chances de vitória ou análise das jogadas; guardar as mãos no servidor.

**Depende de**: entregas 1 a 4, já prontas.

**Muda decisões anteriores**, só nas mesas com a opção ligada:

| Onde | Regra atual | Com a opção |
|---|---|---|
| Spec 001, RF-015 | Se todos desistem, nenhuma carta é revelada | Abrem as de todos, depois do fim |
| Spec 001, RF-019 | As cartas de quem desistiu nunca são reveladas | São reveladas depois do fim |
| Spec 001, RF-025 | Carta de quem desistiu nunca aparece | Aparece depois do fim |
| Spec 004, RF-012 | Pausa de 3 s quando todos desistem | A mesma do showdown, 7,5 s |
| Spec 004, RF-030 | "Últimas mãos" traz as cartas abertas no showdown | Traz também as reveladas |

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Matheus cria uma mesa para ensinar dois amigos e liga "Revelar as mãos no fim". Os amigos abrem o convite, leem que todas as cartas abrem no fim de cada mão e sentam. Bia desiste de um par de setes no flop, e Rafa também desiste depois. Matheus leva o pote, e as cartas dos três abrem com o nome de cada mão: Bia vê que estava na frente. Mais tarde, ela revê a mão em "Últimas mãos".

### Cenários de aceitação

**Criar e entrar**

1. **Dado** a tela "Criar mesa" com "Só com o link", **quando** ela abre, **então** a opção "Revelar as mãos no fim" aparece desligada, com uma frase que explica o que ela faz.
2. **Dado** a opção ligada, **quando** a pessoa escolhe "Qualquer pessoa" ou "Só contas", **então** a opção some, e a mesa criada não revela as mãos.
3. **Dado** um convite de mesa com a opção ligada, **quando** alguém o abre, **então** a tela "Entrar na mesa" avisa, antes de sentar, que as cartas de todos abrem no fim de cada mão.
4. **Dado** uma mesa com a opção ligada, **quando** alguém está nela, **então** vê um lembrete discreto, no celular e no computador.

**Fim da mão com a opção ligada**

5. **Dado** uma mão em andamento, **quando** alguém desiste, **então** ninguém recebe as cartas dessa pessoa até a mão acabar.
6. **Dado** que todos menos um desistiram, **quando** a mão termina, **então** abrem as cartas de todos que as receberam, inclusive as do vencedor, e o resultado fica na tela por 7,5 s.
7. **Dado** um showdown em que alguém desistiu antes, **quando** a mão termina, **então** abrem também as cartas de quem desistiu, sem se confundir com as de quem disputou o pote.
8. **Dado** pelo menos o flop aberto, **quando** as cartas são reveladas, **então** cada mão mostra o seu nome, formado com as cartas da mesa abertas até ali.
9. **Dado** uma mão que acabou antes do flop, **quando** as cartas são reveladas, **então** aparecem só as cartas, sem nome.
10. **Dado** um all-in em que ainda faltam cartas da mesa, **quando** elas viram rua por rua, **então** as cartas de quem desistiu só abrem depois da última.
11. **Dado** as cartas reveladas, **quando** a próxima mão começa, **então** elas saem da mesa.

**Últimas mãos**

12. **Dado** uma mão com cartas reveladas, **quando** a pessoa abre "Últimas mãos", **então** vê as cartas de todos naquela mão, com quem desistiu identificado.

**Sem a opção**

13. **Dado** uma mesa com a opção desligada ou de outro tipo, **quando** uma mão termina, **então** tudo acontece como hoje: cartas, avisos e pausas.

### Casos de borda

- **Mesas criadas antes desta entrega**: continuam sem revelar.
- **O servidor reinicia**: a mesa mantém a opção escolhida.
- **Mão anulada** (mesa fechada ou queda do servidor): nada é revelado, porque a mão não terminou.
- **Alguém sai da mesa no meio da mão**: as cartas dele abrem no fim, como as de quem desistiu.
- **Quem sentou no meio da mão** ou reconecta durante a pausa vê as cartas reveladas, como já vê as do showdown.
- **Quem não recebeu cartas** (de fora ou esperando a próxima mão) não tem nada a revelar.
- **Bots**: as cartas deles abrem como as de qualquer jogador. O que é revelado não muda o modo como eles jogam.
- **Pedido direto ao servidor** para criar uma mesa pública ou só para contas com a opção: é recusado.
- **"Reduzir movimento" ligado**: as cartas aparecem abertas, sem virar.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**A opção**

- **RF-001**: "Criar mesa" DEVE oferecer "Revelar as mãos no fim", desligada por padrão, só quando o acesso é "Só com o link".
- **RF-002**: O servidor DEVE recusar a opção em qualquer mesa que não seja privada por link com fichas da mesa.
- **RF-003**: A opção DEVE valer do início ao fim da mesa, sem mudar depois da criação, e sobreviver a um reinício do servidor. Mesas já existentes ficam com ela desligada.

**Avisos**

- **RF-004**: "Entrar na mesa" DEVE avisar, antes de sentar, que as cartas de todos abrem no fim de cada mão.
- **RF-005**: A mesa DEVE mostrar a todos um lembrete da opção, no celular e no computador, sem cobrir cartas, fichas ou botões.

**Revelar**

- **RF-006**: Com a opção ligada, quando a mão termina, o sistema DEVE mostrar a todos na mesa as cartas de cada jogador que as recebeu, inclusive de quem desistiu, de quem saiu e de quem ganhou sem mostrar.
- **RF-007**: Antes do fim da mão, NENHUMA mensagem, erro ou registro DEVE conter carta que o destinatário não possa ver pelas regras atuais, com a opção ligada ou não.
- **RF-008**: Cada mão revelada DEVE mostrar o seu nome quando pelo menos o flop estiver aberto; antes disso, só as cartas.
- **RF-009**: As cartas de quem desistiu DEVEM ser distinguíveis das de quem disputou o pote, sem depender só da cor. O destaque da mão vencedora no showdown continua como hoje.
- **RF-010**: Num all-in com cartas da mesa por virar, as cartas de quem desistiu DEVEM aparecer só depois da última, para não antecipar o resultado.
- **RF-011**: Quando todos desistem, a pausa até a próxima mão DEVE ser a mesma do showdown (inicial 7,5 s), seguindo o valor configurado no servidor. As outras pausas não mudam.
- **RF-012**: Revelar NÃO DEVE mudar vencedores, potes, pilhas nem placar.
- **RF-013**: As decisões dos bots NÃO DEVEM usar cartas reveladas em mãos anteriores.

**Últimas mãos**

- **RF-014**: "Últimas mãos" DEVE incluir as cartas reveladas de cada mão, com o nome quando houver, e identificar quem desistiu. A lista continua só na página e some ao recarregar.

**Sem regressão**

- **RF-015**: Com a opção desligada, e nos outros tipos de mesa, o que cada jogador recebe e vê NÃO DEVE mudar.
- **RF-016**: Os textos novos DEVEM estar em pt-BR, e as cartas reveladas DEVEM ser lidas por leitores de tela, com o nome do jogador.

### Entidades-chave

- **Table**: a mesa ganha `revealHands`, sim ou não, escolhido na criação e fixo.
- **RevealedHand**: a mão de um jogador aberta depois do fim: lugar, duas cartas, nome da mão quando houver e se ele desistiu. Só existe em mão terminada de mesa com `revealHands`.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

- [x] Um teste percorre todas as fases da mão, com a opção ligada, e prova que nenhuma mensagem leva carta alheia antes do fim, fora o que as regras atuais já mostram.
- [x] Um teste prova que, com a opção desligada, e nas mesas públicas, só para contas, de Sit & Go e de liga, as cartas de quem desistiu e de quem ganhou sem mostrar nunca são enviadas.
- [x] Um teste no navegador cria a mesa com a opção, vê o aviso no convite, joga uma mão em que alguém desiste e vê as cartas de todos na mesa e em "Últimas mãos".
- [ ] `go test -race ./...`, `golangci-lint`, `pnpm --dir web` com `test`, `lint`, `typecheck` e `e2e`, e o CI do PR passam.
- [x] Capturas de tela com 6 jogadores revelados, em 390 e 1280 px, não têm carta cobrindo pilha, pote, aviso ou botão.

---

## Divergências em relação ao design

A spec vence. O design não tem a opção em "Criar mesa", os avisos nem as cartas de quem desistiu abertas. `design/screens/table.md` diz que, quando todos desistem, o pote vai ao vencedor sem abrir cartas; com a opção ligada, elas abrem.

---

## Esclarecimentos

### Sessão 2026-12-24

- P: Quais cartas são reveladas? → R: As de todos, inclusive de quem desistiu e de quem ganhou sem mostrar, só depois que a mão acaba.
- P: Em quais mesas? → R: Só nas privadas por link, à escolha de quem cria.
- P: Quem entra é avisado? → R: Sim, no convite e na mesa.
- P: Quanto dura a pausa quando todos desistem? → R: 7,5 s, como no showdown.
- P: O que aparece além das cartas? → R: O nome da mão; antes do flop, só as cartas.
- P: Aparecem em "Últimas mãos"? → R: Sim, as de todos.
- P: O que é primordial para estar pronto? → R: Nada vaza antes da hora, fluxo completo testado, todas as checagens verdes e tela conferida com 6 jogadores.

### Definido ao escrever a spec, a partir do que já foi decidido

- A opção vem desligada, porque foi pedida como opcional.
- Ela não muda depois da criação, porque quem sentou aceitou a regra que leu no convite.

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
