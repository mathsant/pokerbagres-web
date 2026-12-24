# Modelo de dados: Landing page, marca e ícones

Nenhuma entidade, tabela ou mensagem nova.

## Configuração

| Campo | Variável | Padrão | Validação |
|---|---|---|---|
| `config.PublicURL` → `transport.Deps.PublicURL` | `PUBLIC_URL` | vazio | origem `https://host[:porta]`; `http` só em `localhost` e `127.0.0.1`; sem usuário, caminho, busca ou fragmento. A barra final é retirada |
