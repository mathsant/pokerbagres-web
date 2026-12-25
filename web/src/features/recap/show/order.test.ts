import { describe, expect, it } from 'vitest'
import type { Award, AwardKind } from '../../../generated/messages'
import { showOrder, TIMING } from './order'

const award = (kind: AwardKind): Award => ({ kind, value: 1, players: [] })

describe('showOrder', () => {
  it('leaves the shark and the catfish to the end', () => {
    const page: AwardKind[] = ['shark', 'catfish', 'atm', 'all_in_king', 'biggest_pot', 'bad_beat']
    expect(showOrder(page.map(award)).map((a) => a.kind)).toEqual([
      'atm',
      'all_in_king',
      'biggest_pot',
      'bad_beat',
      'shark',
      'catfish',
    ])
  })

  it('skips the awards nobody earned', () => {
    expect(showOrder([award('shark'), award('biggest_pot')]).map((a) => a.kind)).toEqual([
      'biggest_pot',
      'shark',
    ])
  })
})

describe('TIMING', () => {
  it.each(Object.entries(TIMING))('%s reveals early and leaves time to read', (_, t) => {
    expect(t.revealAt).toBeLessThanOrEqual(3)
    expect(t.duration - t.revealAt).toBeGreaterThanOrEqual(4)
    expect(t.duration).toBeLessThanOrEqual(10)
  })
})
