import { createBrowserRouter, useParams } from 'react-router'
import { HomePage } from '../features/lobby/HomePage'
import { CreateTablePage } from '../features/lobby/CreateTablePage'
import { JoinTablePage } from '../features/lobby/JoinTablePage'
import { TablePage } from '../features/table/TablePage'
import { useTableSummary } from '../shared/api/queries'
import { codeFromInvite } from '../shared/format'
import { LoadingPage } from '../shared/components/LoadingPage'

/** /m/:code shows the join page or the table, from the "you" of the invite (R13). */
export function TableRoute() {
  const params = useParams()
  const code = codeFromInvite(params.code ?? '') ?? ''
  const summary = useTableSummary(code)
  if (summary.isPending) return <LoadingPage />
  // Someone waiting for a bot's seat already watches the table (spec 003).
  if (summary.data?.you.seated || summary.data?.you.waiting) return <TablePage code={code} />
  return <JoinTablePage code={code} />
}

export const router = createBrowserRouter([
  { path: '/', element: <HomePage /> },
  { path: '/new', element: <CreateTablePage /> },
  { path: '/m/:code', element: <TableRoute /> },
  { path: '*', element: <HomePage /> },
])
