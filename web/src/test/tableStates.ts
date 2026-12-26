import type { HandResult, HistoryEntry, Seat, TableStateMessage } from '../generated/messages'

export const NAMES = ['Ana', 'Bia', 'Caio', 'Duda', 'Edu', 'Fê']

export function seatOf(i: number, patch: Partial<Seat> = {}): Seat {
  return {
    seat: i,
    playerId: `p${i}`,
    nickname: NAMES[i] ?? `J${i}`,
    stack: 5000,
    status: 'active',
    connected: true,
    inHand: true,
    allIn: false,
    streetBet: 0,
    lastAction: '',
    holeCards: null,
    leavingAfterHand: false,
    joiningNextHand: false,
    bot: null,
    ...patch,
  }
}

export const entry = (
  seat: number,
  type: string,
  amount = 0,
  street = 'preflop',
): HistoryEntry => ({ seat, type, amount, street })

/** The first state of a hand of `n` players seen by seat 0, the dealer. */
export function dealt(n = 3, handSeq = 1): TableStateMessage {
  const [sb, bb] = n === 2 ? [0, 1] : [1, 2]
  const seats = Array.from({ length: n }, (_, i) => seatOf(i))
  const blind = (i: number, amount: number, type: string) => {
    seats[i] = seatOf(i, { stack: 5000 - amount, streetBet: amount, lastAction: type })
  }
  blind(sb, 25, 'post_small_blind')
  blind(bb, 50, 'post_big_blind')
  const me = seats[0]
  if (me) me.holeCards = ['As', 'Ad']
  return {
    type: 'table_state',
    stateSeq: handSeq * 100,
    table: {
      code: '7K2QM9XA',
      name: 'Mesa',
      smallBlind: 25,
      bigBlind: 50,
      seatCount: n,
      phase: 'playing',
      handSeq,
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
    you: {
      seat: 0,
      status: 'active',
      isHost: false,
      holeCards: ['As', 'Ad'],
      bestHand: { category: 'one_pair', ranks: ['A'], cards: [] },
    },
    seats,
    hand: {
      street: 'preflop',
      board: [],
      pots: [],
      potTotal: 75,
      toAct: 0,
      history: [entry(sb, 'post_small_blind', 25), entry(bb, 'post_big_blind', 50)],
      result: null,
    },
    clock: null,
    scoreboard: seats.map((s) => ({
      nickname: s.nickname,
      buyIns: 1,
      stack: 5000,
      net: 0,
      seated: true,
      isBot: false,
      isDeleted: false,
      position: 0,
    })),
    waitingCount: 0,
    tournament: null,
    match: null,
  }
}

/** The state after one more action, with changes to seats, hand and the rest. */
export function after(
  prev: TableStateMessage,
  action: HistoryEntry,
  patch: {
    seats?: Record<number, Partial<Seat> | null>
    hand?: Partial<NonNullable<TableStateMessage['hand']>>
    table?: Partial<TableStateMessage['table']>
    you?: Partial<TableStateMessage['you']>
  } = {},
): TableStateMessage {
  if (!prev.hand) throw new Error('no hand')
  return {
    ...prev,
    stateSeq: prev.stateSeq + 1,
    table: { ...prev.table, ...patch.table },
    you: { ...prev.you, ...patch.you },
    seats: prev.seats.map((s, i) => {
      const p = patch.seats?.[i]
      if (p === null) return null
      const base = s && i === action.seat ? { ...s, lastAction: action.type } : s
      return base && { ...base, ...p }
    }),
    hand: { ...prev.hand, history: [...prev.hand.history, action], ...patch.hand },
  }
}

const BOARD = ['2c', '7d', 'Qs', '9h', '3s']

/**
 * Seat 0 went all-in before the flop and everyone called: the server sends
 * the whole board and the result at once. Seat 0 wins with aces.
 */
export function allInRunout(n = 3): { prev: TableStateMessage; next: TableStateMessage } {
  const start = dealt(n)
  const seats: Record<number, Partial<Seat>> = {}
  for (let i = 0; i < n - 1; i++) seats[i] = { stack: 0, streetBet: 5000, allIn: true }
  const prev = after(start, entry(0, 'all_in', 5000), {
    seats,
    hand: { potTotal: 5000 * (n - 1) + (n === 2 ? 50 : 50) },
  })
  const aces = {
    category: 'one_pair',
    ranks: ['A', 'Q', '9', '7'],
    cards: ['As', 'Ad', 'Qs', '9h', '7d'],
  }
  const others = Array.from({ length: n - 1 }, (_, k) => k + 1)
  const hole = [
    ['Kc', 'Kh'],
    ['Jc', 'Jh'],
    ['Tc', 'Th'],
    ['8c', '8h'],
    ['6c', '6h'],
  ]
  const kings = { category: 'one_pair', ranks: ['K'], cards: [] }
  const result: HandResult = {
    pots: [{ amount: 5000 * n, winners: [{ seat: 0, amount: 5000 * n, rank: aces }] }],
    refund: null,
    shown: [
      { seat: 0, holeCards: ['As', 'Ad'], rank: aces },
      ...others.map((i) => ({ seat: i, holeCards: hole[i - 1] ?? [], rank: kings })),
    ],
    finalStacks: [5000 * n, ...others.map(() => 0)],
  }
  const nextSeats: Record<number, Partial<Seat>> = {
    0: { stack: 5000 * n, streetBet: 0, allIn: true },
  }
  for (const i of others) {
    nextSeats[i] = {
      stack: 0,
      streetBet: 0,
      allIn: true,
      status: 'busted',
      holeCards: hole[i - 1] ?? null,
    }
  }
  const next = after(prev, entry(n - 1, 'all_in', 5000), {
    seats: nextSeats,
    table: { phase: 'showdown_pause' },
    you: { bestHand: aces, handNet: 5000 * (n - 1) },
    hand: { street: 'finished', board: BOARD, potTotal: 5000 * n, toAct: -1, result },
  })
  next.scoreboard = next.scoreboard.map((r, i) => ({
    ...r,
    stack: i === 0 ? 5000 * n : 0,
    net: i === 0 ? 5000 * (n - 1) : -5000,
  }))
  return { prev, next }
}

/** Everyone folded to seat 0. */
export function foldedOut(): { prev: TableStateMessage; next: TableStateMessage } {
  const start = dealt(3)
  const raised = after(start, entry(0, 'raise', 150), {
    seats: { 0: { stack: 4850, streetBet: 150 } },
    hand: { potTotal: 225 },
  })
  const prev = after(raised, entry(1, 'fold', 25), { seats: { 1: { inHand: false } } })
  const next = after(prev, entry(2, 'fold', 50), {
    seats: {
      0: { stack: 5075, streetBet: 0 },
      1: { streetBet: 0 },
      2: { inHand: false, streetBet: 0 },
    },
    table: { phase: 'showdown_pause' },
    you: { handNet: 75 },
    hand: {
      street: 'finished',
      toAct: -1,
      potTotal: 125,
      result: {
        pots: [{ amount: 125, winners: [{ seat: 0, amount: 125, rank: null }] }],
        refund: { seat: 0, amount: 100 },
        shown: [],
        finalStacks: [5075, 4975, 4950],
      },
    },
  })
  return { prev, next }
}

/**
 * foldedOut() at a table that reveals the hands, with the flop open. Bia left
 * the table after folding, and her seat is empty.
 */
export function revealedFold(): { prev: TableStateMessage; next: TableStateMessage } {
  const { prev, next } = foldedOut()
  const board = ['2c', '7d', 'Qs']
  for (const s of [prev, next]) {
    s.table.revealHands = true
    if (s.hand) s.hand.board = board
  }
  next.seats[1] = null
  if (next.hand?.result) {
    const pair = (r: string) => ({ category: 'one_pair', ranks: [r], cards: [] })
    next.hand.result.revealed = [
      { seat: 0, nickname: 'Ana', holeCards: ['As', 'Ad'], folded: false, rank: pair('A') },
      { seat: 1, nickname: 'Bia', holeCards: ['Kc', 'Kh'], folded: true, rank: pair('K') },
      { seat: 2, nickname: 'Caio', holeCards: ['Jc', 'Jh'], folded: true, rank: pair('J') },
    ]
  }
  return { prev, next }
}
