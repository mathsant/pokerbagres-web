import { Navigate } from 'react-router'
import type { Me } from '../../generated/messages'
import { useConfig, useMe } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { ChipStack } from '../../shared/components/ChipStack'
import { Panel } from '../../shared/components/Panel'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TopBar } from '../../shared/components/TopBar'
import { formatChips } from '../../shared/format'
import { LoginNotice } from '../account/LoginNotice'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import { AccountSettings } from './components/AccountSettings'
import { EntriesTable } from './components/EntriesTable'
import { RefillPanel } from './components/RefillPanel'
import styles from './WalletPage.module.css'

/** Balance, refill, statement and account (design/screens/wallet.md). */
export function WalletPage() {
  const config = useConfig()
  const me = useMe()
  if (config.data && !config.data.accounts) return <Navigate to="/" replace />
  const failed = config.isError ? config : me.isError && !me.data ? me : null

  let content
  if (failed) {
    // Never a balance of zero that is not real.
    content = (
      <div className={layout.stack}>
        <h1 className={layout.h1}>Não deu para abrir a Carteira</h1>
        <p role="alert">{errorText(failed.error)}</p>
        <div>
          <Button
            variant="secondary"
            onClick={() => {
              void failed.refetch()
            }}
          >
            Tentar de novo
          </Button>
        </div>
      </div>
    )
  } else if (me.data?.account) {
    content = <Wallet me={me.data} receivedAt={me.dataUpdatedAt} />
  } else if (!me.data) {
    // The top bar stays in place: it watches the same query, and mounting it
    // again after an error would ask again, forever.
    content = <p role="status">Carregando a Carteira…</p>
  } else {
    content = (
      <div className={layout.stack}>
        <h1 className={layout.h1}>Entre para ver suas fichas</h1>
        <p className={layout.lead}>
          Com uma conta, suas fichas ficam guardadas e você ganha recargas grátis.
        </p>
        <div className={styles.waysIn}>
          <SignInButtons size="xl" variant="primary" />
        </div>
      </div>
    )
  }
  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <LoginNotice />
        {content}
      </main>
    </div>
  )
}

function Wallet({ me, receivedAt }: { me: Me; receivedAt: number }) {
  return (
    <div className={styles.columns}>
      <div className={[layout.stack, styles.mine].join(' ')}>
        <div className={styles.total}>
          <ChipStack amount={me.balance} width={104} />
          <div>
            <h1 className={styles.label}>Suas fichas</h1>
            <span aria-live="polite" className={styles.balance}>
              {formatChips(me.balance)}
            </span>
          </div>
        </div>
        {me.inPlay && (
          <Panel title="Fichas em jogo">
            <p>
              Você tem {formatChips(me.inPlay.stack)} fichas na {me.inPlay.name}. Elas voltam para a
              carteira quando você sair da mesa.
            </p>
            <Button to={`/m/${me.inPlay.code}`} variant="light" size="md">
              Voltar para a mesa
            </Button>
          </Panel>
        )}
        {me.sitAndGo && (
          <Panel title={me.sitAndGo.code ? 'Sit & Go em andamento' : 'Na fila do Sit & Go'}>
            <p>
              {me.sitAndGo.code
                ? `Sua entrada de ${formatChips(me.sitAndGo.buyIn)} fichas está em jogo.`
                : `Sua entrada de ${formatChips(me.sitAndGo.buyIn)} fichas volta inteira se você sair antes de encher.`}
            </p>
            <Button
              to={me.sitAndGo.code ? `/m/${me.sitAndGo.code}` : '/sit-and-go'}
              variant="light"
              size="md"
            >
              {me.sitAndGo.code ? 'Ir para o Sit & Go' : 'Ver a fila'}
            </Button>
          </Panel>
        )}
        <RefillPanel key={receivedAt} refill={me.refill} receivedAt={receivedAt} />
        <p className={layout.note}>
          Fichas são fictícias. Não podem ser compradas, vendidas, transferidas nem trocadas por
          prêmio.
        </p>
        <AccountSettings account={me.account} />
      </div>
      <Panel title="Movimentos" className={styles.entries}>
        <EntriesTable />
      </Panel>
    </div>
  )
}
