import { Link, useLocation, useSearchParams } from 'react-router'
import { useConfig, useMe } from '../api/queries'
import { formatChips } from '../format'
import { safeReturnTo, withReturnTo } from '../returnTo'
import { Brand } from './Brand'
import { Button } from './Button'
import { ChipStack } from './ChipStack'
import { GoogleButton } from './GoogleButton'
import styles from './TopBar.module.css'

interface Props {
  /** The tab of the current page. */
  active?: 'tables' | 'sitAndGo' | 'league' | 'none'
}

/**
 * Top bar of the pages outside the table (design/components.md#topbar): the
 * balance with an account, the way in without one, and neither with accounts
 * off. "Sit & Go" and "Liga" show only when they are on.
 */
export function TopBar({ active = 'none' }: Props) {
  const config = useConfig().data
  return (
    <header className={styles.bar}>
      <Link to="/" className={styles.brand}>
        <Brand className={styles.logo} />
      </Link>
      <nav aria-label="Principal" className={styles.nav}>
        <Link
          to="/tables"
          className={[styles.tab, active === 'tables' && styles.active].filter(Boolean).join(' ')}
          aria-current={active === 'tables' ? 'page' : undefined}
        >
          Mesas
        </Link>
        {config?.sitAndGo && (
          <Link
            to="/sit-and-go"
            className={[styles.tab, active === 'sitAndGo' && styles.active]
              .filter(Boolean)
              .join(' ')}
            aria-current={active === 'sitAndGo' ? 'page' : undefined}
          >
            Sit & Go
          </Link>
        )}
        {config?.leagues && (
          <Link
            to="/league"
            className={[styles.tab, active === 'league' && styles.active].filter(Boolean).join(' ')}
            aria-current={active === 'league' ? 'page' : undefined}
          >
            Liga
          </Link>
        )}
      </nav>
      <AccountArea />
    </header>
  )
}

function AccountArea() {
  const config = useConfig().data
  const { pathname } = useLocation()
  const [params] = useSearchParams()
  // The pages of the way in already know where to come back to.
  const returnTo = safeReturnTo(params.get('returnTo') ?? pathname)
  const me = useMe().data
  if (!config?.accounts || !me) return null
  if (!me.account) {
    return (
      <div className={styles.guest}>
        <Link to="/privacy" className={styles.privacy}>
          Privacidade
        </Link>
        {config.passwordLogin ? (
          <Button size="sm" variant="secondary" to={withReturnTo('/login', returnTo)}>
            Entrar
          </Button>
        ) : (
          <GoogleButton size="sm">Entrar com Google</GoogleButton>
        )}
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
