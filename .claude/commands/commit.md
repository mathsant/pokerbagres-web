---
description: Cria um commit git com as mudanças atuais do projeto.
---

Argumentos opcionais do usuário (ex.: contexto extra sobre o que foi feito, ou pedido para focar só em parte das mudanças):
$ARGUMENTS

## Regra de perguntas (regra fixa do kit SDD — vale para todo comando)

Toda dúvida, confirmação ou decisão que precise do usuário **deve** ser feita com a ferramenta `AskUserQuestion`, nunca como pergunta solta em texto:

- **Opções de resposta**: 2-4 alternativas concretas, cada uma com uma descrição curta do que implica/trade-off, para o usuário ter um norte do que decidir. Se você recomendar uma, coloque-a primeiro e marque "(Recomendado)".
- **Campo de texto livre**: a opção "Outro" (texto livre) sempre deve estar disponível, para o caso de nenhuma opção atender. Se a ferramenta não existir no ambiente, apresente as opções numeradas e acrescente a última linha "Outro: digite o que você prefere".
- Perguntas sim/não também seguem a regra (Sim / Não / Outro). Não existe pergunta sem opções.
- Se a resposta vier em "Outro", trate como decisão do usuário e, se ainda ficar vaga, pergunte de novo (com novas opções) até fechar.

## Sua tarefa

1. Rode em paralelo:
   - `git status` (para ver arquivos não rastreados/modificados — nunca use `-uall`)
   - `git diff` (mudanças não staged) e `git diff --staged` (mudanças já staged)
   - `git log --oneline -10` (para seguir o estilo de mensagens de commit já usado neste repo)

2. Analise o diff e monte um resumo do que mudou (feature nova, correção, refactor, docs, config, etc.). A mensagem deve focar no **porquê**, não só listar arquivos.

3. Antes de dar `git add`, revise a lista de arquivos modificados/não rastreados:
   - Nunca inclua arquivos que parecem segredo/credencial (`.env`, chaves, tokens) — se aparecer algo assim, avise o usuário em vez de commitar.
   - Prefira `git add <arquivos específicos>` a `git add -A`/`git add .` quando der para ser preciso, especialmente se houver arquivos não relacionados à mudança atual no working tree.

4. Monte a mensagem de commit:
   - Em **inglês** (regra fixa do kit), no formato Conventional Commits, com os mesmos tipos das branches: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `perf`, `build`, `ci`.
   - Primeira linha curta e no imperativo (ex.: "feat: add email validation to signup"), sem exceder ~72 caracteres.
   - Corpo opcional (linha em branco + 1-3 frases) só se o "porquê" não for óbvio pela primeira linha.
   - Se o histórico do repo (`git log`) já tiver outra convenção clara, siga-a.

5. Crie o commit via heredoc para preservar a formatação:
   ```
   git commit -m "$(cat <<'EOF'
   <mensagem aqui>
   EOF
   )"
   ```

6. Rode `git status` de novo para confirmar que o commit foi criado e não sobrou nada inesperado staged.

7. Reporte ao usuário: hash curto do commit, mensagem usada, e arquivos incluídos.

## Regras importantes

- **Só commite as mudanças que já existem no working tree** — este comando não implementa nada, só empacota o que já foi feito.
- **Nunca** rode `git commit --amend` a menos que o usuário peça explicitamente nos argumentos.
- **Nunca** pule hooks (`--no-verify`) nem use `--no-gpg-sign`, a menos que pedido explicitamente.
- Se o hook de pre-commit falhar, corrija o problema indicado e crie um **novo** commit — não tente `--amend` em cima de um commit que não foi criado.
- Se não houver nada para commitar (`git status` limpo), diga isso ao usuário e não crie um commit vazio.
- Este comando **não** dá push. Para enviar ao remoto, use `/push` depois.
