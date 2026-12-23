import { useSearchParams } from 'react-router'
import styles from './account.module.css'

const TEXTS: Record<string, string> = {
  cancelled: 'Você cancelou a entrada com o Google. Nada mudou.',
  failed: 'Não deu para entrar com o Google. Tente de novo.',
}

/** What came of the last try with Google, from the "login" the server adds. */
export function LoginNotice() {
  const [params] = useSearchParams()
  const text = TEXTS[params.get('login') ?? '']
  if (!text) return null
  return (
    <p role="status" className={styles.notice}>
      {text}
    </p>
  )
}
