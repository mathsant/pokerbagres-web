import { useSoundStore } from '../sound'

/** "Som" or "Mudo", as it is now; a click changes it (RF-020). */
export function SoundButton() {
  const muted = useSoundStore((s) => s.muted)
  const toggle = useSoundStore((s) => s.toggle)
  return (
    <button
      type="button"
      onClick={toggle}
      aria-label={muted ? 'Mudo. Ligar o som' : 'Som. Deixar mudo'}
    >
      {muted ? 'Mudo' : 'Som'}
    </button>
  )
}
