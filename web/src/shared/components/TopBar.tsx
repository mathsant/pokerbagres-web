import { Link } from 'react-router'
import styles from './TopBar.module.css'

interface Props {
  /** Marks "Mesas" as the current page. */
  active?: 'home' | 'none'
}

/**
 * Top bar of the pages outside the table, guest variant: no wallet balance
 * (design/components.md#topbar). Only "Mesas" has a destination in this
 * delivery; "Sit & Go" and "Liga" come with their features.
 */
export function TopBar({ active = 'home' }: Props) {
  return (
    <header className={styles.bar}>
      <Link to="/" className={styles.brand}>
        PokerBagres
      </Link>
      <nav aria-label="Principal" className={styles.nav}>
        <Link
          to="/"
          className={[styles.tab, active === 'home' && styles.active].filter(Boolean).join(' ')}
          aria-current={active === 'home' ? 'page' : undefined}
        >
          Mesas
        </Link>
      </nav>
    </header>
  )
}
