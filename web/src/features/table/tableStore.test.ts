import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TableStateMessage } from '../../generated/messages'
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
    },
    you: { seat: 0, status: 'active', isHost: true },
    seats: [null, null],
    hand: null,
    clock: null,
    scoreboard: [],
    waitingCount: 0,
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
      scoreboard: [{ nickname: 'Bia', buyIns: 1, stack: 0, net: 0, seated: false, isBot: false }],
    })
    expect(useTableStore.getState().ending).toEqual({
      kind: 'closed',
      scoreboard: [{ nickname: 'Bia', buyIns: 1, stack: 0, net: 0, seated: false, isBot: false }],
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
