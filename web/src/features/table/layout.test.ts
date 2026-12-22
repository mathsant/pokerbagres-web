import { describe, expect, it } from 'vitest'
import { fit, screenPosition } from './layout'

describe('screenPosition', () => {
  it('puts the player at the bottom and goes clockwise', () => {
    expect([0, 1, 2, 3, 4, 5].map((s) => screenPosition(s, 2, 6))).toEqual([4, 5, 0, 1, 2, 3])
  })

  it('spreads smaller tables', () => {
    expect([0, 1].map((s) => screenPosition(s, 1, 2))).toEqual([3, 0])
    expect([0, 1, 2].map((s) => screenPosition(s, 0, 3))).toEqual([0, 2, 4])
  })
})

describe('fit', () => {
  it('stands the table up on a phone and lays it down on a computer', () => {
    expect(fit(390, 844).mode).toBe('mob')
    expect(fit(1440, 900).mode).toBe('desk')
    expect(fit(800, 500).mode).toBe('desk')
  })
})
