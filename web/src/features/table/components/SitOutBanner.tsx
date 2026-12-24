import { Button } from '../../../shared/components/Button'
import styles from './panels.module.css'

/** For a player "de fora": comes back in the next hand (RF-021). */
export function SitOutBanner({
  onSitBack,
  tournament = false,
}: {
  onSitBack: () => void
  tournament?: boolean
}) {
  return (
    <div className={styles.banner} role="region" aria-label={tournament ? 'Ausente' : 'De fora'}>
      <p>
        {tournament
          ? 'Você está ausente. Suas fichas continuam pagando blinds, e a mesa passa ou desiste na sua vez.'
          : 'Você está de fora. Não recebe cartas nem paga blinds.'}
      </p>
      <Button size="md" fullWidth onClick={onSitBack}>
        Voltar ao jogo
      </Button>
    </div>
  )
}
