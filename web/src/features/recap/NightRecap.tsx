import { useEffect, useMemo, useRef, useState } from 'react'
import type { Award, NightRecap as Recap, ScoreRow } from '../../generated/messages'
import { BotBadge } from '../../shared/components/BotBadge'
import { Button } from '../../shared/components/Button'
import { PlayingCard } from '../../shared/components/PlayingCard'
import { DELETED_ACCOUNT, formatDay } from '../../shared/format'
import styles from './NightRecap.module.css'
import { recapImage } from './recapImage'
import { AWARDS, awardReason, awardValue } from './recapText'
import { canShareImage, downloadImage, shareImage } from './share'
import { showOrder } from './show/order'
import { RecapShow } from './show/RecapShow'
import { useRecapShow } from './show/useRecapShow'

interface Props {
  /** The code of the table: the show opens by itself once for each one. */
  code: string
  recap: Recap
  scoreboard: ScoreRow[]
}

// What each button does with the image; true when it was saved.
const share = async (file: File) => (await shareImage(file)) === 'downloaded'
const save = (file: File) => {
  downloadImage(file)
  return true
}

/**
 * The recap of a private table that closed: its awards, and an image to share or
 * save (spec 015). The first time, the show of the awards comes over it (spec 018).
 */
export function NightRecap({ code, recap, scoreboard }: Props) {
  const show = useRecapShow(code)
  const inShow = useMemo(() => showOrder(recap.awards), [recap.awards])
  const image = useRef<Promise<File> | null>(null)
  const [sharing] = useState(canShareImage)
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState('')

  // Made ahead: some browsers only open the share menu right after the click.
  useEffect(() => {
    const making = recapImage(recap, scoreboard)
    making.catch(() => undefined) // the button tries again, and tells
    image.current = making
  }, [recap, scoreboard])

  async function withImage(action: (file: File) => Promise<boolean> | boolean) {
    setBusy(true)
    setMessage('')
    try {
      const file = await (image.current ?? recapImage(recap, scoreboard))
      if (await action(file)) setMessage('Imagem baixada.')
    } catch {
      image.current = null
      setMessage('Não deu para criar a imagem. Tente de novo.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      {show.open && inShow.length > 0 && (
        <RecapShow awards={inShow} onSeen={show.onSeen} onClose={show.onClose} />
      )}
      <header className={styles.header}>
        <h1 className={styles.title}>Resenha da noite</h1>
        <p className={styles.subtitle}>
          {recap.tableName} · {formatDay(recap.startedAt)} · {recap.hands} mãos
        </p>
      </header>
      <ul className={styles.awards} aria-label="Prêmios da noite">
        {recap.awards.map((a) => (
          <AwardItem key={a.kind} award={a} />
        ))}
      </ul>
      <div className={styles.share}>
        {sharing && (
          <Button onClick={() => void withImage(share)} disabled={busy}>
            Compartilhar imagem
          </Button>
        )}
        <Button
          variant={sharing ? 'secondary' : 'primary'}
          onClick={() => void withImage(save)}
          disabled={busy}
        >
          Baixar imagem
        </Button>
        {show.button && (
          <Button variant="secondary" onClick={show.start}>
            {show.button}
          </Button>
        )}
        <p role="status" className={styles.message}>
          {message}
        </p>
      </div>
    </>
  )
}

function AwardItem({ award }: { award: Award }) {
  const { title, emoji } = AWARDS[award.kind]
  const value = awardValue(award)
  return (
    <li className={styles.award}>
      <span aria-hidden="true" className={styles.emoji}>
        {emoji}
      </span>
      <div className={styles.body}>
        <h2 className={styles.kind}>{title}</h2>
        <p className={styles.names}>
          {award.players.map((p, i) => (
            <span key={i} className={styles.name}>
              {p.isDeleted ? DELETED_ACCOUNT : p.nickname}
              {p.isBot && <BotBadge />}
            </span>
          ))}
          {value && <span className={styles.value}>{value}</span>}
        </p>
        <p className={styles.reason}>{awardReason(award)}</p>
        {award.kind === 'bad_beat' && (
          <div className={styles.cards}>
            <Cards label="Cartas de quem perdeu" cards={award.players[0]?.holeCards} />
            <Cards label="Cartas da mesa" cards={award.board} />
          </div>
        )}
      </div>
    </li>
  )
}

function Cards({ label, cards = [] }: { label: string; cards?: string[] | undefined }) {
  return (
    <div role="group" aria-label={label} className={styles.hand}>
      {cards.map((c) => (
        <PlayingCard key={c} card={c} width={36} />
      ))}
    </div>
  )
}
