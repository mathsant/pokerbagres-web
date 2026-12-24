# Contrato: tema guardado no navegador

| | |
|---|---|
| Onde | `localStorage` |
| Chave | `pokerbagres.theme` |
| Valor | JSON: `{"scene":"corner-bar","table":"tin","cardBack":"azulejo"}` |

- **Escrita**: só em "Usar na mesa". Falha de escrita é ignorada, e o tema vale até recarregar.
- **Leitura**: uma vez, ao carregar a página.
- **Tolerância**: JSON inválido, valor que não é objeto ou campo ausente ou desconhecido dão o padrão daquele campo. Campos extras são ignorados.
- **Compatibilidade**: os ids são públicos a partir desta entrega. Renomear um id devolve ao padrão quem o usava.
- **Privacidade**: o valor nunca vai ao servidor, nem em mensagem, cabeçalho ou cookie. O pedido da arte ao próprio site é o único sinal visível na rede.
