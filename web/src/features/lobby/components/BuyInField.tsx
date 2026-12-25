import { useState } from 'react'
import type { BuyIn, Me } from '../../../generated/messages'
import { TextInput } from '../../../shared/components/TextInput'
import { formatChips, formatTime, formatWait } from '../../../shared/format'
import { buyInRange, parseBuyIn } from '../buyIn'
import styles from './BuyInField.module.css'

interface Props {
  buyIn: BuyIn
  bigBlind: number
  me: Me
  /** What is typed; null, before anything is, stands for the minimum. */
  value: string | null
  onChange: (value: string) => void
}

/**
 * How much of the wallet to bring (RF-027, RF-029, RF-030): a slider in steps
 * of one big blind and a field for the exact amount.
 */
export function BuyInField({ buyIn, bigBlind, me, value, onChange }: Props) {
  const range = buyInRange(buyIn, me.balance)
  const back = buyIn.returnForMs > 0
  if (!range.enough) {
    // A new answer of the server counts from now on.
    return <NotEnough key={me.refill.availableInMs} buyIn={buyIn} me={me} />
  }

  if (buyIn.min === buyIn.max && !back) {
    // The same for everyone, at a table without rebuy (spec 017).
    return (
      <p>
        A entrada é de <strong>{formatChips(buyIn.min)} fichas</strong>, igual para todos. Seu saldo
        é de {formatChips(me.balance)}.
      </p>
    )
  }

  const amount = value === null ? range.min : parseBuyIn(value, range)
  const steps = Math.ceil((range.max - range.min) / bigBlind)
  const step = Math.round(((amount ?? range.min) - range.min) / bigBlind)
  return (
    <div className={styles.field}>
      <TextInput
        label="Quanto levar para a mesa"
        size="lg"
        inputMode="numeric"
        autoComplete="off"
        value={value ?? formatChips(range.min)}
        error={
          amount === null
            ? `Escolha de ${formatChips(range.min)} a ${formatChips(range.max)} fichas.`
            : undefined
        }
        onChange={(e) => {
          onChange(e.target.value)
        }}
      />
      {steps > 0 && (
        <input
          type="range"
          aria-label="Ajustar quanto levar"
          aria-valuetext={`${formatChips(amount ?? range.min)} fichas`}
          min={0}
          max={steps}
          value={Math.min(step, steps)}
          onChange={(e) => {
            const picked = range.min + Number(e.target.value) * bigBlind
            onChange(formatChips(Math.min(range.max, picked)))
          }}
        />
      )}
      <p className={styles.note}>
        Seu saldo é de {formatChips(me.balance)} fichas. Dá para levar{' '}
        {range.min === range.max
          ? formatChips(range.min)
          : `de ${formatChips(range.min)} a ${formatChips(range.max)}`}
        .
      </p>
      {back && (
        <p className={styles.note}>
          Você saiu desta mesa com {formatChips(buyIn.min)} fichas. Por mais{' '}
          {formatWait(buyIn.returnForMs)}, só dá para voltar com pelo menos isso.
        </p>
      )}
    </div>
  )
}

function NotEnough({ buyIn, me }: { buyIn: BuyIn; me: Me }) {
  const { refill } = me
  const [now] = useState(() => Date.now())
  return (
    <div className={styles.field} role="status">
      <p>
        <strong>Faltam {formatChips(buyIn.min - me.balance)} fichas.</strong> O mínimo desta mesa é{' '}
        {formatChips(buyIn.min)}, e seu saldo é de {formatChips(me.balance)}.
      </p>
      {buyIn.returnForMs > 0 && (
        <p className={styles.note}>
          É a pilha com que você saiu. A partir das {formatTime(now + buyIn.returnForMs)}, vale a
          entrada normal.
        </p>
      )}
      <p className={styles.note}>
        {refill.availableInMs > 0
          ? `Sua próxima recarga, de ${formatChips(refill.amount)} fichas, chega às ${formatTime(now + refill.availableInMs)}.`
          : `Sua recarga de ${formatChips(refill.amount)} fichas já está na Carteira.`}
      </p>
    </div>
  )
}
