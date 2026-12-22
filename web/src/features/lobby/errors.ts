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
}

/** pt-BR text for an error of the HTTP API. */
export function errorText(err: unknown): string {
  if (err instanceof ApiError) {
    return MESSAGES[err.code] ?? 'Algo deu errado. Tente de novo.'
  }
  return 'Sem conexão com o servidor. Tente de novo.'
}
