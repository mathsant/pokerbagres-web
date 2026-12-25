import { useEffect, useRef, useState, type CSSProperties } from 'react'
import { useSoundStore } from '../sound'
import styles from './SoundButton.module.css'

const WIDTH = 264
const MARGIN = 12

interface Props {
  /** A touch outside only closes the panel, and does nothing to what is there. */
  shield?: boolean
}

/** "Som" or "Mudo", as it is now; it opens the volume (spec 019, RF-001). */
export function SoundButton({ shield = false }: Props) {
  const volume = useSoundStore((s) => s.volume)
  const muted = useSoundStore((s) => s.muted)
  const toggle = useSoundStore((s) => s.toggle)
  const setVolume = useSoundStore((s) => s.setVolume)
  const [at, setAt] = useState<{ left: number; top: number } | null>(null)
  const box = useRef<HTMLDivElement>(null)
  const button = useRef<HTMLButtonElement>(null)
  const slider = useRef<HTMLInputElement>(null)
  // The volume when the drag began: a drag to 0 goes back to it, not to 1.
  const before = useRef(volume)
  const open = at !== null

  useEffect(() => {
    if (!open) return
    slider.current?.focus()
    const close = () => {
      setAt(null)
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      // Only the panel closes, and not the show or dialog it is over.
      e.preventDefault()
      e.stopPropagation()
      close()
      button.current?.focus()
    }
    const onDown = (e: PointerEvent) => {
      if (!box.current?.contains(e.target as Node)) close()
    }
    window.addEventListener('keydown', onKey, true)
    window.addEventListener('pointerdown', onDown)
    window.addEventListener('resize', close)
    return () => {
      window.removeEventListener('keydown', onKey, true)
      window.removeEventListener('pointerdown', onDown)
      window.removeEventListener('resize', close)
    }
  }, [open])

  function show() {
    const r = button.current?.getBoundingClientRect()
    if (!r) return
    const most = window.innerWidth - WIDTH - MARGIN
    setAt({ left: Math.max(MARGIN, Math.min(r.right - WIDTH, most)), top: r.bottom + 8 })
  }

  const level = muted ? 0 : volume
  return (
    <div ref={box} className={styles.sound}>
      <button
        ref={button}
        type="button"
        aria-expanded={open}
        aria-label={muted ? 'Mudo. Mudar o volume' : `Som em ${volume}. Mudar o volume`}
        onClick={() => {
          if (open) setAt(null)
          else show()
        }}
      >
        {muted ? 'Mudo' : 'Som'}
      </button>
      {open && shield && (
        <div
          className={styles.shield}
          onClick={() => {
            setAt(null)
          }}
        />
      )}
      {at && (
        <div
          role="group"
          aria-label="Volume do som"
          className={styles.panel}
          style={{ ...at, width: WIDTH }}
          onKeyDown={(e) => {
            e.stopPropagation() // the arrows move the slider, and nothing else
          }}
        >
          <button
            type="button"
            className={styles.mute}
            aria-label={muted ? 'Ligar o som' : 'Silenciar'}
            title={muted ? 'Ligar o som' : 'Silenciar'}
            onClick={toggle}
          >
            <Speaker level={level} />
          </button>
          <input
            ref={slider}
            type="range"
            min={0}
            max={100}
            step={1}
            value={level}
            aria-label="Volume"
            className={styles.slider}
            style={{ '--level': `${level}%` } as CSSProperties}
            onPointerDown={() => {
              before.current = volume
            }}
            onKeyDown={() => {
              before.current = volume
            }}
            onChange={(e) => {
              setVolume(Number(e.target.value), before.current)
            }}
          />
          <output className={styles.level}>{level}</output>
        </div>
      )}
    </div>
  )
}

/** A speaker with no wave, one or two; crossed out when silent. */
function Speaker({ level }: { level: number }) {
  return (
    <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true">
      <path d="M4 9v6h4l5 4.5v-15L8 9z" fill="currentColor" />
      <g fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
        {level === 0 && <path d="m16.5 9.5 5 5m0-5-5 5" />}
        {level > 0 && <path d="M16 9.5a4 4 0 0 1 0 5" />}
        {level > 50 && <path d="M18.6 6.8a8 8 0 0 1 0 10.4" />}
      </g>
    </svg>
  )
}
