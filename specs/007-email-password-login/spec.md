# Especificação de Feature: Cadastro e login com e-mail e senha

**Branch**: `feat/email-password-login`
**Criado em**: 2026-12-23
**Status**: Rascunho
**Entrada**: descrição original do usuário: "vamos criar uma spec pra ter cadastro e login com email e senha tambem alem do google"

## Contexto

Hoje só dá para ter conta com o Google. Quem não tem ou não quer usar uma conta Google fica sem carteira, recarga e mesas "Só contas". Esta entrega acrescenta um segundo modo de entrar: e-mail e senha.

A conta é a mesma da entrega 6 (`specs/006-accounts-wallet`), com o mesmo apelido, carteira, recarga e mesas. Muda só o modo de criá-la e de entrar nela. O que a entrega 6 define continua valendo, menos RF-004 (conta só com o Google), RF-010 (o que é guardado) e o que esta spec diz sobre e-mail não verificado no Google (RF-018).

Três princípios guiam a entrega:

- **Um e-mail, uma conta.** Google e senha com o mesmo e-mail abrem a mesma conta e a mesma carteira.
- **Só o dono do e-mail cria a conta.** Nada existe antes de a pessoa provar que recebe mensagens naquele endereço.
- **Desligado até segunda ordem.** Como as contas, a entrada com senha só aparece quando alguém a liga.

**Fica fora**: trocar o e-mail da conta; desligar o Google de uma conta ou remover a senha; entrar com link ou código no lugar da senha; verificação em duas etapas; outros provedores de login; lista de aparelhos conectados; avisos e novidades por e-mail; bloqueio de provedores de e-mail temporário.

**Depende de**: entrega 6 e de um serviço de envio de e-mail, a escolher no `/plan`.

---

## Cenários de Usuário & Testes *(obrigatório)*

### História principal

Ana recebe o convite de uma mesa "Só contas" e não usa o Google. Ela toca em "Criar conta", informa e-mail e senha, recebe um código de 6 dígitos e o digita na mesma tela. Escolhe o apelido, ganha 15.000 fichas e volta ao convite. No dia seguinte, em outro aparelho, entra com o e-mail e a senha e encontra o mesmo saldo. Semanas depois esquece a senha, pede um código, cria outra e continua com a mesma carteira.

### Cenários de aceitação

**Criar conta**

1. **Dado** uma pessoa sem conta, **quando** informa e-mail e senha válidos, **então** recebe um código de 6 dígitos por e-mail, e nenhuma conta existe ainda.
2. **Dado** o código recebido, **quando** ela o digita certo e confirma um apelido, **então** a conta é criada com 15.000 fichas, uma única vez, e ela volta à página de onde saiu.
3. **Dado** um cadastro em andamento, **quando** a pessoa desiste antes de confirmar o apelido, **então** nenhuma conta é criada, e os dados informados são descartados.
4. **Dado** uma senha com menos de 8 caracteres ou muito usada, **quando** a pessoa a escolhe, **então** é recusada com o motivo, antes do envio do código.
5. **Dado** um código errado, vencido ou já usado, **quando** é digitado, **então** é recusado, e a pessoa pode pedir outro.
6. **Dado** 5 contas criadas com e-mail nas últimas 24 horas a partir do mesmo endereço de rede, **quando** alguém tenta criar a sexta, **então** é recusado, com o aviso de tentar mais tarde. Entrar numa conta existente continua possível.

**Entrar**

7. **Dado** uma conta com senha, **quando** a pessoa entra com e-mail e senha certos em qualquer aparelho, **então** encontra o mesmo apelido, saldo e movimentos.
8. **Dado** um e-mail sem conta, uma conta sem senha ou uma senha errada, **quando** alguém tenta entrar, **então** vê a mesma mensagem, "E-mail ou senha incorretos", nos três casos.
9. **Dado** 5 senhas erradas seguidas para o mesmo e-mail, **quando** vem uma nova tentativa, mesmo com a senha certa e de qualquer rede, **então** é recusada por 15 min, com o tempo que falta e o caminho de "Esqueci minha senha".
10. **Dado** esse bloqueio, **quando** a pessoa entra com o Google ou redefine a senha pelo código, **então** entra normalmente. Redefinir a senha encerra o bloqueio.

**Google e senha na mesma conta**

11. **Dado** uma conta criada com o Google, **quando** a pessoa faz o cadastro com o mesmo e-mail e digita o código, **então** a senha passa a valer na conta que já existe, sem pedir apelido e sem novas fichas de boas-vindas.
12. **Dado** uma conta criada com e-mail e senha, **quando** a pessoa entra com o Google de mesmo e-mail, verificado pelo Google, **então** abre a mesma conta, e os dois modos passam a funcionar.
13. **Dado** um Google cujo e-mail não foi verificado pelo Google, **quando** alguém o usa pela primeira vez, **então** nenhuma conta é criada nem ligada, e a pessoa é orientada a usar e-mail e senha.

**Senha**

14. **Dado** a tela de entrar, **quando** a pessoa toca em "Esqueci minha senha" e informa o e-mail, **então** vê sempre "Se houver uma conta com este e-mail, enviamos um código", exista a conta ou não.
15. **Dado** o código de senha esquecida, **quando** ela o digita e escolhe outra senha, **então** a antiga deixa de valer, as contas abertas em outros navegadores são encerradas, e ela entra neste.
16. **Dado** uma conta com senha, **quando** a pessoa a troca na Carteira informando a atual, **então** a nova passa a valer, este navegador continua com a conta aberta e os outros são encerrados.
17. **Dado** uma conta só com Google, **quando** a pessoa pede para criar uma senha na Carteira, **então** confirma com um código enviado ao e-mail da conta e passa a poder entrar dos dois modos.
18. **Dado** a pessoa sentada numa mesa "Só contas" em outro navegador, **quando** a troca de senha encerra aquela sessão, **então** o lugar e as fichas ficam, como numa queda de conexão, e entrar de novo a devolve ao lugar.

**Desligar**

19. **Dado** a entrada com senha desligada, **quando** alguém usa o site, **então** vê só o Google, e o servidor recusa cadastro, entrada e mudanças de senha. As contas abertas continuam abertas, e os dados ficam guardados para quando religar.
20. **Dado** as contas desligadas, **quando** a entrada com senha está ligada, **então** ela não aparece nem funciona.

### Casos de borda

- **O e-mail não chega**: a tela diz para conferir o spam e deixa pedir outro código depois de 60 segundos. O novo invalida o anterior.
- **O serviço de e-mail falha no cadastro**: a pessoa vê o erro e pode tentar de novo. Em "Esqueci minha senha", vê a mensagem de sempre, porque um erro ali revelaria que a conta existe.
- **Código lido em outro aparelho**: é digitado no navegador que o pediu. Em outro navegador não vale.
- **A página é recarregada enquanto espera o código**: a pessoa continua na etapa do código, sem digitar tudo de novo.
- **Alguém cadastra o e-mail de outra pessoa**: nada acontece sem o código. A mensagem diz para ignorá-la se não foi a pessoa que pediu.
- **Cadastro com e-mail que já tem senha**: depois do código, a senha nova substitui a antiga, como em "Esqueci minha senha".
- **Dois cadastros do mesmo e-mail ao mesmo tempo**: resultam numa conta só, com um único lançamento de boas-vindas. O mesmo vale para cadastro e primeira entrada com Google simultâneos.
- **`Ana@Exemplo.com` e `ana@exemplo.com `**: são o mesmo e-mail. Variações como `ana+1@exemplo.com` são outro.
- **O e-mail já pertence a uma conta ligada a outro Google**: o segundo Google é recusado, sem trocar o que está ligado, com a orientação de entrar com e-mail e senha ou "Esqueci minha senha".
- **Senha com espaços, acentos ou emoji**: vale como foi digitada, sem cortar nada. Colar de um gerenciador de senhas funciona.
- **Entrar com senha sentado como convidado numa mesa comum**: nada muda no lugar, como na entrada com Google.
- **Conta apagada**: o e-mail fica livre, e um novo cadastro começa do zero, como na entrega 6.
- **Conta só com senha, com a entrada por senha desligada**: a pessoa ainda pode entrar com um Google de mesmo e-mail. Sem ele, espera religar.

## Requisitos *(obrigatório)*

### Requisitos funcionais

**Ligar e desligar**

- **RF-001**: O sistema DEVE ter uma configuração própria que liga ou desliga a entrada com e-mail e senha. O padrão DEVE ser desligada, e ela só tem efeito com as contas ligadas.
- **RF-002**: Com ela desligada, as telas e opções de e-mail e senha NÃO DEVEM aparecer, e o servidor DEVE recusar esses pedidos. Contas, senhas e sessões continuam guardadas, e o Google funciona como antes.
- **RF-003**: Com a entrada com senha e as contas ligadas, mas sem o serviço de e-mail configurado, o servidor NÃO DEVE subir, e DEVE dizer o que falta.

**Criar conta**

- **RF-004**: Todo lugar que hoje oferece entrar com o Google DEVE levar também a entrar ou criar conta com e-mail e senha, voltando à página de origem no fim.
- **RF-005**: A conta DEVE ser criada só depois do código certo e do apelido confirmado. As regras do apelido e as 15.000 fichas são as da entrega 6.
- **RF-006**: Um cadastro não concluído DEVE vencer 30 min depois do código confirmado, e seus dados DEVEM ser apagados em até 24 horas.
- **RF-007**: O sistema DEVE limitar a 5 as contas criadas com e-mail por endereço de rede em 24 horas. Contas criadas com o Google e senhas ligadas a contas existentes não entram na contagem.

**Senha**

- **RF-008**: A senha DEVE ter de 8 a 128 caracteres e NÃO DEVE estar numa lista de senhas muito usadas nem ser igual ao e-mail. Nenhum tipo de caractere é obrigatório.
- **RF-009**: A senha NÃO DEVE ser guardada de forma que alguém, mesmo com acesso ao banco, possa lê-la.
- **RF-010**: Os campos de senha DEVEM permitir mostrar o que foi digitado, colar e usar gerenciadores de senhas.

**Código por e-mail**

- **RF-011**: O código DEVE ter 6 dígitos, valer por 15 min, servir uma vez, só para o fim e no navegador que o pediu, e deixar de valer depois de 5 erros.
- **RF-012**: Um novo código DEVE poder ser pedido após 60 segundos, no máximo 5 por hora para o mesmo e-mail e 20 por hora vindos do mesmo endereço de rede. Só o mais recente vale.
- **RF-013**: A mensagem DEVE ser em pt-BR e dizer para que serve o código, por quanto tempo vale e que pode ser ignorada por quem não o pediu. NÃO DEVE conter a senha.

**Entrar**

- **RF-014**: A sessão aberta com senha DEVE seguir as regras da aberta com o Google (RF-008 da entrega 6).
- **RF-015**: Depois de 5 senhas erradas seguidas para o mesmo e-mail, de qualquer origem, o sistema DEVE recusar a entrada com senha nele por 15 min. Uma entrada certa zera a contagem. Entrar com Google e redefinir a senha continuam disponíveis, e redefinir encerra o bloqueio. Errar a senha atual ao trocá-la conta do mesmo modo.
- **RF-016**: Cadastro, entrada, senha esquecida e bloqueio NÃO DEVEM revelar, por mensagem ou por diferença perceptível no tempo de resposta, se um e-mail tem conta. Só quem digitou o código certo pode saber. O bloqueio vale também para e-mails sem conta.

**Uma conta por e-mail**

- **RF-017**: Cada e-mail DEVE ter no máximo uma conta aberta, sem diferenciar maiúsculas nem espaços nas pontas, mesmo com pedidos simultâneos. Cada conta tem no máximo um Google e uma senha.
- **RF-018**: Google e senha DEVEM ser ligados à mesma conta só quando a posse do e-mail está provada: pelo código, ou pelo Google ao informar que o e-mail é verificado. Um Google com e-mail não verificado NÃO DEVE criar nem ligar conta.
- **RF-019**: Ligar um segundo modo de entrar NÃO DEVE mudar apelido, saldo ou movimentos, nem gerar lançamento.

**Esquecer, criar e trocar a senha**

- **RF-020**: "Esqueci minha senha" DEVE permitir definir uma nova senha com um código enviado ao e-mail da conta, também numa conta que só tinha o Google.
- **RF-021**: Na seção Conta da Carteira, quem tem senha DEVE poder trocá-la informando a atual, e quem não tem DEVE poder criá-la com um código enviado ao e-mail da conta. A seção mostra quais modos de entrar a conta tem.
- **RF-022**: Redefinir, substituir ou trocar a senha DEVE encerrar na hora todas as outras sessões da conta. Na mesa, isso tem o efeito de perder a conexão.

**Dados pessoais**

- **RF-023**: Senha, código e e-mail NÃO DEVEM aparecer em registros do servidor, e senha e código NÃO DEVEM voltar em nenhuma resposta. O e-mail continua visível só para o dono da conta.
- **RF-024**: O aviso de privacidade DEVE incluir a senha protegida, os cadastros não concluídos, o endereço de rede usado nos limites e o serviço que envia os e-mails, e estar acessível nas telas novas. O endereço de rede usado nos limites NÃO DEVE ser guardado por mais de 24 horas.
- **RF-025**: Apagar a conta DEVE apagar também a senha e os códigos pendentes.
- **RF-026**: O sistema DEVE enviar e-mail só para confirmar cadastro e para criar ou redefinir senha.

**Geral**

- **RF-027**: Os limites, prazos e durações de RF-006, RF-007, RF-011, RF-012 e RF-015 DEVEM ser configuráveis no servidor.
- **RF-028**: As telas novas DEVEM funcionar no celular e no computador, com textos em pt-BR, nomes acessíveis nos controles, erros ligados ao campo e estado de carregando.

### Entidades-chave

- **Account**: a da entrega 6. O `google_subject` passa a ser opcional, o `email` passa a ser único entre as contas abertas, e ela pode ter uma `PasswordCredential`. Uma conta aberta tem pelo menos um dos dois modos de entrar.
- **PasswordCredential**: a senha de uma conta, em forma que não pode ser lida: `account`, `password_hash`, `updated_at`.
- **EmailCode**: um código enviado: `email`, `purpose` (`signup`, `reset_password`, `create_password`), `expires_at`, `failed_attempts`, `used_at`.
- **PendingSignup**: um cadastro que ainda não virou conta: `email`, `password_hash`, `confirmed_at`, `expires_at`.
- **LoginThrottle**: as senhas erradas de um e-mail: `email`, `failed_attempts`, `locked_until`.

---

## Definição de Pronto (Definition of Done) *(obrigatório)*

Decisões desta spec, cada uma com teste automático:

- [x] Nenhuma conta nem ficha existe antes do código certo e do apelido confirmado.
- [x] Mesmo e-mail no Google e na senha abre uma conta só, nas duas ordens e com pedidos simultâneos, com um único lançamento de boas-vindas.
- [x] Google com e-mail não verificado não cria nem liga conta.
- [x] Senha curta, muito usada ou igual ao e-mail é recusada.
- [x] Código errado, vencido, usado, substituído ou digitado em outro navegador é recusado, e 5 erros o invalidam.
- [x] 5 senhas erradas bloqueiam a entrada com senha por 15 min, de qualquer rede; Google e redefinição continuam funcionando (testado com relógio controlado).
- [x] A sexta conta criada com e-mail em 24 horas pelo mesmo endereço de rede é recusada, e os limites de envio de código são respeitados.
- [x] Trocar ou redefinir a senha encerra as outras sessões e mantém o lugar na mesa.
- [x] Sem nada configurado, a entrada com senha fica desligada: não aparece, e o servidor recusa os pedidos.
- [x] Apagar a conta remove a senha e os códigos pendentes.

Segredos:

- [x] Um teste prova que senha, código e e-mail não aparecem em registros.
- [x] Um teste prova que cadastro, entrada, senha esquecida e bloqueio respondem igual para e-mail com e sem conta.

Entrega:

- [x] Teste de ponta a ponta no navegador, com e-mail simulado: cadastrar, confirmar o código, sair, entrar, esquecer e redefinir a senha, e ligar com a conta do Google.
- [x] Sem regressão: os testes das entregas 2 a 6 (convidados, Google, carteira e mesas) continuam passando.
- [ ] CI verde.

**Condições para ligar em produção** (não impedem o merge):

- [ ] As condições da entrega 6 para ligar as contas estão cumpridas, e a consulta ao advogado inclui a senha e o serviço de e-mail.
- [ ] O aviso de privacidade atualizado está publicado, com o texto conferido.
- [ ] O serviço de e-mail está configurado, e um código chegou a uma caixa de entrada real, fora do spam.

---

## Esclarecimentos

### Sessão 2026-12-23 (no `/specify`)

- P: E se o e-mail já tem conta pelo outro modo? → R: uma conta só, ligada, depois de provar a posse do e-mail.
- P: Quando confirmar o e-mail? → R: antes de criar a conta.
- P: Código ou link? → R: código de 6 dígitos.
- P: O que a senha precisa ter? → R: pelo menos 8 caracteres e não ser das mais usadas.
- P: O que dá para gerenciar na Carteira? → R: criar ou trocar a senha; o e-mail não muda.
- P: Como tratar várias contas da mesma pessoa? → R: até 5 contas novas por dia por endereço de rede, configurável.
- P: E muitas senhas erradas? → R: bloquear a conta por 15 min. Aceito o efeito de que quem sabe o e-mail pode impedir o dono de entrar com senha nesse tempo.
- P: Como ligar? → R: chave própria, que só vale com as contas ligadas, desligada por padrão.
- P: O que é DONE? → R: um teste para cada decisão, ponta a ponta com e-mail simulado, segredos fora de registros, sem regressão e CI verde.

**Premissas derivadas dessas respostas, não perguntadas**: o bloqueio por senhas erradas começa em 5 erros e vale só para a entrada com senha, senão o dono não teria saída (RF-015); prazos e limites do código (RF-011, RF-012) e do cadastro não concluído (RF-006); máximo de 128 caracteres e recusa da senha igual ao e-mail (RF-008); trocar a senha encerra as outras sessões (RF-022); criar senha numa conta só com Google pede código, para que uma sessão esquecida aberta não baste (RF-021); respostas iguais para e-mail com e sem conta (RF-016); Google com e-mail não verificado é recusado, porque ligaria contas sem prova de posse (RF-018).

---

## Checklist de Revisão

### Qualidade do conteúdo

- [x] Sem detalhes de implementação (linguagens, frameworks, APIs)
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
