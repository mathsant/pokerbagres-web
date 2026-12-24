import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import type { Guest, Me, MySitAndGoMessage, TableSummary } from '../../generated/messages'
import { ME, tableQueryKey, useConfig, useMe } from '../../shared/api/queries'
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
        client.setQueryData(ME, { ...me, sitAndGo: msg.sitAndGo })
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
 * Follows the person's Sit & Go on every page. When the queue fills up it
 * takes them to the table or, if they are playing at another one, tells them
 * (spec 008, RF-012). After that it only shows the way back.
 */
export function SitAndGoWatcher() {
  const on = useConfig().data?.sitAndGo === true
  const data = useMe().data
  const me = on && data?.account ? data : null
  useAccountSocket(me !== null)

  const client = useQueryClient()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const here = pathname.startsWith('/m/') ? codeFromInvite(pathname) : null
  const code = me ? me.sitAndGo?.code || null : undefined

  // undefined until the first answer: a page opened in the middle of a
  // tournament stays where it is.
  const [seen, setSeen] = useState<{ code: string | null | undefined; filledUp: boolean }>({
    code: undefined,
    filledUp: false,
  })
  if (seen.code !== code) setSeen({ code, filledUp: seen.code === null && !!code })
  const { filledUp } = seen
  const called = useRef<string | null>(null)
  useEffect(() => {
    if (!filledUp || !code || called.current === code) return
    called.current = code
    if (here === code) return
    const you = here ? client.getQueryData<TableSummary>(tableQueryKey(here))?.you : undefined
    if (you?.seated || you?.waiting) playSound('turn')
    else void navigate(`/m/${code}`)
  }, [filledUp, code, here, client, navigate])

  if (!code || here === code) return null
  return (
    <div className={[styles.call, here && styles.atTable].filter(Boolean).join(' ')} role="status">
      <span>
        {filledUp ? 'Seu Sit & Go encheu e vai começar' : 'Seu Sit & Go está em andamento'}
      </span>
      <Button size="sm" to={`/m/${code}`}>
        Ir para o Sit & Go
      </Button>
    </div>
  )
}
