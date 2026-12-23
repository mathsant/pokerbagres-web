import { Button } from '../../../shared/components/Button'
import { Dialog } from './Dialog'
import { MuteButton } from './MuteButton'
import styles from './panels.module.css'

interface Props {
  nickname: string
  muted: boolean
  onToggleMuted: () => void
  onClose: () => void
}

/** Opened from the plate of another person by who is not the host. */
export function PlayerDialog({ nickname, muted, onToggleMuted, onClose }: Props) {
  return (
    <Dialog title={nickname} onClose={onClose}>
      <p className={styles.text}>
        {muted
          ? 'Você não vê as reações desta pessoa.'
          : 'Só você deixa de ver as reações. Ninguém é avisado.'}
      </p>
      <div className={styles.buttons}>
        <MuteButton muted={muted} onToggle={onToggleMuted} onClose={onClose} />
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}
