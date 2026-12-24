import type { Revealed } from '../../../generated/messages'
import { handName } from '../handName'
import { geometry, type Mode } from '../layout'
import styles from './RevealedLabel.module.css'

interface Props {
  hand: Revealed
  position: number
  mode: Mode
  /** Whether the plate at this place is of who held the cards. */
  samePlate: boolean
}

/**
 * Name of a revealed hand, in the place of the tag of the last action (spec
 * 011, RF-008 and RF-009). Hidden from screen readers: the group of the cards
 * already says it.
 */
export function RevealedLabel({ hand, position, mode, samePlate }: Props) {
  const spot = geometry(mode).revealed[position]
  if (!spot) return null
  const { x, y, width, below } = spot
  const who = samePlate ? '' : hand.nickname
  const tag = hand.folded ? (who ? `${who} desistiu` : 'Desistiu') : who
  return (
    <div
      className={[styles.label, below ? styles.below : styles.above].join(' ')}
      style={{ left: x, top: y, width }}
      aria-hidden="true"
    >
      {tag && <span className={styles.folded}>{tag}</span>}
      {hand.rank && <span>{handName(hand.rank)}</span>}
    </div>
  )
}
