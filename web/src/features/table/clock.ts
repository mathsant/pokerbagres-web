import type { Clock, TableStateMessage } from '../../generated/messages'

/** Longest times seen in the current turn, to draw the bar as a fraction. */
export interface ClockTotals {
  key: string
  turn: number
  reserve: number
}

/** Updates the totals with a new state: a new turn starts them again. */
export function nextTotals(prev: ClockTotals | null, view: TableStateMessage): ClockTotals | null {
  const clock = view.clock
  if (!clock) return null
  const key = `${view.table.handSeq}:${clock.seat}:${view.hand?.history.length ?? 0}`
  if (prev?.key !== key) {
    return { key, turn: clock.turnRemainingMs, reserve: clock.reserveRemainingMs }
  }
  return {
    key,
    turn: Math.max(prev.turn, clock.turnRemainingMs),
    reserve: Math.max(prev.reserve, clock.reserveRemainingMs),
  }
}

export interface ClockProgress {
  phase: 'turn' | 'reserve'
  /** 0 to 1, what is left of the bar. */
  fraction: number
  /** Whole seconds left in this phase. */
  seconds: number
}

/**
 * Where the clock is after `elapsed` ms since the state arrived. The server
 * does not send a message when the turn time runs out and the reserve
 * starts, so the browser moves to the reserve by itself.
 */
export function clockProgress(clock: Clock, totals: ClockTotals, elapsed: number): ClockProgress {
  let phase: ClockProgress['phase'] = clock.usingReserve ? 'reserve' : 'turn'
  // The turn is full while the grace lasts (RF-011).
  const spent = Math.max(0, elapsed - clock.graceRemainingMs)
  let left = clock.usingReserve ? clock.reserveRemainingMs - elapsed : clock.turnRemainingMs - spent
  if (phase === 'turn' && left <= 0) {
    phase = 'reserve'
    left = clock.reserveRemainingMs + left
  }
  const total = phase === 'turn' ? totals.turn : totals.reserve
  const clamped = Math.max(0, left)
  return {
    phase,
    fraction: total > 0 ? Math.min(1, clamped / total) : 0,
    seconds: Math.ceil(clamped / 1000),
  }
}
