import { Button } from '../../../shared/components/Button'
import { Dialog } from './Dialog'
import { MuteButton } from './MuteButton'
import styles from './panels.module.css'

interface RemoveProps {
  nickname: string
  /** Whether this browser hides the reactions of the player. */
  muted: boolean
  /** At a wallet table the hand goes on to its end (spec 006, RF-035). */
  wallet?: boolean
  onToggleMuted: () => void
  onRemove: () => void
  onClose: () => void
}

/** Host only: take a player off the table (RF-032). */
export function RemovePlayerDialog(props: RemoveProps) {
  const { nickname, muted, wallet, onToggleMuted, onRemove, onClose } = props
  return (
    <Dialog title={nickname} onClose={onClose}>
      <p className={styles.text}>
        Tirar da mesa?{' '}
        {wallet
          ? 'Se estiver numa mão, joga até o fim dela, e a pilha volta para a carteira.'
          : 'Se estiver numa mão, desiste na vez e sai ao fim dela.'}{' '}
        Não poderá sentar de novo nesta mesa.
      </p>
      <div className={styles.buttons}>
        <Button
          size="md"
          onClick={() => {
            onRemove()
            onClose()
          }}
        >
          Tirar da mesa
        </Button>
        <MuteButton muted={muted} onToggle={onToggleMuted} onClose={onClose} />
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}

interface CloseProps {
  wallet?: boolean
  onCloseTable: () => void
  onClose: () => void
}

/** Host only: close the table, with confirmation (RF-033). */
export function CloseTableDialog({ wallet, onCloseTable, onClose }: CloseProps) {
  return (
    <Dialog title="Fechar mesa?" onClose={onClose}>
      <p className={styles.text}>
        {wallet
          ? 'A mão em andamento vai até o fim. Depois a mesa fecha, e cada pilha volta para a carteira.'
          : 'A mão em andamento é anulada, todos veem o placar final e o convite deixa de funcionar.'}
      </p>
      <div className={styles.buttons}>
        <Button
          size="md"
          onClick={() => {
            onCloseTable()
            onClose()
          }}
        >
          Fechar mesa
        </Button>
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}
