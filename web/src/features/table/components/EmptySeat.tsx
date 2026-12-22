import { geometry, type Mode } from '../layout'
import styles from './seat.module.css'

interface Props {
  position: number
  mode: Mode
  copied: boolean
  onCopy: () => void
}

/** A free seat: "Lugar vago"; touching it copies the invite (RF-037). */
export function EmptySeat({ position, mode, copied, onCopy }: Props) {
  const g = geometry(mode)
  const [x, y, k] = g.plates[position] ?? [0, 0, 1]
  const half = mode === 'desk' ? [98, 34] : [49, 24]
  return (
    <button
      type="button"
      className={[styles.plate, styles.empty].join(' ')}
      style={{ left: x - (half[0] ?? 0), top: y - (half[1] ?? 0), transform: `scale(${k})` }}
      onClick={onCopy}
      aria-label={copied ? 'Link copiado' : 'Lugar vago. Copiar convite'}
    >
      {copied ? 'Link copiado' : 'Lugar vago'}
    </button>
  )
}
