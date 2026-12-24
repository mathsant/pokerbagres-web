import type { ReactNode } from 'react'
import { TopBar } from '../../../shared/components/TopBar'
import layout from '../../lobby/lobby.module.css'
import styles from '../account.module.css'

interface AccountPageProps {
  title: string
  /** Shows the app icon beside the column, where there is room for it. */
  withIcon?: boolean
  children: ReactNode
}

/** The frame of the pages of the way in: one narrow column. */
export function AccountPage({ title, withIcon = false, children }: AccountPageProps) {
  const column = (
    <div className={[layout.stack, styles.form].join(' ')}>
      <h1 className={layout.h1}>{title}</h1>
      {children}
    </div>
  )
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        {withIcon ? (
          <div className={layout.columns}>
            {column}
            <img src="/icon-512.png" alt="" width={512} height={512} className={styles.icon} />
          </div>
        ) : (
          column
        )}
      </main>
    </div>
  )
}
