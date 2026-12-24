import { describe, expect, it } from 'vitest'
import { parseChips } from './format'

describe('parseChips', () => {
  it.each([
    ['1350', 1350],
    ['1.350', 1350],
    ['1.234.567', 1234567],
    [' 400 ', 400],
    ['0', 0],
  ])('reads %j', (text, amount) => {
    expect(parseChips(text)).toBe(amount)
  })

  it.each(['', ' ', 'abc', '2k', '-400', '+400', '1.5', '1,5', '13.50', '1e3'])(
    'refuses %j',
    (text) => {
      expect(parseChips(text)).toBeNull()
    },
  )
})
