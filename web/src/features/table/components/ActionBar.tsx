import { useId, useState } from 'react'
import type { ActionType, Legal } from '../../../generated/messages'
import { formatChips, parseChips } from '../../../shared/format'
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
 * button comes from legal.types and the amount, dragged or typed, goes from
 * minTo to maxTo: the browser applies no poker rule (RF-038).
 */
export function ActionBar({ legal, potTotal, mode, onAction }: Props) {
  const has = (t: ActionType) => legal.types.includes(t)
  const sizing = has('bet') || has('raise')
  const errorId = useId()
  // What is in the field: the only source of the amount.
  const [text, setText] = useState(String(legal.minTo))
  const typed = parseChips(text)
  const amount = typed !== null && typed >= legal.minTo && typed <= legal.maxTo ? typed : null
  const pick = (v: number) => {
    setText(String(clamp(v, legal.minTo, legal.maxTo)))
  }
  const toAllIn = has('all_in') && amount === legal.maxTo

  let middle: { text: string; action: ActionType } | null = null
  if (has('check')) middle = { text: 'Passar', action: 'check' }
  else if (has('call')) middle = { text: `Pagar ${formatChips(legal.callAmount)}`, action: 'call' }

  let right: { text: string; action: ActionType; amount?: number } | null = null
  if (sizing && amount !== null) {
    if (toAllIn) right = { text: `All-in ${formatChips(amount)}`, action: 'all_in' }
    else if (has('bet')) right = { text: `Apostar ${formatChips(amount)}`, action: 'bet', amount }
    else right = { text: `Aumentar para ${formatChips(amount)}`, action: 'raise', amount }
  } else if (!sizing && has('all_in')) {
    right = { text: `All-in ${formatChips(legal.maxTo)}`, action: 'all_in' }
  }

  return (
    <div className={styles.bar} role="group" aria-label="Sua vez">
      {sizing && (
        <div className={styles.size}>
          <button
            type="button"
            onClick={() => {
              pick(Math.round(potTotal / 2))
            }}
          >
            Meio pote
          </button>
          <button
            type="button"
            onClick={() => {
              pick(potTotal)
            }}
          >
            Pote
          </button>
          {mode === 'desk' && has('all_in') && (
            <button
              type="button"
              onClick={() => {
                pick(legal.maxTo)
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
            value={amount ?? legal.minTo}
            onChange={(e) => {
              pick(Number(e.target.value))
            }}
          />
          <input
            type="text"
            className={styles.typed}
            aria-label="Digitar o valor"
            aria-invalid={amount === null || undefined}
            aria-describedby={amount === null ? errorId : undefined}
            inputMode="numeric"
            enterKeyHint="done"
            autoComplete="off"
            value={text}
            onFocus={(e) => {
              e.target.select()
            }}
            onChange={(e) => {
              setText(e.target.value)
            }}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && !e.repeat && right) onAction(right.action, right.amount)
            }}
          />
          {amount === null && (
            <p id={errorId} className="visually-hidden" role="alert">
              Escolha de {formatChips(legal.minTo)} a {formatChips(legal.maxTo)} fichas.
            </p>
          )}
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
        {sizing && amount === null && (
          <button type="button" className={styles.raise} disabled>
            De {formatChips(legal.minTo)} a {formatChips(legal.maxTo)}
          </button>
        )}
      </div>
    </div>
  )
}
