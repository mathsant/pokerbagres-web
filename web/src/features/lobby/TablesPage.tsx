import { useCallback, useEffect, useRef } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { useConfig } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { TopBar } from '../../shared/components/TopBar'
import { LoginNotice } from '../account/LoginNotice'
import { CreateTableWindow } from './components/CreateTableWindow'
import { OpenTables } from './components/OpenTables'
import layout from './lobby.module.css'
import styles from './TablesPage.module.css'

/**
 * The open tables (design/screens/home.md) and, at /new, the window that
 * creates one over them. The window is an address, so the back button, a
 * reload and the way back from the login work with it.
 */
export function TablesPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const config = useConfig().data
  const creating = location.pathname === '/new'
  const openedHere = (location.state as { fromTables?: boolean } | null)?.fromTables === true
  const createButton = useRef<HTMLButtonElement>(null)
  const opener = useRef<HTMLElement>(null)
  const wasCreating = useRef(false)

  // Closing gives the focus back. The one that opened may be gone by then.
  useEffect(() => {
    if (wasCreating.current && !creating) {
      const target = opener.current?.isConnected ? opener.current : createButton.current
      target?.focus()
      opener.current = null
    }
    wasCreating.current = creating
  }, [creating])

  function open(from: HTMLElement) {
    opener.current = from
    void navigate('/new', { state: { fromTables: true } })
  }

  const close = useCallback(() => {
    if (openedHere) void navigate(-1)
    else void navigate('/tables', { replace: true })
  }, [navigate, openedHere])

  return (
    <>
      <div className="page-root" inert={creating}>
        <TopBar active="tables" />
        <main className={[layout.main, styles.main].join(' ')}>
          {!creating && <LoginNotice />}
          <div className={styles.header}>
            <h1 className={layout.h1}>Mesas</h1>
            <Button
              ref={createButton}
              onClick={(e) => {
                open(e.currentTarget)
              }}
            >
              Criar mesa
            </Button>
          </div>
          {config?.publicTables ? (
            <OpenTables onCreate={open} />
          ) : (
            <p className={layout.lead}>
              Crie a mesa, mande o link no grupo e cada um entra só com um apelido.
            </p>
          )}
        </main>
      </div>
      {creating && <CreateTableWindow onClose={close} />}
    </>
  )
}
