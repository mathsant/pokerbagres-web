import type { Pot } from '../../../generated/messages'
import { formatChips } from '../../../shared/format'
import { geometry, type Mode } from '../layout'
import styles from './PotDisplay.module.css'
import { PotVessel } from './PotVessel'

interface Props {
  mode: Mode
  /** Id of the table, which says the paint of the pot. */
  table: string
  /** Total of the pot, with the bets of the round; null once it was paid. */
  amount: number | null
  /** Already in the middle: the chips inside the pot. */
  chipsAmount: number
  pots: Pot[]
  /** Open cards reach under the pot: it gets a background to stay readable. */
  overCards?: boolean
}

/** The pot in the middle, with the side pots when there are any. */
export function PotDisplay({ mode, table, amount, chipsAmount, pots, overCards }: Props) {
  const g = geometry(mode)
  const [x, y] = g.pot
  return (
    <div
      className={[styles.pot, overCards && styles.overCards].filter(Boolean).join(' ')}
      style={{ left: x - g.potWidth / 2, top: y }}
    >
      <div className={styles.row}>
        <PotVessel table={table} chipsAmount={chipsAmount} width={g.potWidth} />
        {amount !== null && (
          <div className={styles.text}>
            <small className={styles.label}>Pote</small>
            <span className={styles.amount}>{formatChips(amount)}</span>
          </div>
        )}
      </div>
      {amount !== null && pots.length > 1 && (
        <ul className={styles.side} aria-label="Potes">
          {pots.map((p, i) => (
            <li key={i}>
              {i === 0 ? 'Principal' : `Paralelo ${i}`}: {formatChips(p.amount)}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
