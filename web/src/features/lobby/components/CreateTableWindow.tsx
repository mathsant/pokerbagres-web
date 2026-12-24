import { useEffect, useRef } from 'react'
import { Button } from '../../../shared/components/Button'
import { LoginNotice } from '../../account/LoginNotice'
import { CreateTableForm } from './CreateTableForm'
import styles from './CreateTableWindow.module.css'

/**
 * "Criar mesa" over the tables page. A click outside does not close it: the
 * link of a private table shows only here. The page behind must be inert.
 */
export function CreateTableWindow({ onClose }: { onClose: () => void }) {
  const box = useRef<HTMLDivElement>(null)
  useEffect(() => {
    box.current?.focus()
  }, [])
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('keydown', onKey)
    }
  }, [onClose])
  return (
    <div className={styles.backdrop}>
      <div
        ref={box}
        role="dialog"
        aria-modal="true"
        aria-labelledby="create-table"
        tabIndex={-1}
        className={styles.box}
      >
        <div className={styles.header}>
          <h2 id="create-table" className={styles.title}>
            Criar mesa
          </h2>
          <Button size="sm" variant="secondary" onClick={onClose}>
            Fechar
          </Button>
        </div>
        <div className={styles.content}>
          <LoginNotice />
          <CreateTableForm />
        </div>
      </div>
    </div>
  )
}
