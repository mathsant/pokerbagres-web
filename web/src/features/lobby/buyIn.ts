import type { BuyIn } from '../../generated/messages'

export interface BuyInRange {
  min: number
  max: number
  /** The balance reaches the minimum. */
  enough: boolean
}

/** What the person can bring: the limits of the server, up to their balance. */
export function buyInRange(buyIn: BuyIn, balance: number): BuyInRange {
  return { min: buyIn.min, max: Math.min(buyIn.max, balance), enough: balance >= buyIn.min }
}

/** The typed amount, or null when it is not a whole number in the range. */
export function parseBuyIn(text: string, range: BuyInRange): number | null {
  const digits = text.trim().replaceAll('.', '')
  if (!range.enough || !/^\d+$/.test(digits)) return null
  const amount = Number(digits)
  return amount >= range.min && amount <= range.max ? amount : null
}
