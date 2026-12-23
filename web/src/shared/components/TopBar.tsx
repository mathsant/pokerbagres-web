import { Link } from 'react-router'
import { useConfig, useMe } from '../api/queries'
import { formatChips } from '../format'
import { ChipStack } from './ChipStack'
import { GoogleButton } from './GoogleButton'
import styles from './TopBar.module.css'

interface Props {
  /** Marks "Mesas" as the current page. */
  active?: 'home' | 'none'
}

/**
 * Top bar of the pages outside the table (design/components.md#topbar): the
 * balance with an account, the way in without one, and neither with accounts
 * off. Only "Mesas" has a destination in this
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
      <AccountArea />
    </header>
  )
}

function AccountArea() {
  const accounts = useConfig().data?.accounts
  const me = useMe().data
  if (!accounts || !me) return null
  if (!me.account) {
    return (
      <div className={styles.guest}>
        <Link to="/privacy" className={styles.privacy}>
          Privacidade
        </Link>
        <GoogleButton size="sm">Entrar com Google</GoogleButton>
      </div>
    )
  }
  const { balance } = me
  return (
    <Link
      to="/wallet"
      className={styles.wallet}
      aria-label={`Carteira: ${formatChips(balance)} fichas`}
    >
      <ChipStack amount={balance} width={30} />
      <span className={styles.balance}>{formatChips(balance)}</span>
    </Link>
  )
}
