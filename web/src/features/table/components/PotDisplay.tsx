import type { Pot } from '../../../generated/messages'
import { ChipStack } from '../../../shared/components/ChipStack'
import { formatChips } from '../../../shared/format'
import { geometry, type Mode } from '../layout'
import styles from './PotDisplay.module.css'

interface Props {
  mode: Mode
  /** Total of the pot, with the bets of the round. */
  amount: number
  /** Already in the middle: draws the pile. */
  chipsAmount: number
  pots: Pot[]
  /** Open cards reach under the pot: it gets a background to stay readable. */
  overCards?: boolean
}

/** The pot in the middle, with the side pots when there are any. */
export function PotDisplay({ mode, amount, chipsAmount, pots, overCards }: Props) {
  const g = geometry(mode)
  const [x, y] = g.pot
  return (
    <div
      className={[styles.pot, overCards && styles.overCards].filter(Boolean).join(' ')}
      style={{ left: x, top: y }}
    >
      {chipsAmount > 0 && <ChipStack amount={chipsAmount} width={g.potStack} />}
      <div className={styles.text}>
        <small className={styles.label}>Pote</small>
        <span className={styles.amount}>{formatChips(amount)}</span>
        {pots.length > 1 && (
          <ul className={styles.side} aria-label="Potes">
            {pots.map((p, i) => (
              <li key={i}>
                {i === 0 ? 'Principal' : `Paralelo ${i}`}: {formatChips(p.amount)}
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}
