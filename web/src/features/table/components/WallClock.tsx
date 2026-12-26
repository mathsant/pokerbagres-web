import type { TableInfo } from '../../../generated/messages'
import { useElapsed } from '../../../shared/useElapsed'
import { geometry, type Mode } from '../layout'
import styles from './WallClock.module.css'

/** 4:05, and 1:04:05 from one hour on. */
export function playTimeText(ms: number): string {
  const s = Math.floor(ms / 1000)
  const two = (n: number) => String(n).padStart(2, '0')
  const hours = Math.floor(s / 3600)
  const minutes = Math.floor(s / 60) % 60
  return `${hours > 0 ? `${hours}:${two(minutes)}` : minutes}:${two(s % 60)}`
}

interface Props {
  table: Pick<TableInfo, 'playTimeMs' | 'playTimeRunning'>
  /** performance.now() when the state arrived. */
  receivedAt: number
  mode: Mode
}

/** How long the table has played, on the wall behind it (spec 019, RF-007). */
export function WallClock({ table, receivedAt, mode }: Props) {
  const elapsed = useElapsed(table.playTimeMs ?? 0, receivedAt, table.playTimeRunning)
  if (table.playTimeMs == null) return null
  const [left, top] = geometry(mode).wallClock
  return (
    <div
      role="timer"
      aria-label="Tempo de jogo"
      className={[styles.clock, styles[mode]].join(' ')}
      style={{ left, top }}
    >
      {playTimeText(elapsed)}
    </div>
  )
}
