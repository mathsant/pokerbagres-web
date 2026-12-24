import type { TableStateMessage } from '../../generated/messages'
import { formatChips } from '../../shared/format'
import { handName, resultText } from './handName'

export const MAX_HANDS = 20

/** A row of "Últimas mãos", made only of what the player received (RF-031). */
export interface HandSummary {
  handSeq: number
  /** Who won, how much and with what. */
  text: string
  /** Won or lost by the player; null when out of the hand. */
  net: number | null
  holeCards: string[]
  board: string[]
  /** Cards of the others. `hand` is empty when it ended before the flop. */
  shown: { nickname: string; cards: string[]; hand: string; folded: boolean }[]
}

/** The summary of a state with a result; null while the hand runs. */
export function summarizeHand(
  view: TableStateMessage,
  names: Record<number, string>,
): HandSummary | null {
  const { hand, you, table } = view
  if (!hand?.result) return null
  const nameOf = (seat: number) => names[seat] ?? `Lugar ${seat + 1}`
  // Without handNet the player was not in the hand, whoever sits there now.
  const played = you.handNet !== undefined
  const me = played ? you.seat : -1
  let text = resultText(hand.result, nameOf, me)
  const winner = hand.result.pots[0]?.winners[0]
  if (hand.result.shown.length === 0 && winner) {
    // Everyone else folded: the message of the table does not say how much.
    const amount = formatChips(hand.result.pots.reduce((sum, p) => sum + p.amount, 0))
    text = winner.seat === me ? `Você venceu ${amount}` : `${nameOf(winner.seat)} leva ${amount}`
  }
  // A table that reveals the hands sends all of them, with whose they were.
  const open =
    hand.result.revealed ??
    hand.result.shown.map((s) => ({ ...s, nickname: nameOf(s.seat), folded: false }))
  return {
    handSeq: table.handSeq,
    text,
    net: you.handNet ?? null,
    holeCards: played ? (you.holeCards ?? []) : [],
    board: hand.board,
    shown: open
      .filter((s) => s.seat !== me)
      .map((s) => ({
        nickname: s.nickname,
        cards: s.holeCards,
        hand: s.rank ? handName(s.rank) : '',
        folded: s.folded,
      })),
  }
}
