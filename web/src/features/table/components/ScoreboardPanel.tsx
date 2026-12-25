import type { ScoreRow } from '../../../generated/messages'
import { BotBadge } from '../../../shared/components/BotBadge'
import { Button } from '../../../shared/components/Button'
import { DataTable } from '../../../shared/components/DataTable'
import { DELETED_ACCOUNT, formatChips, formatNet } from '../../../shared/format'
import { handsWonColumn } from '../../../shared/handsWon'
import { isRanked, placeText } from '../ranking'
import { Dialog } from './Dialog'

/** Scoreboard rows as a table, with the player's own row highlighted. */
export function ScoreboardTable({
  rows,
  me,
  label,
}: {
  rows: ScoreRow[]
  me?: string | undefined
  label: string
}) {
  const ranked = isRanked(rows)
  const won = handsWonColumn(rows)
  const mine = me === undefined ? -1 : rows.findIndex((r) => !r.isDeleted && r.nickname === me)
  return (
    <DataTable
      ariaLabel={label}
      columns={[
        { label: 'Jogador' },
        { label: ranked ? 'Posição' : 'Stacks', align: 'right' },
        ...won.columns,
        { label: 'Pilha', align: 'right' },
        { label: 'Saldo', align: 'right' },
      ]}
      rows={rows.map((r) => [
        <>
          {r.isDeleted ? DELETED_ACCOUNT : r.seated || ranked ? r.nickname : `${r.nickname} (saiu)`}
          {r.isBot && (
            <>
              {' '}
              <BotBadge />
            </>
          )}
        </>,
        ranked ? placeText(r) : r.buyIns,
        ...won.cell(r),
        formatChips(r.stack),
        formatNet(r.net),
      ])}
      highlightRow={mine >= 0 ? mine : undefined}
    />
  )
}

interface Props {
  rows: ScoreRow[]
  me: string | undefined
  title?: string
  onClose: () => void
}

/** "Placar" of the table (RF-027, RF-029). */
export function ScoreboardPanel({ rows, me, title = 'Placar', onClose }: Props) {
  return (
    <Dialog title={title} onClose={onClose}>
      <ScoreboardTable rows={rows} me={me} label={`${title} da mesa`} />
      <Button variant="light" size="md" fullWidth onClick={onClose}>
        Fechar
      </Button>
    </Dialog>
  )
}
