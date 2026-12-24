import type { CSSProperties } from 'react'
import type { Mode } from '../layout'
import { DEFAULT_THEME, SCENES, TABLES, pick, type TableTheme } from './catalog'

/** Behind the texts that may be over the scene or the rail: any art stays readable. */
export const SCRIM = { color: '#0E1118', percent: 82 }
/** Behind the texts over the felt: its own dark color. */
export const FELT_SCRIM_PERCENT = 55

const mix = (color: string, percent: number) =>
  `color-mix(in srgb, ${color} ${percent}%, transparent)`

/**
 * The background of the page and the colors behind the loose texts. The
 * default parts add nothing: the page stays as its own CSS draws it (RF-018).
 */
export function pageLook(theme: TableTheme, mode: Mode): CSSProperties {
  const look: Record<string, string> = {}
  const scrim = mix(SCRIM.color, SCRIM.percent)
  if (theme.scene !== DEFAULT_THEME.scene) {
    const { art, focus } = pick(SCENES, theme.scene)
    const x = mode === 'mob' ? focus : '50%'
    const plain = mode === 'mob' ? 'var(--bg-table-mobile)' : 'var(--bg-table-desktop)'
    look.background = `url("${art}") ${x} 0 / cover no-repeat, ${plain}`
    look['--on-scene'] = scrim
    look['--on-rim'] = scrim
  }
  if (theme.table !== DEFAULT_THEME.table) {
    const dark = pick(TABLES, theme.table).felt[2]
    look['--on-felt'] = mix(dark, FELT_SCRIM_PERCENT)
    look['--over-cards'] = mix(dark, 92)
    look['--on-rim'] = scrim
  }
  return look
}
