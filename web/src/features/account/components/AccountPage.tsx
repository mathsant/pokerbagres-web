import type { ReactNode } from 'react'
import { TopBar } from '../../../shared/components/TopBar'
import layout from '../../lobby/lobby.module.css'
import styles from '../account.module.css'

/** The frame of the pages of the way in: one narrow column. */
export function AccountPage({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <div className={[layout.stack, styles.form].join(' ')}>
          <h1 className={layout.h1}>{title}</h1>
          {children}
        </div>
      </main>
    </div>
  )
}
