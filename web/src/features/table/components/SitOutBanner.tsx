import { Button } from '../../../shared/components/Button'
import styles from './panels.module.css'

/** For a player "de fora": comes back in the next hand (RF-021). */
export function SitOutBanner({ onSitBack }: { onSitBack: () => void }) {
  return (
    <div className={styles.banner} role="region" aria-label="De fora">
      <p>Você está de fora. Não recebe cartas nem paga blinds.</p>
      <Button size="md" fullWidth onClick={onSitBack}>
        Voltar ao jogo
      </Button>
    </div>
  )
}
