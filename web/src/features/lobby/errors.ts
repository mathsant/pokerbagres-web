import { ApiError } from '../../shared/api/client'

const MESSAGES: Record<string, string> = {
  invalid_name: 'Dê à mesa um nome de 1 a 24 caracteres.',
  invalid_blinds: 'Escolha um dos blinds da lista.',
  invalid_seats: 'Escolha de 2 a 6 lugares.',
  invalid_nickname: 'Use um apelido de 1 a 12 caracteres.',
  nickname_taken: 'Já tem alguém com esse apelido.',
  table_full: 'Mesa cheia.',
  table_not_found: 'Convite inválido ou mesa fechada.',
  table_closed: 'Convite inválido ou mesa fechada.',
  removed: 'Você foi removido desta mesa.',
  blocked_name: 'Escolha outro nome para a mesa.',
  blocked_nickname: 'Escolha outro apelido.',
  guest_table_limit:
    'Você já tem uma mesa pública aberta. Quando ela fechar, dá para abrir outra. Mesas só com o link continuam liberadas.',
  address_table_limit:
    'Há mesas públicas demais abertas da sua rede. Tente mais tarde ou crie uma mesa só com o link.',
  invalid_chip_kind: 'Escolha quem pode entrar na mesa.',
  bots_not_allowed: 'Mesa só para contas não aceita bots.',
  account_required: 'Entre com o Google para jogar com as fichas da carteira.',
  accounts_disabled: 'As contas estão desligadas. Crie uma mesa só com o link.',
  invalid_buy_in: 'Esse valor não vale nesta mesa.',
  insufficient_funds: 'Seu saldo não chega a esse valor.',
  return_stack: 'Você saiu desta mesa há pouco e precisa voltar com a pilha que levou.',
  try_again: 'A mesa ainda não confirmou. Toque de novo: nada é cobrado duas vezes.',
  signed_out: 'Sua conta não está mais aberta neste navegador. Entre de novo.',
  signup_expired: 'O tempo para escolher o apelido acabou. Entre com o Google de novo.',
  nickname_in_use: 'Esse apelido já é de outra conta.',
  refill_not_ready: 'A recarga ainda não está pronta.',
  seated: 'Você está sentado numa mesa. Saia dela antes.',
  public_tables_disabled: 'As mesas públicas estão desligadas. Crie uma mesa só com o link.',
}

/** pt-BR text for an error of the HTTP API. */
export function errorText(err: unknown): string {
  if (err instanceof ApiError) {
    return MESSAGES[err.code] ?? 'Algo deu errado. Tente de novo.'
  }
  return 'Sem conexão com o servidor. Tente de novo.'
}
