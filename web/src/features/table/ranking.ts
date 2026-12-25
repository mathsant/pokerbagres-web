import type { ScoreRow } from '../../generated/messages'
import { playerName } from '../recap/recapText'

/** Whether someone already has a place: only at a table without rebuy. */
export function isRanked(rows: ScoreRow[]): boolean {
  return rows.some((r) => r.position > 0)
}

/** "3º", or that the player is still in. */
export function placeText(row: ScoreRow): string {
  if (row.position > 0) return `${row.position}º`
  return row.seated ? 'No jogo' : '–'
}

/** Who won the match; null when it had no end, or there was none. */
export function championText(rows: ScoreRow[]): string | null {
  const names = rows.filter((r) => r.position === 1).map(playerName)
  if (names.length === 0) return null
  if (names.length === 1) return `${names[0] ?? ''} venceu!`
  return `${new Intl.ListFormat('pt-BR', { type: 'conjunction' }).format(names)} dividem o 1º lugar`
}
