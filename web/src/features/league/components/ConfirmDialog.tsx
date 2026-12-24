import { Button } from '../../../shared/components/Button'
import { Dialog } from '../../table/components/Dialog'
import styles from '../../table/components/panels.module.css'

export interface Question {
  title: string
  text: string
  /** The label of the button that does it. */
  yes: string
  run: () => void
}

/** Asks before something that cannot be undone. */
export function ConfirmDialog(props: { question: Question; onClose: () => void }) {
  const { question, onClose } = props
  return (
    <Dialog title={question.title} onClose={onClose}>
      <p className={styles.text}>{question.text}</p>
      <div className={styles.buttons}>
        <Button
          size="md"
          onClick={() => {
            onClose()
            question.run()
          }}
        >
          {question.yes}
        </Button>
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}
