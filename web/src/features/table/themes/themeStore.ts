import { create } from 'zustand'
import { readStored, writeStored } from '../../../shared/storage'
import { CARD_BACKS, SCENES, TABLES, pick, type TableTheme } from './catalog'

export const THEME_KEY = 'pokerbagres.theme'

/** Reads what was stored; each part that is not in the catalog becomes the default. */
export function parseTheme(stored: string | null): TableTheme {
  let value: unknown = null
  try {
    value = JSON.parse(stored ?? 'null')
  } catch {
    // not ours: the default
  }
  const parts = (typeof value === 'object' && value !== null ? value : {}) as Partial<
    Record<keyof TableTheme, unknown>
  >
  const id = (list: readonly { id: string }[], part: unknown) => pick(list, String(part)).id
  return {
    scene: id(SCENES, parts.scene),
    table: id(TABLES, parts.table),
    cardBack: id(CARD_BACKS, parts.cardBack),
  }
}

interface ThemeStore {
  /** The look in use at every table of this browser. */
  theme: TableTheme
  apply: (theme: TableTheme) => void
}

/** The look of the table is only of this person: it never goes to the server. */
export const useThemeStore = create<ThemeStore>()((set) => ({
  theme: parseTheme(readStored(THEME_KEY)),
  apply: ({ scene, table, cardBack }) => {
    const theme = { scene, table, cardBack }
    writeStored(THEME_KEY, JSON.stringify(theme))
    set({ theme })
  },
}))
