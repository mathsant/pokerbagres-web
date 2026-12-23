import type { ComponentProps } from 'react'
import styles from './FlipCard.module.css'
import { PlayingCard } from './PlayingCard'

interface Props extends Omit<ComponentProps<typeof PlayingCard>, 'className'> {
  /** Draws both sides, for the animation to turn the card from its back. */
  turning?: boolean | undefined
}

/**
 * A card that can turn (design/components.md#playingcard). Without `card`
 * only the back exists: nothing in the page tells what it is.
 */
export function FlipCard({ turning = false, ...card }: Props) {
  if (!turning || !card.card) return <PlayingCard {...card} />
  return (
    <div className={styles.flip} data-flip>
      <div className={styles.front}>
        <PlayingCard {...card} />
      </div>
      <div className={styles.behind} aria-hidden="true">
        <PlayingCard {...(card.width === undefined ? {} : { width: card.width })} />
      </div>
    </div>
  )
}
