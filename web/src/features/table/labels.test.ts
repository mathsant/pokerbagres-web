import { describe, expect, it } from 'vitest'
import type { Seat } from '../../generated/messages'
import { lastActionTag, levelText, rejectText, seatBadge } from './labels'

const seat = (lastAction: string, streetBet = 0): Seat => ({
  seat: 0,
  playerId: 'p',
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
  joiningNextHand: false,
  bot: null,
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

describe('bot labels', () => {
  it('names the levels in pt-BR', () => {
    expect(levelText('easy')).toBe('Fácil')
    expect(levelText('medium')).toBe('Médio')
    expect(levelText('hard')).toBe('Difícil')
  })

  it('explains an invalid level', () => {
    expect(rejectText('invalid_level')).toBe('Esse nível de bot não existe.')
  })

  it('tags a seat that joins the next hand', () => {
    expect(seatBadge({ ...seat(''), joiningNextHand: true })).toBe('Entra na próxima')
    expect(seatBadge({ ...seat(''), leavingAfterHand: true })).toBe('Sai após a mão')
    expect(seatBadge({ ...seat(''), connected: false })).toBe('Desconectado')
    expect(seatBadge({ ...seat(''), connected: false, bot: { level: 'easy' } })).toBeNull()
    expect(seatBadge({ ...seat(''), status: 'sitting_out' })).toBe('De fora')
  })
})
