import { useState } from 'react'
import type { ActionType, Legal } from '../../../generated/messages'
import { formatChips } from '../../../shared/format'
import type { Mode } from '../layout'
import styles from './ActionBar.module.css'

interface Props {
  legal: Legal
  potTotal: number
  mode: Mode
  onAction: (action: ActionType, amount?: number) => void
}

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v))

/**
 * Controls of the player's turn (design/components.md#actionbar). Every
 * button comes from legal.types and the slider goes from minTo to maxTo:
 * the browser applies no poker rule (RF-038).
 */
export function ActionBar({ legal, potTotal, mode, onAction }: Props) {
  const has = (t: ActionType) => legal.types.includes(t)
  const sizing = has('bet') || has('raise')
  const [picked, setPicked] = useState(legal.minTo)
  const amount = clamp(picked, legal.minTo, legal.maxTo)
  const toAllIn = has('all_in') && amount === legal.maxTo

  let middle: { text: string; action: ActionType } | null = null
  if (has('check')) middle = { text: 'Passar', action: 'check' }
  else if (has('call')) middle = { text: `Pagar ${formatChips(legal.callAmount)}`, action: 'call' }

  let right: { text: string; action: ActionType; amount?: number } | null = null
  if (sizing) {
    if (toAllIn) right = { text: `All-in ${formatChips(amount)}`, action: 'all_in' }
    else if (has('bet')) right = { text: `Apostar ${formatChips(amount)}`, action: 'bet', amount }
    else right = { text: `Aumentar para ${formatChips(amount)}`, action: 'raise', amount }
  } else if (has('all_in')) {
    right = { text: `All-in ${formatChips(legal.maxTo)}`, action: 'all_in' }
  }

  return (
    <div className={styles.bar} role="group" aria-label="Sua vez">
      {sizing && (
        <div className={styles.size}>
          <button
            type="button"
            onClick={() => {
              setPicked(clamp(Math.round(potTotal / 2), legal.minTo, legal.maxTo))
            }}
          >
            Meio pote
          </button>
          <button
            type="button"
            onClick={() => {
              setPicked(clamp(potTotal, legal.minTo, legal.maxTo))
            }}
          >
            Pote
          </button>
          {mode === 'desk' && has('all_in') && (
            <button
              type="button"
              onClick={() => {
                setPicked(legal.maxTo)
              }}
            >
              All-in
            </button>
          )}
          <input
            type="range"
            aria-label="Valor do aumento"
            min={legal.minTo}
            max={legal.maxTo}
            step={1}
            value={amount}
            onChange={(e) => {
              setPicked(Number(e.target.value))
            }}
          />
        </div>
      )}
      <div className={styles.acts}>
        {has('fold') && (
          <button
            type="button"
            className={styles.fold}
            onClick={() => {
              onAction('fold')
            }}
          >
            Desistir
          </button>
        )}
        {middle && (
          <button
            type="button"
            className={styles.call}
            onClick={() => {
              onAction(middle.action)
            }}
          >
            {middle.text}
          </button>
        )}
        {right && (
          <button
            type="button"
            className={styles.raise}
            onClick={() => {
              onAction(right.action, right.amount)
            }}
          >
            {right.text}
          </button>
        )}
      </div>
    </div>
  )
}
