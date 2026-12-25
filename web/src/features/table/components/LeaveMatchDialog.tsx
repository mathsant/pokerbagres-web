import { Button } from '../../../shared/components/Button'
import { Dialog } from './Dialog'
import styles from './panels.module.css'

interface Props {
  wallet: boolean
  onLeave: () => void
  onClose: () => void
}

/** Leaving a match is for good, so it asks first (spec 017, RF-009). */
export function LeaveMatchDialog({ wallet, onLeave, onClose }: Props) {
  return (
    <Dialog title="Sair da partida?" onClose={onClose}>
      <p className={styles.text}>
        Você fica eliminado e não pode voltar a jogar nesta mesa.{' '}
        {wallet
          ? 'As fichas que sobrarem voltam para a carteira.'
          : 'Suas fichas saem do jogo com você.'}{' '}
        Se estiver numa mão, desiste na sua vez.
      </p>
      <div className={styles.buttons}>
        <Button size="md" onClick={onLeave}>
          Sair da partida
        </Button>
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}
