import { useState } from 'react'
import { markShowSeen, wasShowSeen } from './seenShow'
import { has3D, prefersReducedMotion } from './support'

/** Apart from the page: only who sees the show downloads the 3D (RF-023). */
export const loadStage = () => import('./stage')

/** How the show ended: over or skipped, not ready in time, or broken. */
export type ShowEnd = 'done' | 'slow' | 'failed'

/**
 * Whether the show covers the page of the recap. It opens by itself once in
 * each browser (RF-001), and by the button after that.
 */
export function useRecapShow(code: string) {
  const [seen, setSeen] = useState(() => wasShowSeen(code))
  const [open, setOpen] = useState(() => !seen && has3D() && !prefersReducedMotion())
  const [available, setAvailable] = useState(has3D)

  return {
    open,
    /** The text of the button; null when the show cannot be shown. */
    button: available ? (seen ? 'Rever o show' : 'Ver o show') : null,
    start: () => {
      setOpen(true)
    },
    onSeen: () => {
      markShowSeen(code)
      setSeen(true)
    },
    onClose: (how: ShowEnd) => {
      setOpen(false)
      if (how === 'done') return
      setAvailable(false)
      // Late is not lost: the button shows up when the download ends (RF-021).
      if (how === 'slow') {
        loadStage().then(
          () => {
            setAvailable(true)
          },
          () => undefined,
        )
      }
    },
  }
}
