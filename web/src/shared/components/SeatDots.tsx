import styles from './SeatDots.module.css'

interface Props {
  taken: number
  total: number
  /** The reader has one of the taken seats, shown in white. */
  mine?: boolean
  /** Text beside the dots; "N de M" when missing. */
  label?: string
}

/** Row of seats, taken and free (design/components.md#seatdots). The text says it all. */
export function SeatDots({ taken, total, mine = false, label = `${taken} de ${total}` }: Props) {
  return (
    <span className={styles.seats}>
      <span className={styles.dots} aria-hidden="true">
        {Array.from({ length: total }, (_, i) => (
          <span
            key={i}
            className={styles.dot}
            data-dot={mine && i === taken - 1 ? 'mine' : i < taken ? 'taken' : 'free'}
          />
        ))}
      </span>
      <span>{label}</span>
    </span>
  )
}
