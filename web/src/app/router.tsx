import { createBrowserRouter, Navigate, Outlet, useParams, type RouteObject } from 'react-router'
import { HomePage } from '../features/lobby/HomePage'
import { CreateTablePage } from '../features/lobby/CreateTablePage'
import { JoinTablePage } from '../features/lobby/JoinTablePage'
import { ForgotPasswordPage } from '../features/account/ForgotPasswordPage'
import { LoginPage } from '../features/account/LoginPage'
import { PrivacyPage } from '../features/account/PrivacyPage'
import { RegisterPage } from '../features/account/RegisterPage'
import { SignupPage } from '../features/account/SignupPage'
import { SitAndGoPage } from '../features/sitgo/SitAndGoPage'
import { SitAndGoResultPage } from '../features/sitgo/SitAndGoResultPage'
import { SitAndGoWatcher } from '../features/sitgo/SitAndGoWatcher'
import { TablePage } from '../features/table/TablePage'
import { WalletPage } from '../features/wallet/WalletPage'
import { ApiError } from '../shared/api/client'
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
  if (summary.error instanceof ApiError && summary.error.code === 'tournament_over') {
    return <Navigate to={`/sit-and-go/${code}`} replace />
  }
  return <JoinTablePage code={code} />
}

function SitAndGoResultRoute() {
  const params = useParams()
  return <SitAndGoResultPage code={codeFromInvite(params.code ?? '') ?? ''} />
}

/** Every page, with what follows the person's Sit & Go over it. */
function Shell() {
  return (
    <>
      <Outlet />
      <SitAndGoWatcher />
    </>
  )
}

/** The pages of the app. */
export const routes: RouteObject[] = [
  {
    element: <Shell />,
    children: [
      { path: '/', element: <HomePage /> },
      { path: '/new', element: <CreateTablePage /> },
      { path: '/m/:code', element: <TableRoute /> },
      { path: '/sit-and-go', element: <SitAndGoPage /> },
      { path: '/sit-and-go/:code', element: <SitAndGoResultRoute /> },
      { path: '/wallet', element: <WalletPage /> },
      { path: '/login', element: <LoginPage /> },
      { path: '/register', element: <RegisterPage /> },
      { path: '/forgot-password', element: <ForgotPasswordPage /> },
      { path: '/signup', element: <SignupPage /> },
      { path: '/privacy', element: <PrivacyPage /> },
      { path: '*', element: <HomePage /> },
    ],
  },
]

export const router = createBrowserRouter(routes)
