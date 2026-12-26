import { useEffect, useEffectEvent, useLayoutEffect, useRef, useState } from 'react'
import type { Award } from '../../../generated/messages'
import { BotBadge } from '../../../shared/components/BotBadge'
import { DELETED_ACCOUNT } from '../../../shared/format'
import { SoundButton } from '../../table/components/SoundButton'
import { unlockSoundOnTouch } from '../../table/sound'
import { AWARDS, awardReason, awardValue } from '../recapText'
import styles from './RecapShow.module.css'
import type { Stage } from './stage'
import { loadStage, type ShowEnd } from './useRecapShow'

/** How long the show may take to be ready (RF-021). */
const PATIENCE = 5000

interface Props {
  /** In the order of the show. */
  awards: Award[]
  onSeen: () => void
  onClose: (how: ShowEnd) => void
}

/**
 * The show of the recap (spec 018): one award at a time over the whole screen,
 * each with its 3D scene. The texts are HTML over it, and the stage has the
 * clock that says when the winner shows up and when the next one comes.
 */
export function RecapShow({ awards, onSeen, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const host = useRef<HTMLDivElement>(null)
  const [stage, setStage] = useState<Stage | null>(null)
  const [index, setIndex] = useState(0)
  const [revealed, setRevealed] = useState(false)

  useLayoutEffect(() => {
    if (dialog.current?.open !== false) return
    dialog.current.showModal()
    dialog.current.focus() // Enter and space go on, not to the first button
  }, [])
  useEffect(unlockSoundOnTouch, [])

  function next() {
    if (index + 1 >= awards.length) {
      onClose('done')
      return
    }
    setRevealed(false)
    setIndex(index + 1)
  }

  const onReady = useEffectEvent((ready: Stage) => {
    onSeen()
    setStage(ready)
  })
  const onEnd = useEffectEvent(next)
  const onBroken = useEffectEvent((how: ShowEnd) => {
    onClose(how)
  })
  const build = useEffectEvent(async (into: HTMLElement, isGone: () => boolean) => {
    const { createStage } = await loadStage()
    if (isGone()) return null
    return createStage(into, awards, {
      onReveal: () => {
        setRevealed(true)
      },
      onEnd: () => {
        onEnd()
      },
      onError: () => {
        if (!isGone()) onBroken('failed')
      },
    })
  })

  useEffect(() => {
    if (!host.current) return
    let gone = false
    let built: Stage | null = null
    const late = setTimeout(() => {
      onBroken('slow')
    }, PATIENCE)
    build(host.current, () => gone).then(
      (s) => {
        clearTimeout(late)
        if (gone) s?.dispose()
        else if (s) {
          built = s
          onReady(s)
        }
      },
      () => {
        clearTimeout(late)
        if (!gone) onBroken('failed')
      },
    )
    return () => {
      gone = true
      clearTimeout(late)
      built?.dispose()
    }
  }, [])

  useEffect(() => {
    stage?.play(index)
  }, [stage, index])

  function advance() {
    if (revealed) next()
    else stage?.reveal()
  }

  function skip() {
    onSeen()
    onClose('done')
  }

  const award = awards[index]
  if (!award) return null
  const last = index + 1 === awards.length
  return (
    <dialog
      ref={dialog}
      className={styles.show}
      tabIndex={-1}
      data-kind={stage ? award.kind : undefined}
      aria-label="Show da resenha"
      onCancel={(e) => {
        e.preventDefault()
        skip()
      }}
      onKeyDown={(e) => {
        const goesOn =
          e.key === 'ArrowRight' ||
          (e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' '))
        if (goesOn && !e.repeat) advance()
      }}
    >
      <div ref={host} aria-hidden="true" className={styles.stage} />
      {stage && (
        <button
          type="button"
          className={styles.advance}
          aria-label={
            revealed ? (last ? 'Ir para a resenha' : 'Próximo prêmio') : 'Revelar quem ganhou'
          }
          onClick={advance}
        />
      )}
      <div className={styles.top}>
        <div
          className={styles.progress}
          role="img"
          aria-label={`Prêmio ${index + 1} de ${awards.length}`}
        >
          {awards.map((a, i) => (
            <span key={a.kind} className={i <= index ? styles.past : undefined} />
          ))}
        </div>
        <div className={styles.controls}>
          <SoundButton shield />
          <button type="button" onClick={skip}>
            Pular
          </button>
        </div>
      </div>
      {stage ? (
        <div className={styles.caption} aria-live="polite" aria-atomic="true">
          <Caption key={award.kind} award={award} revealed={revealed} />
        </div>
      ) : (
        <p role="status" className={styles.loading}>
          Preparando o show…
        </p>
      )}
    </dialog>
  )
}

function Caption({ award, revealed }: { award: Award; revealed: boolean }) {
  const value = awardValue(award)
  const many = award.players.length > 2
  return (
    <>
      <h2 className={styles.kind}>{AWARDS[award.kind].title}</h2>
      {revealed && (
        <div className={styles.winner}>
          <p className={many ? `${styles.names} ${styles.many}` : styles.names}>
            {award.players.map((p, i) => (
              <span key={i} className={styles.name}>
                {p.isDeleted ? DELETED_ACCOUNT : p.nickname}
                {p.isBot && <BotBadge />}
              </span>
            ))}
          </p>
          {value && <p className={styles.value}>{value}</p>}
          <p className={styles.reason}>{awardReason(award)}</p>
        </div>
      )}
    </>
  )
}
