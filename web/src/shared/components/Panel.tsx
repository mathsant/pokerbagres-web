import type { ReactNode } from 'react'
import styles from './Panel.module.css'

interface Props {
  tone?: 'surface' | 'felt'
  title?: string
  className?: string
  children: ReactNode
}

/** Background block that groups content (design/components.md#panel). */
export function Panel({ tone = 'surface', title, className, children }: Props) {
  return (
    <section className={[styles.panel, styles[tone], className].filter(Boolean).join(' ')}>
      {title && <h2 className={styles.title}>{title}</h2>}
      {children}
    </section>
  )
}
