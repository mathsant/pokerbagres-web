import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import type { Guest, Me, MySitAndGoMessage, TableSummary } from '../../generated/messages'
import { LEAGUES, ME, tableQueryKey, useConfig, useMe } from '../../shared/api/queries'
import { CLOSE_SIGNED_OUT, ServerSocket } from '../../shared/api/socket'
import { Button } from '../../shared/components/Button'
import { codeFromInvite } from '../../shared/format'
import { playSound } from '../table/sound'
import styles from './sitgo.module.css'

/** Tells the server that a page is open, and keeps the queue up to date. */
function useAccountSocket(enabled: boolean) {
  const client = useQueryClient()
  useEffect(() => {
    if (!enabled) return
    const socket = new ServerSocket('/ws/me', {
      onMessage: (data) => {
        const msg = data as MySitAndGoMessage
        const me = client.getQueryData<Me | Guest>(ME)
        if (!me?.account) return
        const before = me.sitAndGo
        client.setQueryData(ME, { ...me, sitAndGo: msg.sitAndGo, leagueMatch: msg.leagueMatch })
        if (me.leagueMatch?.code !== msg.leagueMatch?.code) {
          void client.invalidateQueries({ queryKey: LEAGUES })
        }
        // A refund or a prize came with it.
        if (before && !msg.sitAndGo) void client.invalidateQueries({ queryKey: ME })
      },
      onStatus: (_status, code) => {
        if (code === CLOSE_SIGNED_OUT) void client.invalidateQueries({ queryKey: ME })
      },
    })
    socket.connect()
    return () => {
      socket.close()
    }
  }, [enabled, client])
}

/**
 * Follows the person's Sit & Go and league match on every page. When one
 * starts it takes them to the table or, if they are playing at another one,
 * tells them (spec 008, RF-012). After that it only shows the way back.
 */
export function SitAndGoWatcher() {
  const config = useConfig().data
  const data = useMe().data
  const me = (config?.sitAndGo || config?.leagues) && data?.account ? data : null
  useAccountSocket(me !== null)
  return (
    <div className={styles.calls}>
      <GameCall
        code={me ? me.sitAndGo?.code || null : undefined}
        started="Seu Sit & Go encheu e vai começar"
        running="Seu Sit & Go está em andamento"
        action="Ir para o Sit & Go"
      />
      <GameCall
        code={me ? me.leagueMatch?.code || null : undefined}
        started="Sua partida da liga vai começar"
        running="Sua partida da liga está em andamento"
        action="Ir para a partida"
      />
    </div>
  )
}

interface CallProps {
  /** Of the table; null while there is none, undefined before the first answer. */
  code: string | null | undefined
  started: string
  running: string
  action: string
}

function GameCall({ code, started, running, action }: CallProps) {
  const client = useQueryClient()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const here = pathname.startsWith('/m/') ? codeFromInvite(pathname) : null

  // undefined until the first answer: a page opened in the middle of a
  // tournament stays where it is.
  const [seen, setSeen] = useState<{ code: string | null | undefined; justBegan: boolean }>({
    code: undefined,
    justBegan: false,
  })
  if (seen.code !== code) setSeen({ code, justBegan: seen.code === null && !!code })
  const { justBegan } = seen
  const called = useRef<string | null>(null)
  useEffect(() => {
    if (!justBegan || !code || called.current === code) return
    called.current = code
    if (here === code) return
    const you = here ? client.getQueryData<TableSummary>(tableQueryKey(here))?.you : undefined
    if (you?.seated || you?.waiting) playSound('turn')
    else void navigate(`/m/${code}`)
  }, [justBegan, code, here, client, navigate])

  if (!code || here === code) return null
  return (
    <div className={[styles.call, here && styles.atTable].filter(Boolean).join(' ')} role="status">
      <span>{justBegan ? started : running}</span>
      <Button size="sm" to={`/m/${code}`}>
        {action}
      </Button>
    </div>
  )
}
