import { describe, expect, it } from 'vitest'
import {
  after,
  allInRunout,
  dealt,
  entry,
  foldedOut,
  revealedFold,
  seatOf,
} from '../../test/tableStates'
import { planScene, sameMoment, sceneLength, type Frame } from './scene'

// Defaults of the server (internal/table/rules.go).
const DEAL_GRACE = 2500
const FOLD_PAUSE = 3000
const SHOWDOWN_PAUSE = 7500
const RUNOUT_STREET_PAUSE = 2500

const motionKinds = (f: Frame | undefined) => [...new Set(f?.motions.map((m) => m.kind))]
const soundKinds = (frames: Frame[]) => frames.flatMap((f) => f.sounds.map((s) => s.kind))
const flopOf = (prev = dealt(3)) => {
  const called = after(prev, entry(1, 'call', 50), { seats: { 1: { stack: 4950, streetBet: 50 } } })
  const next = after(called, entry(2, 'check', 50), {
    seats: { 1: { streetBet: 0 }, 2: { streetBet: 0 } },
    hand: { street: 'flop', board: ['2c', '7d', 'Qs'], potTotal: 100 },
    you: { bestHand: { category: 'one_pair', ranks: ['A', 'Q'], cards: [] } },
  })
  return { prev: called, next }
}

describe('planScene', () => {
  it('new hand: blinds, two rounds from the left of the dealer, own cards turn', () => {
    const frames = planScene(dealt(3, 1), dealt(3, 2))
    expect(frames.map((f) => f.deal)).toEqual(['none', 'down', 'up'])
    expect(motionKinds(frames[0])).toEqual(['bet'])
    expect(frames[1]?.motions).toEqual(
      [1, 2, 0, 1, 2, 0].map((seat, k) => ({
        kind: 'deal',
        seat,
        card: k < 3 ? 0 : 1,
        delay: k * 110,
      })),
    )
    expect(motionKinds(frames[2])).toEqual(['flipMine'])
  })

  it('each action moves its own thing and makes its own sound', () => {
    const start = dealt(3)
    const cases = [
      { a: entry(0, 'call', 50), kinds: ['bet'], sound: 'chip' },
      { a: entry(0, 'raise', 150), kinds: ['bet'], sound: 'chip' },
      { a: entry(0, 'all_in', 5000), kinds: ['bet'], sound: 'chip' },
      { a: entry(0, 'check', 0), kinds: [], sound: 'check' },
      { a: entry(0, 'fold', 0), kinds: ['fold'], sound: 'card' },
    ]
    for (const { a, kinds, sound } of cases) {
      const frames = planScene(start, after(start, a))
      expect(frames).toHaveLength(1)
      expect(motionKinds(frames[0])).toEqual(kinds)
      expect(soundKinds(frames)).toEqual([sound])
    }
  })

  it('end of a street: action, bets to the pot, cards face down, cards turned', () => {
    const { prev, next } = flopOf()
    const frames = planScene(prev, next)
    expect(frames.map(motionKinds)).toEqual([[], ['sweep'], ['board'], ['flipBoard']])
    // The bets are still there until they are swept, and so is the old street.
    expect(frames[1]?.view.seats.map((s) => s?.streetBet)).toEqual([0, 50, 50])
    expect(frames[1]?.view.hand?.street).toBe('preflop')
    expect(frames[1]?.view.hand?.board).toEqual([])
    expect(frames[2]?.view.seats.every((s) => s?.streetBet === 0)).toBe(true)
    expect(frames[2]?.boardDown).toBe(3)
    // The hand name waits for the cards too.
    expect(frames[2]?.view.you.bestHand).toEqual(prev.you.bestHand)
    expect(frames[3]?.view.you.bestHand).toEqual(next.you.bestHand)
  })

  it('keeps the buttons and the clock of the server in every frame', () => {
    const { prev, next } = flopOf()
    next.you.legal = { types: ['check'], callAmount: 0, minTo: 0, maxTo: 0 }
    next.clock = {
      seat: 0,
      graceRemainingMs: 2500,
      turnRemainingMs: 20000,
      reserveRemainingMs: 30000,
      usingReserve: false,
    }
    for (const f of planScene(prev, next)) {
      expect(f.view.you.legal).toBe(next.you.legal)
      expect(f.view.clock).toBe(next.clock)
    }
  })

  it('everyone folded: the pot goes to the winner and no card is shown', () => {
    const { prev, next } = foldedOut()
    const frames = planScene(prev, next)
    expect(frames.map(motionKinds)).toEqual([['fold'], ['sweep'], [], ['pay']])
    expect(frames.every((f) => f.view.seats.every((s, i) => i === 0 || !s?.holeCards))).toBe(true)
    expect(frames.map((f) => f.view.hand?.result != null)).toEqual([false, false, true, true])
    // The bet nobody matched goes back before the pot is paid.
    expect(frames.map((f) => f.view.seats[0]?.stack)).toEqual([4850, 4950, 4950, 4950])
    expect(frames[1]?.view.seats[0]?.streetBet).toBe(50)
    expect(frames[3]?.payouts).toEqual([{ seat: 0, amount: 125 }])
    expect(soundKinds(frames)).toContain('win')
  })

  it('revealed hands: turn only with the result', () => {
    const { prev, next } = revealedFold()
    const frames = planScene(prev, next)
    const at = frames.findIndex((f) => f.view.hand?.result)
    expect(frames.map((f) => f.motions.filter((m) => m.kind === 'reveal'))).toEqual(
      frames.map((_, i) =>
        i === at
          ? [
              { kind: 'reveal', seat: 1 },
              { kind: 'reveal', seat: 2 },
            ]
          : [],
      ),
    )
    for (const f of frames.slice(0, at)) expect(JSON.stringify(f.view)).not.toMatch(/Kc|Jc/)
    expect(sceneLength(frames)).toBe(sceneLength(planScene(foldedOut().prev, foldedOut().next)))
  })

  it('revealed all-in: who folded opens after the last card of the board', () => {
    const { prev, next } = allInRunout(3)
    if (next.hand?.result) {
      next.hand.result.revealed = [
        ...next.hand.result.shown.map((s) => ({ ...s, nickname: 'x', folded: false })),
        { seat: 5, nickname: 'Fê', holeCards: ['4c', '4h'], folded: true, rank: null },
      ]
    }
    const frames = planScene(prev, next)
    const reveals = frames.flatMap((f, i) =>
      f.motions.flatMap((m) => (m.kind === 'reveal' ? [{ seat: m.seat, i }] : [])),
    )
    expect(reveals.map((r) => r.seat)).toEqual([1, 2, 5])
    const last = reveals[2]?.i ?? 0
    expect(frames[last]?.view.hand?.result).toBeTruthy()
    for (const f of frames.slice(0, last)) expect(JSON.stringify(f.view)).not.toContain('4c')
  })

  it('all-in: hands first, then street by street, giving nothing away', () => {
    const { prev, next } = allInRunout(3)
    const frames = planScene(prev, next)
    const turned = (f: Frame) => (f.view.hand?.board.length ?? 0) - f.boardDown
    expect([...new Set(frames.map(turned))]).toEqual([0, 3, 4, 5])
    const firstReveal = frames.findIndex((f) => f.motions.some((m) => m.kind === 'reveal'))
    const firstBoard = frames.findIndex((f) => f.motions.some((m) => m.kind === 'board'))
    expect(firstReveal).toBeLessThan(firstBoard)

    const resultAt = frames.findIndex((f) => f.view.hand?.result)
    expect(resultAt).toBeGreaterThan(frames.findIndex((f) => turned(f) === 5))
    for (const f of frames.slice(0, resultAt)) {
      // The name before the all-in, and none while the streets turn.
      expect(f.view.you.bestHand).toEqual(
        turned(f) + f.boardDown === 0 ? prev.you.bestHand : undefined,
      )
      expect(f.view.you.handNet).toBeUndefined()
      expect(f.view.you.status).toBe('active')
      expect(f.view.table.phase).toBe('playing')
      expect(f.view.scoreboard).toBe(prev.scoreboard)
      expect(f.view.seats.map((s) => [s?.stack, s?.status])).toEqual([
        [0, 'active'],
        [0, 'active'],
        [0, 'active'],
      ])
    }
    // The stack of the winner grows only after the pot arrives.
    expect(frames[frames.length - 1]?.view.seats[0]?.stack).toBe(0)
  })

  it('pays every winner at the same time, one pile each', () => {
    const { prev, next } = allInRunout(3)
    const result = next.hand?.result
    if (!result) throw new Error('no result')
    result.pots = [
      {
        amount: 9000,
        winners: [
          { seat: 0, amount: 4500 },
          { seat: 1, amount: 4500 },
        ],
      },
      { amount: 6000, winners: [{ seat: 1, amount: 6000 }] },
    ]
    result.finalStacks = [4500, 10500, 0]
    const frames = planScene(prev, next)
    expect(frames[frames.length - 1]?.payouts).toEqual([
      { seat: 0, amount: 4500 },
      { seat: 1, amount: 10500 },
    ])
  })

  it('who left with the hand stays on the table until the end of the scene', () => {
    const { prev, next } = allInRunout(3)
    next.seats[1] = null
    next.seats[2] = seatOf(2, { playerId: 'new', nickname: 'Gui', inHand: false })
    for (const f of planScene(prev, next)) {
      expect(f.view.seats.map((s) => s?.nickname)).toEqual(['Ana', 'Bia', 'Caio'])
    }
  })

  it('has no scene when something was missed or nothing happened', () => {
    const start = dealt(3)
    const one = after(start, entry(0, 'call', 50))
    const two = after(one, entry(1, 'fold'))
    expect(planScene(start, two)).toEqual([])
    expect(planScene(start, { ...start, stateSeq: 101 })).toEqual([])
    expect(planScene(dealt(3, 1), { ...two, table: { ...two.table, handSeq: 2 } })).toEqual([])
    expect(planScene(start, { ...start, hand: null })).toEqual([])
  })

  it('fits the times of the server', () => {
    expect(sceneLength(planScene(dealt(6, 1), dealt(6, 2)))).toBeLessThanOrEqual(DEAL_GRACE)
    const flop = flopOf()
    expect(sceneLength(planScene(flop.prev, flop.next))).toBeLessThanOrEqual(DEAL_GRACE)
    const fold = foldedOut()
    expect(sceneLength(planScene(fold.prev, fold.next))).toBeLessThanOrEqual(FOLD_PAUSE)

    const runout = allInRunout(6)
    const full = SHOWDOWN_PAUSE + 3 * RUNOUT_STREET_PAUSE
    expect(sceneLength(planScene(runout.prev, runout.next))).toBeLessThanOrEqual(full)
    // The blinds put everyone all-in: the deal and the end in one state.
    const { next } = runout
    const blinds = dealt(6, 2)
    const atOnce = {
      ...next,
      table: { ...next.table, handSeq: 2 },
      hand: next.hand && { ...next.hand, history: blinds.hand?.history ?? [] },
    }
    const frames = planScene(dealt(6, 1), atOnce)
    expect(frames.length).toBeGreaterThan(5)
    expect(sceneLength(frames)).toBeLessThanOrEqual(full)

    // A showdown on the river leaves time to read the result.
    const river = {
      ...runout.prev,
      hand: runout.prev.hand && { ...runout.prev.hand, board: next.hand?.board ?? [] },
    }
    expect(sceneLength(planScene(river, next))).toBeLessThanOrEqual(SHOWDOWN_PAUSE - 2300)
  })
})

describe('sameMoment', () => {
  it('ignores what is not part of the hand', () => {
    const { next } = allInRunout(3)
    const rebuy = { ...next, stateSeq: 999, seats: [...next.seats] }
    expect(sameMoment(next, rebuy)).toBe(true)
    expect(sameMoment(dealt(3), after(dealt(3), entry(0, 'call', 50)))).toBe(false)
    expect(sameMoment(dealt(3, 1), dealt(3, 2))).toBe(false)
  })
})
