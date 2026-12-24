# Deploy

**Atualizado em**: 2026-12-24

O site começa com custo zero: um serviço gratuito no Render e o Postgres gratuito do Neon. O `render.yaml` liga todas as entregas, pela decisão da seção "Contas, mesas públicas, Sit & Go e ligas no ar".

## Primeira vez

1. **Banco**: no [Neon](https://neon.com), crie um projeto com Postgres 18, na região AWS US East (N. Virginia). Em "Connect", desligue "Connection pooling" e copie o endereço (`postgresql://…?sslmode=require…`). Ele tem a senha: não vai para o git nem para conversas.
2. **Serviço**: no [Render](https://dashboard.render.com), "New" → "Blueprint", escolha este repositório e a branch `main`. Cole o endereço do banco em `DATABASE_URL` e confirme. O servidor cria as tabelas ao subir.
3. **Conferir**: `https://<endereço do serviço>/healthz` responde `ok`, e o log mostra `listening`, com a versão do servidor em `version`.
4. **Jogar**: o roteiro de `specs/002-private-table/quickstart.md`, com duas ou mais pessoas, em aparelhos diferentes, e uma mesa cheia de bots no nível difícil, porque o plano gratuito tem só 0,1 CPU.
5. **Prévia do link**: em "Environment", preencha `PUBLIC_URL` com o endereço do site (`https://…`, sem caminho). É o que faz a imagem aparecer quando o link é mandado no WhatsApp; vazia, a prévia sai só com título e descrição. O Render só pergunta esse valor ao criar o serviço: num serviço que já existe, adicione a variável à mão. Se o endereço mudar, mude aqui também.

## Deploy de uma versão nova

É manual, com o CI verde e **sem ninguém jogando**: no Render, "Manual Deploy" → "Deploy latest commit". O Render sobe a versão nova antes de parar a antiga, e por cerca de um minuto as duas gravariam as mesmas mesas.

## Limites do gratuito

- **Render**: dorme depois de 15 min sem uso e leva cerca de 1 min para acordar. Pode reiniciar a qualquer momento: a mão em andamento é anulada. São 750 horas por mês, divididas com os outros serviços gratuitos do workspace.
- **Neon**: 1 GB e 100 CU-horas por mês. A recuperação alcança só as últimas 6 horas, e o saldo das contas precisa durar. As contas foram ligadas neste plano por decisão registrada abaixo: um problema notado depois de 6 horas pode custar saldos sem volta.

Para não dormir nem sobrepor versões, use no `render.yaml` o plano `starter` com um disco de 1 GB (cerca de US$ 7,25 por mês). Com disco, o Render para a versão antiga antes de subir a nova. O banco continua o mesmo.

## Mesa privada sem consulta ao advogado

**Decisão de Matheus, em 2026-12-24**: a mesa privada, com fichas fictícias e só por link, vai ao ar sem consulta a um advogado. Nenhum dos textos lidos a exige: ECA Digital (Lei 15.211/2025 e Decreto 12.880/2026), Medida Provisória 1.394/2026, Lei 14.852/2024 e o art. 50 da Lei das Contravenções Penais. Isto é a leitura do projeto, não um parecer.

- O site avisa que é para maiores de 18 anos. O aviso não vale como verificação de idade: o ECA Digital não aceita autodeclaração em serviço impróprio para menores.
- O link deve ir só para adultos.
- A decisão deixa de valer se as fichas forem vendidas, trocadas ou derem prêmio, ou se o site for divulgado a desconhecidos.
- As outras entregas têm a decisão da seção seguinte.

## Contas, mesas públicas, Sit & Go e ligas no ar

**Decisão de Matheus, em 2026-12-24**: ligar em produção as mesas públicas, as contas com a entrada por e-mail e senha, o Sit & Go e as ligas, **sem a resposta de um advogado** e com o banco no plano gratuito. Isto não é um parecer, e as perguntas das listas continuam sem resposta: idade (ECA Digital), dados pessoais (LGPD) e torneio com entrada e prêmio em fichas fictícias.

O que essa escolha aceita:

- Desconhecidos podem achar o site, criar conta e sentar nas mesas públicas. O aviso de 18 anos não verifica idade.
- A entrada é sem código por e-mail (`EMAIL_CONFIRMATION=false`): ninguém prova ser dono do e-mail, e quem esquece a senha perde a conta.
- O banco gratuito recupera só as últimas 6 horas.
- O contato da página de Privacidade são as issues públicas do GitHub.

Falta conferir no serviço publicado:

- [ ] As variáveis novas do `render.yaml` aparecem em "Environment". Se não aparecerem, sincronize o Blueprint ou adicione à mão: `PUBLIC_TABLES`, `ACCOUNTS`, `PASSWORD_LOGIN`, `SIT_AND_GO` e `LEAGUES` em `true`, e `EMAIL_CONFIRMATION` em `false`.
- [ ] `True-Client-IP` forjado não muda o endereço visto pelo servidor (`specs/005-public-tables/quickstart.md`). Sem isso, os limites por endereço podem ser burlados ou valer para o site inteiro.
- [ ] Uma partida de Sit & Go e uma de liga jogadas até o fim, com 4 ou mais pessoas.

Para desligar uma parte, mude a variável para `false` e faça o deploy sem ninguém jogando. Desligar o Sit & Go devolve as entradas; desligar as ligas cancela as partidas em andamento.
