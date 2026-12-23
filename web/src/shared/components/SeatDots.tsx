import styles from './SeatDots.module.css'

interface Props {
  taken: number
  total: number
  /** Text beside the dots; "N de M" when missing. */
  label?: string
}

/** Row of seats, taken and free (design/components.md#seatdots). The text says it all. */
export function SeatDots({ taken, total, label = `${taken} de ${total}` }: Props) {
  return (
    <span className={styles.seats}>
      <span className={styles.dots} aria-hidden="true">
        {Array.from({ length: total }, (_, i) => (
          <span key={i} className={styles.dot} data-dot={i < taken ? 'taken' : 'free'} />
        ))}
      </span>
      <span>{label}</span>
    </span>
  )
}
