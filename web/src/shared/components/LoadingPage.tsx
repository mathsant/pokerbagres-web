import { TopBar } from './TopBar'
import styles from './LoadingPage.module.css'

/** Simple skeleton while a page loads (research: no loading screen in the design). */
export function LoadingPage() {
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={styles.main} aria-busy="true">
        <div className={styles.line} />
        <div className={styles.block} />
        <span className="visually-hidden">Carregando…</span>
      </main>
    </div>
  )
}
