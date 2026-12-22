import { describe, expect, it } from 'vitest'
import type { Seat } from '../../generated/messages'
import { lastActionTag } from './labels'

const seat = (lastAction: string, streetBet = 0): Seat => ({
  seat: 0,
  nickname: 'Ana',
  stack: 1000,
  status: 'active',
  connected: true,
  inHand: true,
  allIn: false,
  streetBet,
  lastAction,
  holeCards: null,
  leavingAfterHand: false,
})

describe('lastActionTag', () => {
  it('shows the action of this street', () => {
    expect(lastActionTag(seat('call', 200), true)).toEqual({ text: 'Pagou 200', hot: false })
    expect(lastActionTag(seat('raise', 600), true)).toEqual({
      text: 'Aumentou para 600',
      hot: true,
    })
  })

  it('drops check, call, bet and raise when the street is over', () => {
    for (const a of ['check', 'call', 'bet', 'raise']) {
      expect(lastActionTag(seat(a), false)).toBeNull()
    }
  })

  it('keeps fold and all-in until the end of the hand', () => {
    expect(lastActionTag(seat('fold'), false)).toEqual({ text: 'Desistiu', hot: false })
    expect(lastActionTag(seat('all_in'), false)).toEqual({ text: 'All-in', hot: true })
  })
})
