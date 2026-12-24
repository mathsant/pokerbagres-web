import { useEffect, useState } from 'react'
import type { Clock } from '../../../generated/messages'
import { clockProgress, type ClockTotals } from '../clock'
import styles from './TurnClock.module.css'

interface Props {
  clock: Clock
  totals: ClockTotals
  /** performance.now() when the state with this clock arrived. */
  receivedAt: number
  className?: string
}

/** Ticks every 100 ms while mounted. */
export function useNow(): number {
  const [now, setNow] = useState(() => performance.now())
  useEffect(() => {
    const id = setInterval(() => {
      setNow(performance.now())
    }, 100)
    return () => {
      clearInterval(id)
    }
  }, [])
  return now
}

/**
 * The bar of the turn: amber while the turn time lasts, #FF7A5C on the
 * reserve (RF-018). It is drawn again from each table_state; the server
 * owns the real timer.
 */
export function TurnClock({ clock, totals, receivedAt, className }: Props) {
  const now = useNow()
  const p = clockProgress(clock, totals, Math.max(0, now - receivedAt))
  const label = p.phase === 'turn' ? 'Tempo da vez' : 'Tempo de reserva'
  return (
    <div
      className={[styles.clock, p.phase === 'reserve' && styles.reserve, className]
        .filter(Boolean)
        .join(' ')}
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(p.fraction * 100)}
      aria-valuetext={`${p.seconds} s`}
      data-phase={p.phase}
    >
      <span style={{ transform: `scaleX(${p.fraction})` }} />
    </div>
  )
}
