import type { BotLevel } from '../../../generated/messages'
import { Button } from '../../../shared/components/Button'
import { levelText } from '../labels'
import { Dialog } from './Dialog'
import styles from './panels.module.css'

const LEVELS: BotLevel[] = ['easy', 'medium', 'hard']

interface Props {
  nickname: string
  /** Level of the running hand. */
  level: BotLevel
  /** Marked to leave at the end of the hand. */
  leaving: boolean
  onLevel: (level: BotLevel) => void
  onRemove: () => void
  onKeep: () => void
  onClose: () => void
}

/** Host only: change a bot's level or take it off (design/screens/table.md, "Bot"). */
export function BotDialog(props: Props) {
  const { nickname, level, leaving, onLevel, onRemove, onKeep, onClose } = props
  const then = (fn: () => void) => () => {
    fn()
    onClose()
  }
  return (
    <Dialog title={nickname} onClose={onClose}>
      <p className={styles.text}>
        Nível atual: {levelText(level)}. A mudança vale a partir da próxima mão.
      </p>
      <div className={styles.buttons}>
        {LEVELS.filter((l) => l !== level).map((l) => (
          <Button
            key={l}
            size="md"
            variant="light"
            onClick={then(() => {
              onLevel(l)
            })}
          >
            Mudar para {levelText(l)}
          </Button>
        ))}
        {leaving ? (
          <Button size="md" onClick={then(onKeep)}>
            Manter na mesa
          </Button>
        ) : (
          <Button size="md" onClick={then(onRemove)}>
            Remover da mesa
          </Button>
        )}
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}
