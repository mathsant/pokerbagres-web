import { useState } from 'react'
import type { AwardKind } from '../../generated/messages'
import { Button } from '../../shared/components/Button'
import { AWARDS } from '../recap/recapText'
import { RecapShow } from '../recap/show/RecapShow'
import { has3D } from '../recap/show/support'
import type { ShowEnd } from '../recap/show/useRecapShow'
import { ScoreboardTable } from '../table/components/ScoreboardPanel'
import allInKing from './images/all-in-king.webp'
import atm from './images/atm.webp'
import badBeat from './images/bad-beat.webp'
import biggestPot from './images/biggest-pot.webp'
import catfish from './images/catfish.webp'
import shark from './images/shark.webp'
import { Sample } from './Sample'
import styles from './landing.module.css'
import { SAMPLE_AWARDS, SAMPLE_SCORES } from './sampleNight'

/** Pictures of the scenes of the show, the best and the worst of the night first. */
const SCENES: { kind: AwardKind; image: string }[] = [
  { kind: 'shark', image: shark },
  { kind: 'catfish', image: catfish },
  { kind: 'biggest_pot', image: biggestPot },
  { kind: 'all_in_king', image: allInKing },
  { kind: 'bad_beat', image: badBeat },
  { kind: 'atm', image: atm },
]

const nothing = () => undefined

/** The recap and the scoreboard, with the real show over a made-up night. */
export function RecapSection() {
  const [open, setOpen] = useState(false)
  const [message, setMessage] = useState('')

  function start() {
    const can = has3D()
    setOpen(can)
    setMessage(can ? '' : 'Este aparelho não mostra o show em 3D.')
  }

  function close(how: ShowEnd) {
    setOpen(false)
    if (how !== 'done') setMessage('Não deu para abrir o show. Tente de novo.')
  }

  return (
    <section className={[styles.wrap, styles.recap].join(' ')}>
      {open && <RecapShow awards={SAMPLE_AWARDS} onSeen={nothing} onClose={close} />}
      <div className={styles.recapTop}>
        <h2 className={styles.h2}>A noite acaba em resenha</h2>
        <div className={styles.recapText}>
          <p>
            Quando a mesa privada fecha, os prêmios da noite saem num show em 3D. Depois, é só
            mandar a imagem no grupo.
          </p>
          <Button variant="light" onClick={start}>
            Ver o show
          </Button>
          {message && <p role="alert">{message}</p>}
        </div>
      </div>
      <ul className={styles.scenes} aria-label="Prêmios da resenha">
        {SCENES.map(({ kind, image }) => (
          <li key={kind}>
            <img src={image} alt="" width={600} height={400} loading="lazy" />
            <span>{AWARDS[kind].title}</span>
          </li>
        ))}
      </ul>
      <div className={styles.scores}>
        <div className={styles.text}>
          <h3 className={styles.h3}>O placar não esquece</h3>
          <p>
            Mãos ganhas, pilha e saldo de cada um, durante o jogo e no fim. Quem voltou para pegar
            mais fichas também aparece.
          </p>
        </div>
        <Sample className={styles.board}>
          <ScoreboardTable rows={SAMPLE_SCORES} label="Placar" />
        </Sample>
      </div>
    </section>
  )
}
