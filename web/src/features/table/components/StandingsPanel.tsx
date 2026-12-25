import type { Tournament } from '../../../generated/messages'
import { Button } from '../../../shared/components/Button'
import { DataTable } from '../../../shared/components/DataTable'
import { DELETED_ACCOUNT, formatChips } from '../../../shared/format'
import { handsWonColumn } from '../../../shared/handsWon'
import { Dialog } from './Dialog'
import styles from './panels.module.css'

/** "Classificação" of a tournament, in place of the scoreboard (RF-018). */
export function StandingsPanel(props: { tournament: Tournament; onClose: () => void }) {
  const { standings, isLeague } = props.tournament
  const won = handsWonColumn(standings)
  const mine = standings.findIndex((s) => s.isYou)
  return (
    <Dialog title="Classificação" onClose={props.onClose}>
      <DataTable
        ariaLabel="Classificação do torneio"
        columns={[
          { label: 'Jogador' },
          ...won.columns,
          { label: 'Fichas', align: 'right' },
          ...(isLeague ? [] : [{ label: 'Prêmio', align: 'right' as const }]),
        ]}
        rows={standings.map((s) => {
          const name = s.isDeleted ? DELETED_ACCOUNT : s.nickname
          return [
            s.away ? `${name} (ausente)` : name,
            ...won.cell(s),
            s.position > 0 ? `${s.position}º lugar` : formatChips(s.stack),
            ...(isLeague ? [] : [s.prize > 0 ? formatChips(s.prize) : '–']),
          ]
        })}
        highlightRow={mine >= 0 ? mine : undefined}
      />
      <Button variant="light" size="md" fullWidth onClick={props.onClose}>
        Fechar
      </Button>
    </Dialog>
  )
}

interface LeaveProps {
  /** Already eliminated: leaving changes nothing. */
  out: boolean
  isLeague: boolean
  onLeave: () => void
  onClose: () => void
}

/** Leaving does not give the buy-in back, so it asks first (RF-019). */
export function LeaveTournamentDialog({ out, isLeague, onLeave, onClose }: LeaveProps) {
  return (
    <Dialog title="Sair da mesa?" onClose={onClose}>
      <p className={styles.text}>
        {out
          ? `Você já foi eliminado. O resultado fica guardado ${isLeague ? 'na página da liga' : 'nos movimentos da Carteira'}.`
          : `${isLeague ? '' : 'A entrada não volta. '}Você fica ausente: suas fichas continuam pagando blinds, e dá para voltar ao jogo enquanto elas durarem.`}
      </p>
      <div className={styles.buttons}>
        <Button size="md" onClick={onLeave}>
          Sair da mesa
        </Button>
        <Button variant="secondary" size="md" onClick={onClose}>
          Cancelar
        </Button>
      </div>
    </Dialog>
  )
}
