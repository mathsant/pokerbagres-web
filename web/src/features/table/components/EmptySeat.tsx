import { geometry, type Mode } from '../layout'
import styles from './seat.module.css'

interface Props {
  position: number
  mode: Mode
  copied: boolean
  onCopy: () => void
  /** Only for the host: the seat offers a bot instead of the invite (RF-004). */
  onAddBot?: (() => void) | undefined
}

/**
 * A free seat. The host gets "Adicionar bot" ("Pôr bot" on the phone); the
 * others get "Lugar vago", which copies the invite (RF-037).
 */
export function EmptySeat({ position, mode, copied, onCopy, onAddBot }: Props) {
  const g = geometry(mode)
  const [x, y, k] = g.plates[position] ?? [0, 0, 1]
  const half = mode === 'desk' ? [98, 34] : [49, 24]
  const style = { left: x - (half[0] ?? 0), top: y - (half[1] ?? 0), transform: `scale(${k})` }
  const cls = [styles.plate, styles.empty].join(' ')
  if (onAddBot) {
    return (
      <button type="button" className={cls} style={style} onClick={onAddBot}>
        {mode === 'desk' ? 'Adicionar bot' : 'Pôr bot'}
      </button>
    )
  }
  return (
    <button
      type="button"
      className={cls}
      style={style}
      onClick={onCopy}
      aria-label={copied ? 'Link copiado' : 'Lugar vago. Copiar convite'}
    >
      {copied ? 'Link copiado' : 'Lugar vago'}
    </button>
  )
}
