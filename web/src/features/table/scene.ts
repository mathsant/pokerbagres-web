import type { HandRank, HistoryEntry, Seat, TableStateMessage } from '../../generated/messages'

export type SoundKind = 'card' | 'chip' | 'check' | 'turn' | 'win'

/** A movement of something the frame already draws in its final place. */
export type Motion =
  | { kind: 'bet'; seat: number }
  | { kind: 'deal'; seat: number; card: number; delay: number }
  | { kind: 'flipMine' }
  | { kind: 'fold'; seat: number }
  | { kind: 'sweep'; seat: number }
  | { kind: 'board'; card: number; first: number; count: number }
  | { kind: 'flipBoard'; card: number; delay: number }
  | { kind: 'reveal'; seat: number }
  | { kind: 'pay'; seat: number }

/**
 * One step of a scene. `view` is a whole state to draw, already without
 * anything that would give away what comes later.
 */
export interface Frame {
  view: TableStateMessage
  ms: number
  motions: Motion[]
  sounds: { kind: SoundKind; at: number }[]
  /** Cards of the hand: not dealt yet, face down, or as the view says. */
  deal: 'none' | 'down' | 'up'
  /** How many of the last board cards are still face down. */
  boardDown: number
  /** Seats whose cards are on their way out. */
  folding: number[]
  /** The pot on its way to the winners; the pot itself is gone. */
  payouts: { seat: number; amount: number }[]
}

// Times of the prototype (design/design-system.md, "Movimento"), in ms.
export const TIMES = {
  bet: 300,
  check: 200,
  fold: 300,
  sweep: 400,
  deal: 420,
  dealStep: 110,
  flip: 500,
  boardArrive: 620,
  boardFlipStep: 120,
  boardSoundStep: 90,
  reveal: 260,
  afterReveals: 350,
  runoutHold: 1100,
  beforeResult: 500,
  showdownResult: 1300,
  foldResult: 500,
  pay: 800,
} as const

const isBlind = (h: HistoryEntry) => h.type.startsWith('post_')

/**
 * Whether two states show the same moment of the hand. What differs then
 * (someone connected, bought in, a bot was added) does not cut a scene.
 */
export function sameMoment(a: TableStateMessage, b: TableStateMessage): boolean {
  return (
    a.table.handSeq === b.table.handSeq &&
    a.hand?.history.length === b.hand?.history.length &&
    a.hand?.result?.pots.length === b.hand?.result?.pots.length
  )
}

/**
 * The frames that lead from one state to the next; empty when there is
 * nothing to show or something was missed in between. After the last frame
 * the screen draws `next` itself, so a scene never decides where it ends.
 *
 * It only orders what the server already sent: no rule of poker is applied.
 */
export function planScene(prev: TableStateMessage, next: TableStateMessage): Frame[] {
  const hand = next.hand
  if (!hand) return []
  const newHand = prev.table.handSeq !== next.table.handSeq
  const seen = newHand ? 0 : (prev.hand?.history.length ?? -1)
  const fresh = seen < 0 ? [] : hand.history.slice(seen)
  if (newHand ? !fresh.every(isBlind) || fresh.length === 0 : fresh.length !== 1) return []

  const result = hand.result ?? null
  const mySeat = next.you.seat
  const won = new Map<number, number>()
  for (const pot of result?.pots ?? []) {
    for (const w of pot.winners) won.set(w.seat, (won.get(w.seat) ?? 0) + w.amount)
  }

  // Bets on the table before they go to the pot.
  const bets = new Map<number, number>()
  if (!newHand) for (const s of prev.seats) if (s && s.streetBet > 0) bets.set(s.seat, s.streetBet)
  for (const h of fresh) if (h.type !== 'fold' && h.amount > 0) bets.set(h.seat, h.amount)

  const last = fresh[fresh.length - 1]
  const streetOver = result !== null || hand.street !== last?.street
  const oldBoard = newHand ? 0 : (prev.hand?.board.length ?? 0)

  // What the frames change as they go.
  let refund = result?.refund ?? null
  let settled = !streetOver
  let board = oldBoard
  let shownResult = false
  const revealed: number[] = []
  const frames: Frame[] = []

  /** Seats as they are at this point: no result, and who left still there. */
  const seats = (): (Seat | null)[] => {
    if (!result) {
      return next.seats.map((s) => (s && !settled ? { ...s, streetBet: bets.get(s.seat) ?? 0 } : s))
    }
    const base = newHand ? next.seats : prev.seats
    return base.map((s, i) => {
      if (!s) return s
      const now = next.seats[i]
      const same = now?.playerId === s.playerId ? now : null
      const act = fresh.find((h) => h.seat === i)
      const inHand = s.inHand && act?.type !== 'fold'
      const played = s.inHand || act !== undefined
      const final = result.finalStacks[i] ?? s.stack
      const back = refund?.seat === i ? refund.amount : 0
      return {
        ...s,
        status: s.status === 'busted' ? 'active' : s.status,
        connected: same?.connected ?? s.connected,
        stack: played ? final - (won.get(i) ?? 0) - back : s.stack,
        streetBet: bets.get(i) ?? 0,
        inHand,
        allIn: act?.type === 'all_in' || (same?.allIn ?? s.allIn) || s.allIn,
        lastAction: act && !newHand ? act.type : s.lastAction,
        holeCards:
          i === mySeat
            ? s.holeCards
            : revealed.includes(i)
              ? (result.shown.find((x) => x.seat === i)?.holeCards ?? null)
              : null,
      }
    })
  }

  const view = (): TableStateMessage => {
    const boardShown = board === hand.board.length
    // Streets turned after an all-in would make the old name wrong, and the
    // server only sends the final one.
    const oldRank: HandRank | undefined =
      newHand || board > oldBoard ? undefined : prev.you.bestHand
    const rank = boardShown && (!result || shownResult) ? next.you.bestHand : oldRank
    const you = result
      ? {
          ...(newHand ? next.you : prev.you),
          status: prev.you.status,
          holeCards: next.you.holeCards ?? prev.you.holeCards,
          legal: undefined,
          handNet: undefined,
        }
      : next.you
    const total = result
      ? result.pots.reduce((sum, p) => sum + p.amount, 0) + (refund?.amount ?? 0)
      : hand.potTotal
    return {
      ...next,
      table: result ? { ...next.table, phase: 'playing' } : next.table,
      you: { ...you, bestHand: rank },
      seats: seats(),
      scoreboard: result ? prev.scoreboard : next.scoreboard,
      hand: {
        ...hand,
        street: settled ? hand.street : (last?.street as typeof hand.street),
        board: hand.board.slice(0, board),
        pots: settled ? hand.pots : newHand ? [] : (prev.hand?.pots ?? []),
        potTotal: total,
        result: shownResult ? result : null,
      },
    }
  }

  const push = (ms: number, f: Partial<Frame> = {}) => {
    frames.push({
      view: view(),
      ms,
      motions: [],
      sounds: [],
      deal: 'up',
      boardDown: 0,
      folding: [],
      payouts: [],
      ...f,
    })
  }

  // The start of the hand, or the action.
  if (newHand) {
    const motions: Motion[] = [...bets.keys()].map((seat) => ({ kind: 'bet', seat }))
    push(TIMES.bet, { deal: 'none', motions, sounds: [{ kind: 'chip', at: 0 }] })

    // Two rounds, one card each, from the left of the dealer.
    const n = next.table.seatCount
    const order = Array.from({ length: n }, (_, k) => (next.table.dealerSeat + 1 + k) % n).filter(
      (i) => next.seats[i]?.inHand,
    )
    const deals: Motion[] = []
    for (const card of [0, 1]) {
      order.forEach((seat, k) => {
        deals.push({ kind: 'deal', seat, card, delay: (card * order.length + k) * TIMES.dealStep })
      })
    }
    push((deals.length - 1) * TIMES.dealStep + TIMES.deal, {
      deal: 'down',
      motions: deals,
      sounds: deals.map((_, k) => ({ kind: 'card', at: k * TIMES.dealStep })),
    })
    if (order.includes(mySeat)) push(TIMES.flip, { motions: [{ kind: 'flipMine' }] })
  } else if (last?.type === 'fold') {
    push(TIMES.fold, {
      folding: [last.seat],
      motions: [{ kind: 'fold', seat: last.seat }],
      sounds: [{ kind: 'card', at: 0 }],
    })
  } else if (last?.type === 'check') {
    push(TIMES.check, { sounds: [{ kind: 'check', at: 0 }] })
  } else if (last) {
    push(TIMES.bet, {
      motions: [{ kind: 'bet', seat: last.seat }],
      sounds: [{ kind: 'chip', at: 0 }],
    })
  }
  if (!streetOver) return frames

  // The bets go to the pot; what nobody could match goes back first.
  if (refund) {
    bets.set(refund.seat, (bets.get(refund.seat) ?? 0) - refund.amount)
    refund = null
  }
  const moving = [...bets].filter(([, amount]) => amount > 0).map(([seat]) => seat)
  if (moving.length > 0) {
    push(TIMES.sweep, {
      motions: moving.map((seat) => ({ kind: 'sweep', seat })),
      sounds: [{ kind: 'chip', at: 0 }],
    })
  }
  bets.clear()
  settled = true

  const dealBoard = (to: number, hold: number) => {
    const first = board
    const cards = Array.from({ length: to - first }, (_, k) => first + k)
    board = to
    const down = { boardDown: cards.length }
    push(TIMES.boardArrive, {
      ...down,
      motions: cards.map((card) => ({ kind: 'board', card, first, count: cards.length })),
      sounds: cards.map((_, k) => ({ kind: 'card', at: k * TIMES.boardSoundStep })),
    })
    push((cards.length - 1) * TIMES.boardFlipStep + TIMES.flip + hold, {
      motions: cards.map((card, k) => ({
        kind: 'flipBoard',
        card,
        delay: k * TIMES.boardFlipStep,
      })),
    })
  }

  if (!result) {
    if (hand.board.length > board) dealBoard(hand.board.length, 0)
    // The hand name of the player waits for the cards to be turned.
    const arriving = frames.find((f) => f.boardDown > 0)
    if (arriving) arriving.view.you = { ...arriving.view.you, bestHand: prev.you.bestHand }
    return frames
  }

  // The end of the hand.
  if (result.shown.length > 0) {
    for (const s of result.shown) {
      if (s.seat === mySeat) continue
      revealed.push(s.seat)
      push(TIMES.reveal, {
        motions: [{ kind: 'reveal', seat: s.seat }],
        sounds: [{ kind: 'card', at: 0 }],
      })
    }
    push(TIMES.afterReveals)
    while (board < hand.board.length) dealBoard(board < 3 ? 3 : board + 1, TIMES.runoutHold)
    push(TIMES.beforeResult)
  }
  shownResult = true
  // Hands that only a table with revealHands opens, after the whole board (spec
  // 011, RF-010). The own cards are already up, unless the player folded.
  const late = (result.revealed ?? []).filter((r) =>
    r.seat === mySeat ? r.folded : !revealed.includes(r.seat),
  )
  push(result.shown.length > 0 ? TIMES.showdownResult : TIMES.foldResult, {
    motions: late.map(({ seat }) => ({ kind: 'reveal', seat })),
    sounds: [
      ...(late.length > 0 ? [{ kind: 'card' as const, at: 0 }] : []),
      ...(won.has(mySeat) ? [{ kind: 'win' as const, at: 0 }] : []),
    ],
  })
  const payouts = [...won].map(([seat, amount]) => ({ seat, amount }))
  push(TIMES.pay, {
    payouts,
    motions: payouts.map(({ seat }) => ({ kind: 'pay', seat })),
    sounds: [{ kind: 'chip', at: 0 }],
  })
  return frames
}

/** How long a scene lasts, in ms. */
export function sceneLength(frames: Frame[]): number {
  return frames.reduce((sum, f) => sum + f.ms, 0)
}
