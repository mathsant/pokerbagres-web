import type { HandRank, HandResult } from '../../generated/messages'
import { formatChips } from '../../shared/format'

// Rank names in pt-BR: singular with article, and plural.
const RANKS: Record<string, { one: string; article: 'o' | 'a'; many: string }> = {
  A: { one: 'ás', article: 'o', many: 'ases' },
  K: { one: 'rei', article: 'o', many: 'reis' },
  Q: { one: 'dama', article: 'a', many: 'damas' },
  J: { one: 'valete', article: 'o', many: 'valetes' },
  T: { one: '10', article: 'o', many: 'dez' },
  '9': { one: '9', article: 'o', many: 'noves' },
  '8': { one: '8', article: 'o', many: 'oitos' },
  '7': { one: '7', article: 'o', many: 'setes' },
  '6': { one: '6', article: 'o', many: 'seis' },
  '5': { one: '5', article: 'o', many: 'cincos' },
  '4': { one: '4', article: 'o', many: 'quatros' },
  '3': { one: '3', article: 'o', many: 'três' },
  '2': { one: '2', article: 'o', many: 'dois' },
}

function rankOf(r: string | undefined) {
  return RANKS[r ?? ''] ?? { one: r ?? '?', article: 'o' as const, many: r ?? '?' }
}

const one = (r: string | undefined) => rankOf(r).one
const many = (r: string | undefined) => rankOf(r).many
const upTo = (r: string | undefined) => `${rankOf(r).article} ${rankOf(r).one}`

/** pt-BR name of a hand from the server's category and ranks (R13). */
export function handName({ category, ranks }: Pick<HandRank, 'category' | 'ranks'>): string {
  const [a, b] = ranks
  switch (category) {
    case 'high_card':
      return `carta alta, ${one(a)}`
    case 'one_pair':
      return `um par de ${many(a)}`
    case 'two_pair':
      return `dois pares, ${many(a)} e ${many(b)}`
    case 'three_of_a_kind':
      return `trinca de ${many(a)}`
    case 'straight':
      return `sequência até ${upTo(a)}`
    case 'flush':
      return `flush, ${one(a)} alto`
    case 'full_house':
      return `full house, ${many(a)} com ${many(b)}`
    case 'four_of_a_kind':
      return `quadra de ${many(a)}`
    case 'straight_flush':
      return a === 'A' ? 'royal flush' : `straight flush até ${upTo(a)}`
    default:
      return category
  }
}

/**
 * The line of the end of a hand: who won, how much and with what. Several
 * pots or a split are joined with ". " (design/screens/table.md, "Showdown").
 */
export function resultText(
  result: HandResult,
  nameOf: (seat: number) => string,
  mySeat: number,
): string {
  const parts: string[] = []
  for (const pot of result.pots) {
    for (const w of pot.winners) {
      const me = w.seat === mySeat
      if (!w.rank) {
        parts.push(me ? 'O pote é seu' : `${nameOf(w.seat)} leva o pote`)
        continue
      }
      const how = `${formatChips(w.amount)} com ${handName(w.rank)}`
      parts.push(me ? `Você venceu ${how}` : `${nameOf(w.seat)} leva ${how}`)
    }
  }
  return parts.join('. ')
}
