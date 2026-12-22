import { Button } from '../../../shared/components/Button'
import { formatChips } from '../../../shared/format'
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
