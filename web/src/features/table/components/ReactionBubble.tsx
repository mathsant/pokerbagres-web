import { useEffect } from 'react'
import { REACTIONS } from '../labels'
import { useTableStore } from '../tableStore'
import styles from './reactions.module.css'

const SHOWN_FOR = 2500

/** The last reaction of a seat, over its plate (RF-025). */
export function ReactionBubble({ seat }: { seat: number }) {
  const reaction = useTableStore((s) => s.reactions[seat])
  const clear = useTableStore((s) => s.clearReaction)
  const id = reaction?.id
  useEffect(() => {
    if (id === undefined) return
    const timer = setTimeout(clear, SHOWN_FOR, seat, id)
    return () => {
      clearTimeout(timer)
    }
  }, [id, seat, clear])
  if (!reaction) return null
  // Read by ReactionAnnouncer, so that it does not rename the plate.
  return (
    <span key={reaction.id} className={styles.bubble} aria-hidden="true">
      {REACTIONS.find((r) => r.kind === reaction.kind)?.emoji}
    </span>
  )
}
