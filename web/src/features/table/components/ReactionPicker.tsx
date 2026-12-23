import { useEffect, useRef, useState } from 'react'
import { REACTIONS } from '../labels'
import { useTableStore } from '../tableStore'
import styles from './reactions.module.css'

/** "Reagir" and the six reactions; off while the player must wait (RF-026). */
export function ReactionPicker() {
  const coolingDown = useTableStore((s) => s.coolingDown)
  const react = useTableStore((s) => s.react)
  const [open, setOpen] = useState(false)
  const box = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    const onDown = (e: PointerEvent) => {
      if (!box.current?.contains(e.target as Node)) setOpen(false)
    }
    window.addEventListener('keydown', onKey)
    window.addEventListener('pointerdown', onDown)
    return () => {
      window.removeEventListener('keydown', onKey)
      window.removeEventListener('pointerdown', onDown)
    }
  }, [open])

  return (
    <div className={styles.picker} ref={box}>
      {open && (
        <div className={styles.options} role="group" aria-label="Reações">
          {REACTIONS.map(({ kind, emoji, name }) => (
            <button
              key={kind}
              type="button"
              aria-label={name}
              title={name}
              onClick={() => {
                react(kind)
                setOpen(false)
              }}
            >
              <span aria-hidden="true">{emoji}</span>
            </button>
          ))}
        </div>
      )}
      <button
        type="button"
        className={styles.toggle}
        aria-expanded={open}
        disabled={coolingDown}
        onClick={() => {
          setOpen(!open)
        }}
      >
        Reagir
      </button>
    </div>
  )
}
