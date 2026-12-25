import type {
  BotLevel,
  PlayerStatus,
  ReactionKind,
  RejectReason,
  Seat,
} from '../../generated/messages'
import { formatChips } from '../../shared/format'

/**
 * Tag above a seat for its last action, or null. "hot" tags are amber.
 * Fold and all-in stay until the end of the hand; the others only while
 * their street lasts (design/screens/table.md, "Rótulo da última ação").
 */
export function lastActionTag(
  seat: Seat,
  thisStreet: boolean,
): { text: string; hot: boolean } | null {
  const amount = formatChips(seat.streetBet)
  if (!thisStreet && seat.lastAction !== 'fold' && seat.lastAction !== 'all_in') return null
  switch (seat.lastAction) {
    case 'fold':
      return { text: 'Desistiu', hot: false }
    case 'check':
      return { text: 'Passou', hot: false }
    case 'call':
      return { text: `Pagou ${amount}`, hot: false }
    case 'bet':
      return { text: `Apostou ${amount}`, hot: true }
    case 'raise':
      return { text: `Aumentou para ${amount}`, hot: true }
    case 'all_in':
      return { text: 'All-in', hot: true }
    default:
      return null
  }
}

/** A line of the hand log ("Duda aumentou para 150"). */
export function historyLine(name: string, type: string, amount: number): string {
  const v = formatChips(amount)
  switch (type) {
    case 'post_small_blind':
      return `${name} pôs o small blind de ${v}`
    case 'post_big_blind':
      return `${name} pôs o big blind de ${v}`
    case 'fold':
      return `${name} desistiu`
    case 'check':
      return `${name} passou`
    case 'call':
      return `${name} pagou ${v}`
    case 'bet':
      return `${name} apostou ${v}`
    case 'raise':
      return `${name} aumentou para ${v}`
    case 'all_in':
      return `${name} foi all-in com ${v}`
    default:
      return name
  }
}

const REASONS: Record<RejectReason, string> = {
  stale: 'A mesa mudou antes da sua jogada. Veja e jogue de novo.',
  not_your_turn: 'Não é a sua vez.',
  action_not_allowed: 'Essa jogada não vale agora.',
  amount_too_low: 'Valor abaixo do mínimo.',
  amount_too_high: 'Valor acima do que você tem.',
  not_host: 'Só quem criou a mesa pode fazer isso.',
  invalid_seat: 'Esse lugar não pode ser escolhido.',
  invalid_level: 'Esse nível de bot não existe.',
  invalid_reaction: 'Essa reação não existe.',
  reaction_limit: 'Espere um pouco para reagir de novo.',
  not_allowed_in_public: 'Isso não existe em mesa pública.',
  not_allowed_now: 'Não dá para fazer isso agora.',
  bots_not_allowed: 'Mesa só para contas não aceita bots.',
  invalid_buy_in: 'Esse valor não vale nesta mesa.',
  insufficient_funds: 'Seu saldo não chega a esse valor.',
  not_enough_players: 'Para começar, precisa de 2 jogadores sentados, com ao menos uma pessoa.',
  try_again: 'A mesa está salvando. Tente de novo em alguns segundos.',
}

export function rejectText(reason: RejectReason): string {
  return REASONS[reason]
}

/** Tag of a seat status that is not plain "active". */
export function statusTag(status: PlayerStatus, tournament = false): string | null {
  switch (status) {
    case 'sitting_out':
      return tournament ? 'Ausente' : 'De fora'
    case 'busted':
      return tournament ? 'Eliminado' : 'Sem fichas'
    default:
      return null
  }
}

const LEVELS: Record<BotLevel, string> = { easy: 'Fácil', medium: 'Médio', hard: 'Difícil' }

/** Name of a bot level ("Médio"). */
export function levelText(level: BotLevel): string {
  return LEVELS[level]
}

/**
 * Badge under a plate, or null: leaving, joining, a status, or disconnected.
 * A bot has no connection, so it is never "Desconectado".
 */
export function seatBadge(seat: Seat, tournament = false): string | null {
  if (seat.leavingAfterHand) return 'Sai após a mão'
  if (seat.joiningNextHand) return 'Entra na próxima'
  const status = statusTag(seat.status, tournament)
  if (status) return status
  return seat.connected || seat.bot ? null : 'Desconectado'
}

/** The closed list of reactions, in the order of the picker (RF-024). */
export const REACTIONS: readonly { kind: ReactionKind; emoji: string; name: string }[] = [
  { kind: 'clap', emoji: '👏', name: 'Palmas' },
  { kind: 'laugh', emoji: '😂', name: 'Risada' },
  { kind: 'surprise', emoji: '😮', name: 'Surpresa' },
  { kind: 'cry', emoji: '😭', name: 'Choro' },
  { kind: 'fire', emoji: '🔥', name: 'Fogo' },
  { kind: 'fish', emoji: '🐟', name: 'Peixe' },
]
