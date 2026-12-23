import { Link } from 'react-router'
import type { ScoreRow } from '../../../generated/messages'
import { TopBar } from '../../../shared/components/TopBar'
import { ScoreboardTable } from './ScoreboardPanel'
import styles from './panels.module.css'

type Props =
  | { kind: 'closed'; scoreboard: ScoreRow[]; me?: string | undefined; wallet?: boolean }
  | { kind: 'removed' }
  | { kind: 'seat_lost' }

const TITLES = {
  closed: 'Mesa fechada',
  removed: 'Você foi removido desta mesa',
  seat_lost: 'Você ficou ausente e perdeu o lugar',
}

/**
 * End of the table for this browser: closed with the final scoreboard (RF-035),
 * removed, or the seat lost (until the join page takes over).
 */
export function ClosedNotice(props: Props) {
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={styles.notice}>
        <h1 className={styles.noticeTitle}>{TITLES[props.kind]}</h1>
        {props.kind === 'closed' && (
          <>
            <p className={styles.text}>
              {props.wallet
                ? 'Cada pilha voltou para a carteira. O placar final:'
                : 'As fichas desta mesa deixaram de existir. O placar final:'}
            </p>
            <ScoreboardTable rows={props.scoreboard} me={props.me} label="Placar final" />
          </>
        )}
        <p>
          <Link to="/">Voltar ao Início</Link>
        </p>
      </main>
    </div>
  )
}
