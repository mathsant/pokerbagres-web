import { Link } from 'react-router'
import type { ScoreRow } from '../../../generated/messages'
import { TopBar } from '../../../shared/components/TopBar'
import { ScoreboardTable } from './ScoreboardPanel'
import styles from './panels.module.css'

type Props =
  { kind: 'closed'; scoreboard: ScoreRow[]; me?: string | undefined } | { kind: 'removed' }

/** End of the table for this browser: closed with the final scoreboard (RF-035), or removed. */
export function ClosedNotice(props: Props) {
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={styles.notice}>
        <h1 className={styles.noticeTitle}>
          {props.kind === 'closed' ? 'Mesa fechada' : 'Você foi removido desta mesa'}
        </h1>
        {props.kind === 'closed' && (
          <>
            <p className={styles.text}>As fichas desta mesa deixaram de existir. O placar final:</p>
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
