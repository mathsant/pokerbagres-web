import { createBrowserRouter, Navigate, Outlet, useParams, type RouteObject } from 'react-router'
import { HomePage } from '../features/lobby/HomePage'
import { JoinTablePage } from '../features/lobby/JoinTablePage'
import { TablesPage } from '../features/lobby/TablesPage'
import { ForgotPasswordPage } from '../features/account/ForgotPasswordPage'
import { LoginPage } from '../features/account/LoginPage'
import { PrivacyPage } from '../features/account/PrivacyPage'
import { RegisterPage } from '../features/account/RegisterPage'
import { SignupPage } from '../features/account/SignupPage'
import { LeagueInvitePage } from '../features/league/LeagueInvitePage'
import { LeaguePage } from '../features/league/LeaguePage'
import { LeagueResultPage } from '../features/league/LeagueResultPage'
import { LeaguesPage } from '../features/league/LeaguesPage'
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
  const you = summary.data?.you
  if (you?.seated || you?.waiting) return <TablePage code={code} />
  // Who is out of a match may still watch it (spec 017).
  if (you && you.position > 0 && !you.removed) return <TablePage code={code} />
  if (summary.error instanceof ApiError && summary.error.code === 'tournament_over') {
    return <Navigate to={`/sit-and-go/${code}`} replace />
  }
  if (summary.error instanceof ApiError && summary.error.code === 'league_match_over') {
    return <Navigate to={`/league/result/${code}`} replace />
  }
  return <JoinTablePage code={code} />
}

function SitAndGoResultRoute() {
  const params = useParams()
  return <SitAndGoResultPage code={codeFromInvite(params.code ?? '') ?? ''} />
}

function LeagueRoute() {
  const id = Number(useParams().id)
  return Number.isSafeInteger(id) ? (
    <LeaguePage key={id} id={id} />
  ) : (
    <Navigate to="/league" replace />
  )
}

function LeagueInviteRoute() {
  return <LeagueInvitePage code={codeFromInvite(useParams().code ?? '') ?? ''} />
}

function LeagueResultRoute() {
  return <LeagueResultPage code={codeFromInvite(useParams().code ?? '') ?? ''} />
}

/** Every page, with what follows the person's Sit & Go and league match over it. */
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
      // One page for both: /new is the same one with the window over it.
      {
        element: <TablesPage />,
        children: [
          { path: '/tables', element: null },
          { path: '/new', element: null },
        ],
      },
      { path: '/m/:code', element: <TableRoute /> },
      { path: '/sit-and-go', element: <SitAndGoPage /> },
      { path: '/sit-and-go/:code', element: <SitAndGoResultRoute /> },
      { path: '/league', element: <LeaguesPage /> },
      { path: '/league/:id', element: <LeagueRoute /> },
      { path: '/league/invite/:code', element: <LeagueInviteRoute /> },
      { path: '/league/result/:code', element: <LeagueResultRoute /> },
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
