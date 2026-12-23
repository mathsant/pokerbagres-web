import { afterEach, describe, expect, it, vi } from 'vitest'
import { loadMuted, saveMuted } from './mutedPlayers'

afterEach(() => {
  vi.restoreAllMocks()
  window.localStorage.clear()
})

describe('mutedPlayers', () => {
  it('keeps a list per table', () => {
    saveMuted('AAAA', ['p1'])
    expect(loadMuted('AAAA')).toEqual(['p1'])
    expect(loadMuted('BBBB')).toEqual([])
  })

  it('survives broken or blocked storage', () => {
    window.localStorage.setItem('pokerbagres.muted.AAAA', '{oops')
    expect(loadMuted('AAAA')).toEqual([])
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    expect(() => {
      saveMuted('AAAA', ['p1'])
    }).not.toThrow()
  })
})
