import { Button } from '../../../shared/components/Button'
import { PlayingCard } from '../../../shared/components/PlayingCard'
import { formatNet } from '../../../shared/format'
import type { HandSummary } from '../handSummary'
import { Dialog } from './Dialog'
import styles from './HandsPanel.module.css'

interface Props {
  /** Newest first. */
  hands: HandSummary[]
  /** The turn came while the list is open. */
  myTurn: boolean
  onClose: () => void
}

/** "Últimas mãos" (RF-029 to RF-033). */
export function HandsPanel({ hands, myTurn, onClose }: Props) {
  return (
    <Dialog title="Últimas mãos" onClose={onClose}>
      {myTurn && (
        <p className={styles.turn} role="status">
          Sua vez de jogar
        </p>
      )}
      {hands.length === 0 ? (
        <p className={styles.empty}>As mãos aparecem aqui quando terminam.</p>
      ) : (
        <ol className={styles.list} aria-label="Mãos terminadas">
          {hands.map((h) => (
            <li key={h.handSeq}>
              <p className={styles.head}>
                <span>Mão {h.handSeq}</span>
                <strong className={h.net !== null && h.net > 0 ? styles.gain : undefined}>
                  {h.net === null ? 'Fora da mão' : formatNet(h.net)}
                </strong>
              </p>
              <p>{h.text}</p>
              <Cards label="Suas cartas" cards={h.holeCards} />
              <Cards label="Mesa" cards={h.board} />
              {h.shown.map((s, i) => (
                <Cards key={i} label={openLabel(s)} cards={s.cards} />
              ))}
            </li>
          ))}
        </ol>
      )}
      <Button variant="light" size="md" fullWidth onClick={onClose}>
        {myTurn ? 'Voltar à mesa' : 'Fechar'}
      </Button>
    </Dialog>
  )
}

/** "Bia desistiu: um par de reis". */
function openLabel({ nickname, folded, hand }: HandSummary['shown'][number]): string {
  return `${nickname}${folded ? ' desistiu' : ''}${hand && `: ${hand}`}`
}

function Cards({ label, cards }: { label: string; cards: string[] }) {
  if (cards.length === 0) return null
  return (
    <div className={styles.cards}>
      <span>{label}</span>
      <span className={styles.row}>
        {cards.map((c) => (
          <PlayingCard key={c} card={c} width={30} />
        ))}
      </span>
    </div>
  )
}
