import { useState } from 'react'
import { useMe, useTableSummary } from '../../../shared/api/queries'
import { Button } from '../../../shared/components/Button'
import { formatChips } from '../../../shared/format'
import { buyInRange, parseBuyIn } from '../../lobby/buyIn'
import { BuyInField } from '../../lobby/components/BuyInField'
import styles from './panels.module.css'

/** For a busted player: a new stack of 100 BB, as many times as wanted (RF-026). */
export function RebuyPanel({
  amount,
  onRebuy,
}: {
  amount: number | undefined
  onRebuy: () => void
}) {
  return (
    <div className={styles.banner} role="region" aria-label="Sem fichas">
      <p>Você ficou sem fichas.</p>
      <Button size="md" fullWidth onClick={onRebuy}>
        {amount ? `Pegar mais ${formatChips(amount)} fichas` : 'Pegar mais fichas'}
      </Button>
    </div>
  )
}

/** The same at a wallet table: 40 to 100 BB, paid by the wallet (spec 006, RF-029). */
export function WalletRebuyPanel({
  code,
  onRebuy,
}: {
  code: string
  onRebuy: (amount: number) => void
}) {
  const me = useMe().data
  const summary = useTableSummary(code).data
  const [text, setText] = useState<string | null>(null)
  if (!me?.account || !summary?.buyIn) return null
  const range = buyInRange(summary.buyIn, me.balance)
  const amount = text === null ? range.min : parseBuyIn(text, range)
  return (
    <div className={styles.banner} role="region" aria-label="Sem fichas">
      <p>Você ficou sem fichas.</p>
      <BuyInField
        buyIn={summary.buyIn}
        bigBlind={summary.bigBlind}
        me={me}
        value={text}
        onChange={setText}
      />
      {range.enough && (
        <Button
          size="md"
          fullWidth
          disabled={amount === null}
          onClick={() => {
            if (amount !== null) onRebuy(amount)
          }}
        >
          Levar mais fichas
        </Button>
      )}
    </div>
  )
}
