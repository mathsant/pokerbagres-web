import type { BotLevel } from '../../../generated/messages'
import { Button } from '../../../shared/components/Button'
import { formatChips } from '../../../shared/format'
import { levelText } from '../labels'
import { Dialog } from './Dialog'
import styles from './panels.module.css'

const LEVELS: BotLevel[] = ['easy', 'medium', 'hard']

interface Props {
  /** botStackBB × big blind; unknown while the config loads. */
  stack: number | undefined
  onAdd: (level: BotLevel) => void
  onClose: () => void
}

/** Host only: seat a bot in a free seat (design/screens/table.md, "Lugar vazio"). */
export function AddBotDialog({ stack, onAdd, onClose }: Props) {
  return (
    <Dialog title="Adicionar bot" onClose={onClose}>
      <p className={styles.text}>
        {stack === undefined
          ? 'Ele entra na próxima mão.'
          : `Ele entra na próxima mão, com ${formatChips(stack)} fichas.`}
      </p>
      <div className={styles.buttons}>
        {LEVELS.map((l) => (
          <Button
            key={l}
            size="md"
            variant="light"
            onClick={() => {
              onAdd(l)
              onClose()
            }}
          >
            {levelText(l)}
          </Button>
        ))}
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}
