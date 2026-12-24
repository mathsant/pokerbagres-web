import { afterEach, describe, expect, it, vi } from 'vitest'
import { DEFAULT_THEME } from './catalog'
import { THEME_KEY, parseTheme, useThemeStore } from './themeStore'

const BAR = { scene: 'corner-bar', table: 'tin', cardBack: 'azulejo' }

afterEach(() => {
  vi.restoreAllMocks()
  useThemeStore.setState({ theme: DEFAULT_THEME })
  window.localStorage.clear()
})

describe('parseTheme', () => {
  it.each([null, '', '{', 'null', '7', '"tin"', '[]', '{}'])('gives the default for %s', (v) => {
    expect(parseTheme(v)).toEqual(DEFAULT_THEME)
  })

  it('keeps the valid parts and drops the others', () => {
    expect(parseTheme(JSON.stringify({ ...BAR, extra: 1 }))).toEqual(BAR)
    expect(parseTheme(JSON.stringify({ ...BAR, table: 'gone' }))).toEqual({
      ...BAR,
      table: 'classic',
    })
    expect(parseTheme(JSON.stringify({ table: 'tin', scene: { a: 1 } }))).toEqual({
      ...DEFAULT_THEME,
      table: 'tin',
    })
  })
})

describe('themeStore', () => {
  it('stores what was applied, and only the three parts', () => {
    useThemeStore.getState().apply({ ...BAR, name: 'Boteco' } as typeof BAR)
    expect(useThemeStore.getState().theme).toEqual(BAR)
    expect(JSON.parse(window.localStorage.getItem(THEME_KEY) ?? '')).toEqual(BAR)
  })

  it('works until the page is loaded again when the storage is blocked', () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    useThemeStore.getState().apply(BAR)
    expect(useThemeStore.getState().theme).toEqual(BAR)
  })
})
