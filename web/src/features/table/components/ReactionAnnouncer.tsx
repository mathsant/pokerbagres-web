import { REACTIONS } from '../labels'
import { useTableStore } from '../tableStore'

/** Tells screen readers about reactions, after what they are saying (RF-035). */
export function ReactionAnnouncer() {
  const reactions = useTableStore((s) => s.reactions)
  const seats = useTableStore((s) => s.view?.seats)
  const text = Object.entries(reactions)
    .sort(([, a], [, b]) => a.id - b.id)
    .map(([seat, { kind }]) => {
      const name = REACTIONS.find((r) => r.kind === kind)?.name ?? ''
      return `${seats?.[Number(seat)]?.nickname ?? 'Alguém'} reagiu: ${name}`
    })
    .join('. ')
  return (
    <p className="visually-hidden" aria-live="polite">
      {text}
    </p>
  )
}
