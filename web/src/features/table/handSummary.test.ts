import { describe, expect, it } from 'vitest'
import { allInRunout, dealt, foldedOut } from '../../test/tableStates'
import { summarizeHand } from './handSummary'

const names = { 0: 'Ana', 1: 'Bia', 2: 'Caio' }

describe('summarizeHand', () => {
  it('showdown: result, net, own cards, board and the cards the others opened', () => {
    const s = summarizeHand(allInRunout(3).next, names)
    expect(s).toMatchObject({
      handSeq: 1,
      text: 'Você venceu 15.000 com um par de ases',
      net: 10000,
      holeCards: ['As', 'Ad'],
      board: ['2c', '7d', 'Qs', '9h', '3s'],
    })
    expect(s?.shown.map((x) => [x.nickname, x.cards.join(' '), x.hand])).toEqual([
      ['Bia', 'Kc Kh', 'um par de reis'],
      ['Caio', 'Jc Jh', 'um par de reis'],
    ])
  })

  it('everyone folded: no card of anybody else', () => {
    const s = summarizeHand(foldedOut().next, names)
    expect(s?.shown).toEqual([])
    expect(s).toMatchObject({ net: 75, text: 'Você venceu 125' })
    expect(JSON.stringify(s).match(/[2-9TJQKA][shdc]\b/g)).toEqual(['As', 'Ad'])
  })

  it('out of the hand: no cards and no net, even in the seat of who won', () => {
    const { next } = allInRunout(3)
    next.you = { seat: 0, status: 'active', isHost: false }
    const s = summarizeHand(next, names)
    expect(s).toMatchObject({
      net: null,
      holeCards: [],
      text: 'Ana leva 15.000 com um par de ases',
    })
    expect(s?.shown).toHaveLength(3)
  })

  it('is null while the hand runs', () => {
    expect(summarizeHand(dealt(3), names)).toBeNull()
  })
})
