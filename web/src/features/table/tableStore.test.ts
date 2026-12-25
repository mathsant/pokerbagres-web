import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TableStateMessage } from '../../generated/messages'
import { after, allInRunout, dealt, entry } from '../../test/tableStates'
import { CLOSE_SIGNED_OUT } from '../../shared/api/socket'
import { useTableStore } from './tableStore'

function state(seq: number, patch: Partial<TableStateMessage> = {}): TableStateMessage {
  return {
    type: 'table_state',
    stateSeq: seq,
    table: {
      code: '7K2QM9XA',
      name: 'Mesa',
      smallBlind: 25,
      bigBlind: 50,
      seatCount: 2,
      phase: 'playing',
      handSeq: 1,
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
    you: { seat: 0, status: 'active', isHost: true },
    seats: [null, null],
    hand: null,
    clock: null,
    scoreboard: [],
    waitingCount: 0,
    tournament: null,
    ...patch,
  }
}

beforeEach(() => {
  useTableStore.getState().reset()
})

describe('tableStore', () => {
  it('replaces the whole state on each table_state', () => {
    const s = useTableStore.getState()
    s.receive(
      state(1, {
        hand: {
          street: 'flop',
          board: ['As', 'Kd', '2c'],
          pots: [],
          potTotal: 100,
          toAct: 0,
          history: [],
        },
      }),
    )
    s.receive(state(2))
    const now = useTableStore.getState()
    expect(now.view?.stateSeq).toBe(2)
    expect(now.view?.hand).toBeNull()
  })

  it('keeps the reason of action_rejected without changing the state', () => {
    const s = useTableStore.getState()
    s.receive(state(5))
    const before = useTableStore.getState().view
    s.receive({ type: 'action_rejected', actionSeq: 4, reason: 'stale' })
    const now = useTableStore.getState()
    expect(now.view).toBe(before)
    expect(now.rejected).toBe('stale')
    s.receive(state(6))
    expect(useTableStore.getState().rejected).toBeNull()
  })

  it('moves to closed on table_closed and to removed on removed', () => {
    const s = useTableStore.getState()
    s.receive(state(1))
    s.receive({
      type: 'table_closed',
      scoreboard: [
        {
          nickname: 'Bia',
          buyIns: 1,
          stack: 0,
          net: 0,
          seated: false,
          isBot: false,
          isDeleted: false,
          position: 0,
        },
      ],
    })
    expect(useTableStore.getState().ending).toEqual({
      kind: 'closed',
      scoreboard: [
        {
          nickname: 'Bia',
          buyIns: 1,
          stack: 0,
          net: 0,
          seated: false,
          isBot: false,
          isDeleted: false,
          position: 0,
        },
      ],
    })
    s.reset()
    s.receive({ type: 'removed' })
    expect(useTableStore.getState().ending).toEqual({ kind: 'removed' })
  })

  it('always sends the current stateSeq as actionSeq', () => {
    const sender = vi.fn()
    const s = useTableStore.getState()
    s.setSender(sender)
    s.receive(state(7))
    s.send({ type: 'player_action', action: 'raise', amount: 300 })
    s.receive(state(9))
    s.send({ type: 'leave' })
    expect(sender).toHaveBeenNthCalledWith(1, {
      type: 'player_action',
      actionSeq: 7,
      action: 'raise',
      amount: 300,
    })
    expect(sender).toHaveBeenNthCalledWith(2, { type: 'leave', actionSeq: 9 })
  })

  it('sends nothing before the first state', () => {
    const sender = vi.fn()
    useTableStore.getState().setSender(sender)
    useTableStore.getState().send({ type: 'leave' })
    expect(sender).not.toHaveBeenCalled()
  })
})

describe('scenes', () => {
  const store = () => useTableStore.getState()
  const called = () => after(dealt(3), entry(0, 'call', 50))

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('starts with a new state, moves by frames and ends on the state itself', () => {
    store().receive(dealt(3, 1))
    expect(store().scene).toBeNull() // the first state: the past is not animated
    store().receive(dealt(3, 2))
    const id = store().scene?.id ?? -1
    expect(store().scene?.frames).toHaveLength(3)
    store().advanceScene(id - 1) // a timer of an older scene
    expect(store().scene?.index).toBe(0)
    store().advanceScene(id)
    store().advanceScene(id)
    expect(store().scene?.index).toBe(2)
    store().advanceScene(id)
    expect(store().scene).toBeNull()
  })

  it('a new moment of the hand replaces the scene', () => {
    store().receive(dealt(3))
    store().receive(called())
    const first = store().scene?.id
    store().receive(after(called(), entry(1, 'fold')))
    expect(store().scene?.id).not.toBe(first)
    expect(store().scene?.index).toBe(0)
  })

  it('a change outside the hand keeps the scene where it is, with the new data', () => {
    const { prev, next } = allInRunout(3)
    store().receive(prev)
    store().receive(next)
    const id = store().scene?.id ?? -1
    store().advanceScene(id)
    const again = { ...next, stateSeq: next.stateSeq + 1, waitingCount: 1 }
    store().receive(again)
    expect(store().scene).toMatchObject({ id, index: 1 })
    expect(store().scene?.frames[1]?.view.waitingCount).toBe(1)
  })

  it('no scene with the page hidden or after a reconnection', () => {
    store().receive(dealt(3))
    const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    store().receive(called())
    expect(store().scene).toBeNull()
    hidden.mockReturnValue(false)

    store().receive(after(called(), entry(1, 'fold')))
    expect(store().scene).not.toBeNull()
    store().setStatus('reconnecting')
    expect(store().scene).toBeNull()
    store().setStatus('open')
    store().receive(after(after(called(), entry(1, 'fold')), entry(2, 'check', 50)))
    expect(store().scene).toBeNull()
  })

  it('acting ends the scene', () => {
    store().setSender(vi.fn())
    store().receive(dealt(3))
    store().receive(called())
    store().send({ type: 'player_action', action: 'check' })
    expect(store().scene).toBeNull()
  })
})

describe('hands', () => {
  it('records each hand once, newest first, up to 20', () => {
    const store = () => useTableStore.getState()
    for (let i = 1; i <= 22; i++) {
      const { prev, next } = allInRunout(3)
      const at = (v: TableStateMessage) => ({ ...v, table: { ...v.table, handSeq: i } })
      store().receive(at(prev))
      store().receive(at(next))
      store().receive({ ...at(next), waitingCount: 1 })
    }
    expect(store().hands.map((h) => h.handSeq)).toEqual(
      Array.from({ length: 20 }, (_, k) => 22 - k),
    )
  })

  it('keeps the name of who left when the hand ended', () => {
    const { prev, next } = allInRunout(3)
    next.seats[1] = null
    useTableStore.getState().receive(prev)
    useTableStore.getState().receive(next)
    expect(useTableStore.getState().hands[0]?.shown[0]?.nickname).toBe('Bia')
  })
})

describe('reactions', () => {
  const store = () => useTableStore.getState()

  beforeEach(() => {
    vi.useFakeTimers()
    window.localStorage.clear()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows the last one of each seat and clears only that one', () => {
    store().receive(dealt(3))
    store().receive({ type: 'reaction', seat: 1, reaction: 'clap' })
    const first = store().reactions[1]?.id ?? -1
    store().receive({ type: 'reaction', seat: 1, reaction: 'fish' })
    expect(store().reactions[1]?.kind).toBe('fish')
    store().clearReaction(1, first)
    expect(store().reactions[1]?.kind).toBe('fish')
    store().clearReaction(1, store().reactions[1]?.id ?? -1)
    expect(store().reactions).toEqual({})
  })

  it('waits for the interval, counted from the arrival of its own reaction', () => {
    const sender = vi.fn()
    store().setSender(sender)
    store().receive(dealt(3))
    store().react('clap')
    store().react('clap')
    expect(sender).toHaveBeenCalledTimes(1)
    vi.advanceTimersByTime(1000)
    store().receive({ type: 'reaction', seat: 0, reaction: 'clap' })
    vi.advanceTimersByTime(2999)
    expect(store().coolingDown).toBe(true)
    vi.advanceTimersByTime(1)
    expect(store().coolingDown).toBe(false)
  })

  it('a muted person is hidden, also after loading the page again', () => {
    store().receive(dealt(3))
    store().receive({ type: 'reaction', seat: 1, reaction: 'clap' })
    store().toggleMuted('p1')
    expect(store().reactions).toEqual({})
    store().reset()
    store().receive(dealt(3))
    store().receive({ type: 'reaction', seat: 1, reaction: 'clap' })
    store().receive({ type: 'reaction', seat: 2, reaction: 'fire' })
    expect(Object.keys(store().reactions)).toEqual(['2'])
    store().toggleMuted('p1')
    store().receive({ type: 'reaction', seat: 1, reaction: 'clap' })
    expect(store().reactions[1]?.kind).toBe('clap')
  })

  it('a refused reaction does not show a game error', () => {
    store().receive(dealt(3))
    store().receive({ type: 'action_rejected', actionSeq: 0, reason: 'reaction_limit' })
    expect(store().rejected).toBeNull()
  })
})

describe('public tables', () => {
  it('ends on seat_lost', () => {
    const s = useTableStore.getState()
    s.receive(state(1))
    s.receive({ type: 'seat_lost', reason: 'absent' })
    expect(useTableStore.getState().ending).toEqual({ kind: 'seat_lost' })
  })

  describe('the notice of who became host', () => {
    const at = (seq: number, isHost: boolean, visibility: 'private' | 'public' = 'public') => {
      const m = state(seq)
      return { ...m, table: { ...m.table, visibility }, you: { ...m.you, isHost } }
    }
    const receive = (m: TableStateMessage) => {
      useTableStore.getState().receive(m)
      return useTableStore.getState().becameHost
    }

    it('shows once, when the control passes to the player', () => {
      expect(receive(at(1, false))).toBe(false)
      expect(receive(at(2, true))).toBe(true)
      expect(receive(at(3, true))).toBe(true)
      useTableStore.getState().dismissBecameHost()
      expect(receive(at(4, true))).toBe(false)
    })

    it('does not show on the first view', () => {
      expect(receive(at(1, true))).toBe(false)
      expect(receive(at(2, true))).toBe(false)
    })

    it('goes away with the control', () => {
      receive(at(1, false))
      receive(at(2, true))
      expect(receive(at(3, false))).toBe(false)
    })
  })
})

describe('wallet tables', () => {
  it('stops without an ending when the session is over, so the join page takes over', () => {
    const s = useTableStore.getState()
    s.receive(state(1))
    s.setStatus('closed', CLOSE_SIGNED_OUT)
    expect(useTableStore.getState()).toMatchObject({
      status: 'closed',
      closeCode: 4401,
      ending: null,
    })
  })

  it('has no notice of who cares for the bots', () => {
    const at = (seq: number, isHost: boolean): TableStateMessage => {
      const m = state(seq)
      const table = { ...m.table, visibility: 'public' as const, chipKind: 'wallet' as const }
      return { ...m, table, you: { ...m.you, isHost } }
    }
    useTableStore.getState().receive(at(1, false))
    useTableStore.getState().receive(at(2, true))
    expect(useTableStore.getState().becameHost).toBe(false)
  })
})
