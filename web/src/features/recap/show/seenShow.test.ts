import { beforeEach, describe, expect, it, vi } from 'vitest'
import { markShowSeen, wasShowSeen } from './seenShow'

describe('seenShow', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('remembers one table at a time', () => {
    expect(wasShowSeen('AAAA')).toBe(false)
    markShowSeen('AAAA')
    expect(wasShowSeen('AAAA')).toBe(true)
    expect(wasShowSeen('BBBB')).toBe(false)
  })

  it('does not fail with the storage blocked', () => {
    const set = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    expect(() => {
      markShowSeen('AAAA')
    }).not.toThrow()
    set.mockRestore()
  })
})
