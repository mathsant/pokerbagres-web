const VALUES = [5000, 1000, 500, 100, 25, 5, 1] as const
const MAX_CHIPS = 12

/**
 * Greedy split of an amount into chips, largest first, at most 12. Visual
 * only: it is not a poker rule, and the amount comes from the server.
 */
export function chipStackColumn(amount: number): number[] {
  let left = Math.max(0, Math.floor(amount))
  const out: number[] = []
  for (const v of VALUES) {
    while (left >= v && out.length < MAX_CHIPS) {
      out.push(v)
      left -= v
    }
  }
  return out
}
