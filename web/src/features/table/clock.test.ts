import { describe, expect, it } from 'vitest'
import type { TableStateMessage } from '../../generated/messages'
import { clockProgress, nextTotals } from './clock'

const clock = (turn: number, reserve: number, usingReserve = false, grace = 0) => ({
  seat: 1,
  graceRemainingMs: grace,
  turnRemainingMs: turn,
  reserveRemainingMs: reserve,
  usingReserve,
})

describe('clockProgress', () => {
  const totals = { key: 'k', turn: 20000, reserve: 30000 }

  it('drains the turn time', () => {
    expect(clockProgress(clock(20000, 30000), totals, 5000)).toEqual({
      phase: 'turn',
      fraction: 0.75,
      seconds: 15,
    })
  })

  it('stays full during the grace and drains after it', () => {
    const c = clock(20000, 30000, false, 2500)
    expect(clockProgress(c, totals, 2500)).toMatchObject({ phase: 'turn', fraction: 1 })
    expect(clockProgress(c, totals, 12500)).toMatchObject({ phase: 'turn', fraction: 0.5 })
    expect(clockProgress(c, totals, 25500)).toMatchObject({ phase: 'reserve', fraction: 0.9 })
  })

  it('moves to the reserve when the turn time runs out', () => {
    expect(clockProgress(clock(2000, 30000), totals, 5000)).toEqual({
      phase: 'reserve',
      fraction: 0.9,
      seconds: 27,
    })
  })

  it('drains the reserve when the server says so', () => {
    expect(clockProgress(clock(0, 15000, true), totals, 3000)).toEqual({
      phase: 'reserve',
      fraction: 0.4,
      seconds: 12,
    })
  })

  it('stops at zero', () => {
    expect(clockProgress(clock(0, 1000, true), totals, 9000)).toEqual({
      phase: 'reserve',
      fraction: 0,
      seconds: 0,
    })
  })
})

describe('nextTotals', () => {
  function view(seat: number, history: number, turn: number): TableStateMessage {
    return {
      type: 'table_state',
      stateSeq: 1,
      table: {
        code: 'C',
        name: 'M',
        smallBlind: 1,
        bigBlind: 2,
        seatCount: 2,
        phase: 'playing',
        handSeq: 3,
        dealerSeat: 0,
        visibility: 'private',
        chipKind: 'table',
        closing: false,
        saving: false,
        revealHands: false,
        noRebuy: false,
        playTimeMs: 0,
        playTimeRunning: false,
      },
      you: { seat: 0, status: 'active', isHost: false },
      seats: [],
      hand: {
        street: 'preflop',
        board: [],
        pots: [],
        potTotal: 3,
        toAct: seat,
        history: Array.from({ length: history }, () => ({
          seat: 0,
          street: 'preflop',
          type: 'call',
          amount: 1,
        })),
      },
      clock: clock(turn, 30000),
      scoreboard: [],
      waitingCount: 0,
      tournament: null,
    }
  }

  it('keeps the longest time of the same turn and starts again on a new turn', () => {
    const a = nextTotals(null, view(1, 2, 20000))
    const b = nextTotals(a, view(1, 2, 12000))
    expect(b?.turn).toBe(20000)
    const c = nextTotals(b, view(0, 3, 9000))
    expect(c?.turn).toBe(9000)
  })
})
