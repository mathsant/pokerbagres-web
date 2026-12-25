import { ApiError } from '../../shared/api/client'
import { formatWait } from '../../shared/format'

const MESSAGES: Record<string, string> = {
  invalid_name: 'Dê à mesa um nome de 1 a 24 caracteres.',
  invalid_blinds: 'Escolha um dos blinds da lista.',
  invalid_seats: 'Escolha de 2 a 6 lugares.',
  invalid_nickname: 'Use um apelido de 1 a 12 caracteres.',
  nickname_taken: 'Já tem alguém com esse apelido.',
  table_full: 'Mesa cheia.',
  match_started: 'A partida já começou. Ninguém mais entra.',
  not_enough_players: 'Para começar, precisa de 2 jogadores sentados, com ao menos uma pessoa.',
  not_host: 'Só quem cuida da mesa pode começar a partida.',
  not_allowed_now: 'Não dá para fazer isso agora.',
  table_not_found: 'Convite inválido ou mesa fechada.',
  table_closed: 'Convite inválido ou mesa fechada.',
  removed: 'Você foi removido desta mesa.',
  blocked_name: 'Escolha outro nome para a mesa.',
  blocked_nickname: 'Escolha outro apelido.',
  guest_table_limit:
    'Você já tem uma mesa pública aberta. Quando ela fechar, dá para abrir outra. Mesas só com o link continuam liberadas.',
  address_table_limit:
    'Há mesas públicas demais abertas da sua rede. Tente mais tarde ou crie uma mesa só com o link.',
  private_table_limit: 'Foram criadas mesas demais na sua rede na última hora. Tente mais tarde.',
  invalid_chip_kind: 'Escolha quem pode entrar na mesa.',
  bots_not_allowed: 'Mesa só para contas não aceita bots.',
  reveal_not_allowed: 'Só mesas com o link revelam as mãos no fim.',
  account_required: 'Entre na sua conta para jogar com as fichas da carteira.',
  accounts_disabled: 'As contas estão desligadas. Crie uma mesa só com o link.',
  invalid_buy_in: 'Esse valor não vale nesta mesa.',
  insufficient_funds: 'Seu saldo não chega a esse valor.',
  return_stack: 'Você saiu desta mesa há pouco e precisa voltar com a pilha que levou.',
  try_again: 'A mesa ainda não confirmou. Toque de novo: nada é cobrado duas vezes.',
  signed_out: 'Sua conta não está mais aberta neste navegador. Entre de novo.',
  signup_expired: 'O tempo para escolher o apelido acabou. Entre de novo.',
  nickname_in_use: 'Esse apelido já é de outra conta.',
  email_in_use: 'Já existe uma conta com esse e-mail. Entre com a senha dela.',
  email_confirmation_disabled:
    'O envio de códigos por e-mail está desligado. Por enquanto, não dá para recuperar a senha.',
  email_unverified: 'O Google ainda não verificou esse e-mail.',
  password_login_disabled: 'A entrada com e-mail e senha está desligada.',
  invalid_email: 'Confira o e-mail: ele precisa ser como nome@exemplo.com.',
  invalid_password: 'Use uma senha de 8 a 128 caracteres.',
  common_password: 'Essa senha é fácil de adivinhar. Escolha outra.',
  wrong_credentials: 'E-mail ou senha incorretos.',
  wrong_password: 'A senha atual não confere.',
  invalid_code: 'Código incorreto. Confira os 6 números.',
  code_expired: 'Esse código não vale mais. Peça outro.',
  code_limit: 'Foram códigos demais em pouco tempo. Tente de novo mais tarde.',
  signup_limit: 'Já foram criadas contas demais nesta rede hoje. Tente mais tarde.',
  email_flow_expired: 'O pedido venceu. Comece de novo.',
  email_unavailable: 'Não deu para enviar o e-mail. Tente de novo.',
  password_exists: 'Sua conta já tem uma senha.',
  no_password: 'Sua conta ainda não tem uma senha.',
  tournament_full: 'Essa partida acabou de encher. Entre na próxima.',
  tournament_started: 'A partida já encheu. Não dá mais para sair da fila.',
  in_tournament:
    'Você está num Sit & Go ou numa partida de liga. Saia da fila ou termine a partida antes.',
  tournament_table: 'Ninguém senta numa partida que já começou.',
  sit_and_go_disabled: 'O Sit & Go está desligado.',
  result_not_found: 'Não encontramos esse resultado. Só quem jogou pode abrir.',
  leagues_disabled: 'As ligas estão desligadas.',
  league_not_found: 'Não encontramos essa liga. Só quem faz parte dela pode abrir.',
  not_organizer: 'Só quem organiza a liga pode fazer isso.',
  invalid_league_name: 'Dê à liga um nome de 1 a 24 caracteres.',
  invalid_match_count: 'Uma temporada tem de 1 a 30 partidas.',
  invalid_match_time: 'Escolha um horário futuro, até daqui a um ano.',
  league_invite_not_found: 'Esse convite não vale mais. Peça outro a quem é da liga.',
  league_full: 'Essa liga já está cheia.',
  league_limit: 'Você já está em ligas demais. Saia de uma para entrar em outra.',
  season_full: 'Todas as partidas da temporada já estão marcadas.',
  season_over: 'A temporada já terminou.',
  season_running: 'A temporada ainda não terminou.',
  match_running: 'Há uma partida em andamento. Espere ela terminar.',
  match_full: 'Essa partida já tem todos os lugares confirmados.',
  match_not_open: 'Essa partida já começou ou foi desmarcada.',
  refill_not_ready: 'A recarga ainda não está pronta.',
  seated: 'Você está sentado numa mesa. Saia dela antes.',
  public_tables_disabled: 'As mesas públicas estão desligadas. Crie uma mesa só com o link.',
}

/** pt-BR text for an error of the HTTP API. */
export function errorText(err: unknown): string {
  if (err instanceof ApiError) {
    if (err.code === 'login_locked') {
      return `Foram muitas senhas erradas. Tente de novo em ${formatWait(err.forMs ?? 0)} ou use “Esqueci minha senha”.`
    }
    if (err.code === 'code_too_soon') {
      return `Acabamos de enviar um código. Espere ${Math.ceil((err.forMs ?? 0) / 1000)}s para pedir outro.`
    }
    return MESSAGES[err.code] ?? 'Algo deu errado. Tente de novo.'
  }
  return 'Sem conexão com o servidor. Tente de novo.'
}
