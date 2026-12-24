import { Link } from 'react-router'
import type { WalletEntry } from '../../../generated/messages'
import { useWalletEntries } from '../../../shared/api/queries'
import { Button } from '../../../shared/components/Button'
import { DataTable } from '../../../shared/components/DataTable'
import { formatChips, formatDay, formatNet } from '../../../shared/format'
import styles from './wallet.module.css'

function describeEntry(e: WalletEntry): string {
  switch (e.kind) {
    case 'welcome':
      return 'Boas-vindas'
    case 'refill':
      return 'Recarga'
    case 'table_buy_in':
      return `Entrada na ${e.tableName ?? 'mesa'}`
    case 'table_cash_out':
      return `Saída da ${e.tableName ?? 'mesa'}`
    case 'account_closed':
      return 'Conta apagada'
    case 'tournament_buy_in':
      return 'Entrada no Sit & Go'
    case 'tournament_refund':
      return 'Devolução do Sit & Go'
    case 'tournament_prize':
      return 'Prêmio do Sit & Go'
  }
}

/** The statement, newest first, with the older ones on demand (RF-020). */
export function EntriesTable() {
  const list = useWalletEntries()
  if (list.isPending) {
    return (
      <p role="status" className={styles.soft}>
        Carregando os movimentos…
      </p>
    )
  }
  const entries = list.data?.pages.flatMap((p) => p.entries) ?? []
  return (
    <>
      {entries.length > 0 && (
        <DataTable
          ariaLabel="Movimentos da carteira"
          columns={[
            { label: 'O quê' },
            { label: 'Dia' },
            { label: 'Fichas', align: 'right' },
            { label: 'Saldo', align: 'right' },
          ]}
          rows={entries.map((e) => [
            e.resultCode ? (
              <Link to={`/sit-and-go/${e.resultCode}`}>{describeEntry(e)}</Link>
            ) : (
              describeEntry(e)
            ),
            formatDay(e.createdAt),
            formatNet(e.amount),
            formatChips(e.balanceAfter),
          ])}
        />
      )}
      {list.isSuccess && entries.length === 0 && (
        <p className={styles.soft}>Nenhum movimento ainda.</p>
      )}
      {list.isError && (
        <>
          <p role="alert">Não deu para carregar os movimentos.</p>
          <Button
            variant="secondary"
            size="md"
            onClick={() => {
              void (list.isFetchNextPageError ? list.fetchNextPage() : list.refetch())
            }}
          >
            Tentar de novo
          </Button>
        </>
      )}
      {list.hasNextPage && !list.isError && (
        <Button
          variant="secondary"
          size="md"
          disabled={list.isFetchingNextPage}
          onClick={() => {
            void list.fetchNextPage()
          }}
        >
          Ver mais
        </Button>
      )}
    </>
  )
}
