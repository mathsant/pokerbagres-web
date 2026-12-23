import { useEffect, useState } from 'react'
import type { RefillInfo } from '../../../generated/messages'
import { useCollectRefill } from '../../../shared/api/queries'
import { Button } from '../../../shared/components/Button'
import { Panel } from '../../../shared/components/Panel'
import { formatChips, formatTime, formatWait } from '../../../shared/format'
import { errorText } from '../../lobby/errors'
import styles from './wallet.module.css'

interface Props {
  refill: RefillInfo
  /** Date.now() when `refill` came: only the time since then counts (RF-019). */
  receivedAt: number
}

/** The free chips: ready, or how long to wait (design/screens/wallet.md). */
export function RefillPanel({ refill, receivedAt }: Props) {
  const collect = useCollectRefill()
  const [now, setNow] = useState(() => Date.now())
  const left = refill.availableInMs - Math.max(0, now - receivedAt)
  const waiting = left > 0

  useEffect(() => {
    if (!waiting) return
    const id = setInterval(() => {
      setNow(Date.now())
    }, 1000)
    return () => {
      clearInterval(id)
    }
  }, [waiting, receivedAt])

  const amount = formatChips(refill.amount)
  if (waiting) {
    const done = Math.min(100, Math.max(0, 100 - (left / refill.intervalMs) * 100))
    return (
      <Panel tone="felt" title={`Próxima recarga em ${formatWait(left)}`}>
        <div aria-hidden="true" className={styles.track}>
          <div className={styles.fill} style={{ width: `${done}%` }} />
        </div>
        <p>
          Mais {amount} fichas às {formatTime(now + left)}.
        </p>
      </Panel>
    )
  }
  return (
    <Panel tone="felt" title="Sua recarga chegou">
      <p>
        São {amount} fichas a cada {formatWait(refill.intervalMs).replace(/^(\d+)h$/, '$1 horas')}.
        Elas não acumulam.
      </p>
      {collect.isError && <p role="alert">{errorText(collect.error)}</p>}
      <Button
        size="xl"
        fullWidth
        disabled={collect.isPending}
        onClick={() => {
          collect.mutate()
        }}
      >
        Coletar {amount}
      </Button>
    </Panel>
  )
}
