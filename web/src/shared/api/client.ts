import type {
  ChangePasswordRequest,
  ConfigResponse,
  ConfirmCodeRequest,
  ConfirmCodeResponse,
  CreateTableRequest,
  CreateTableResponse,
  EmailPasswordRequest,
  EmailStep,
  ErrorResponse,
  Guest,
  League,
  LeagueInvite,
  LeagueList,
  LeagueRef,
  LeagueResult,
  Me,
  NightRecap,
  OpenTablesResponse,
  ResetPasswordRequest,
  ScoreRow,
  SitAndGoList,
  SitAndGoResult,
  SeatRequest,
  SeatResponse,
  TableRef,
  TableSummary,
  WalletEntriesResponse,
} from '../../generated/messages'

/** An HTTP error with the stable code of contracts/http-api.md. */
export class ApiError extends Error {
  readonly code: string
  readonly status: number
  readonly scoreboard: ScoreRow[] | undefined
  /** With table_closed, after a night long enough. */
  readonly recap: NightRecap | undefined
  /** With seated_elsewhere and seated: the table the person is at. */
  readonly table: TableRef | undefined
  /** With return_stack: the least to bring. */
  readonly min: number | undefined
  /** How long it lasts, with return_stack, login_locked and code_too_soon. */
  readonly forMs: number | undefined

  constructor(status: number, body: Partial<ErrorResponse>) {
    super(body.error ?? 'internal_error')
    this.code = body.error ?? 'internal_error'
    this.status = status
    this.scoreboard = body.scoreboard
    this.recap = body.recap
    this.table = body.table
    this.min = body.min
    this.forMs = body.forMs
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const init: RequestInit = { method, credentials: 'same-origin' }
  if (body !== undefined) {
    init.headers = { 'Content-Type': 'application/json' }
    init.body = JSON.stringify(body)
  }
  const resp = await fetch(path, init)
  if (!resp.ok) {
    let err: Partial<ErrorResponse> = {}
    try {
      err = (await resp.json()) as ErrorResponse
    } catch {
      // not JSON: keep the generic code
    }
    throw new ApiError(resp.status, err)
  }
  if (resp.status === 204) return undefined as T
  return (await resp.json()) as T
}

export const api = {
  config: () => request<ConfigResponse>('GET', '/api/config'),
  openTables: () => request<OpenTablesResponse>('GET', '/api/tables'),
  createTable: (req: CreateTableRequest) =>
    request<CreateTableResponse>('POST', '/api/tables', req),
  table: (code: string) => request<TableSummary>('GET', `/api/tables/${encodeURIComponent(code)}`),
  seat: (code: string, req: SeatRequest) =>
    request<SeatResponse>('POST', `/api/tables/${encodeURIComponent(code)}/seat`, req),
  startMatch: (code: string) =>
    request<undefined>('POST', `/api/tables/${encodeURIComponent(code)}/start`),
  me: () => request<Me | Guest>('GET', '/api/me'),
  createAccount: (nickname: string) => request<Me>('POST', '/api/account', { nickname }),
  renameAccount: (nickname: string) => request<Me>('PATCH', '/api/account', { nickname }),
  deleteAccount: () => request<undefined>('DELETE', '/api/account', { confirm: true }),
  signOut: () => request<undefined>('POST', '/api/auth/logout'),
  passwordLogin: (req: EmailPasswordRequest) => request<Me>('POST', '/api/auth/password', req),
  changePassword: (req: ChangePasswordRequest) => request<Me>('PUT', '/api/account/password', req),
  emailStep: () => request<EmailStep>('GET', '/api/auth/email'),
  emailSignup: (req: EmailPasswordRequest) =>
    request<EmailStep>('POST', '/api/auth/email/signup', req),
  emailReset: (req: ResetPasswordRequest) =>
    request<EmailStep>('POST', '/api/auth/email/reset', req),
  emailCreatePassword: () => request<EmailStep>('POST', '/api/auth/email/create-password'),
  resendCode: () => request<EmailStep>('POST', '/api/auth/email/resend'),
  confirmCode: (req: ConfirmCodeRequest) =>
    request<ConfirmCodeResponse>('POST', '/api/auth/email/confirm', req),
  cancelEmail: () => request<undefined>('DELETE', '/api/auth/email'),
  collectRefill: () => request<Me>('POST', '/api/wallet/refill'),
  sitAndGo: () => request<SitAndGoList>('GET', '/api/sit-and-go'),
  joinSitAndGo: (id: number) => request<Me>('POST', `/api/sit-and-go/${id}/entry`),
  leaveSitAndGo: (id: number) => request<Me>('DELETE', `/api/sit-and-go/${id}/entry`),
  sitAndGoResult: (code: string) =>
    request<SitAndGoResult>('GET', `/api/sit-and-go/results/${encodeURIComponent(code)}`),
  leagues: () => request<LeagueList>('GET', '/api/leagues'),
  createLeague: (name: string, matches: number) =>
    request<LeagueRef>('POST', '/api/leagues', { name, matches }),
  league: (id: number) => request<League>('GET', `/api/leagues/${id}`),
  leagueInvite: (code: string) =>
    request<LeagueInvite>('GET', `/api/leagues/invites/${encodeURIComponent(code)}`),
  joinLeague: (code: string) =>
    request<LeagueRef>('POST', `/api/leagues/invites/${encodeURIComponent(code)}`),
  changeInvite: (id: number) => request<undefined>('POST', `/api/leagues/${id}/invite`),
  removeMember: (id: number, member: number) =>
    request<undefined>('DELETE', `/api/leagues/${id}/members/${member}`),
  startSeason: (id: number, matches: number) =>
    request<undefined>('POST', `/api/leagues/${id}/seasons`, { matches }),
  endSeason: (id: number) => request<undefined>('DELETE', `/api/leagues/${id}/seasons/current`),
  scheduleMatch: (id: number, startsAt: string) =>
    request<undefined>('POST', `/api/leagues/${id}/matches`, { startsAt }),
  cancelMatch: (id: number, match: number) =>
    request<undefined>('DELETE', `/api/leagues/${id}/matches/${match}`),
  confirmMatch: (id: number, match: number, going: boolean) =>
    request<undefined>(going ? 'PUT' : 'DELETE', `/api/leagues/${id}/matches/${match}/presence`),
  leagueResult: (code: string) =>
    request<LeagueResult>('GET', `/api/leagues/results/${encodeURIComponent(code)}`),
  walletEntries: (before: number | null) =>
    request<WalletEntriesResponse>(
      'GET',
      before === null ? '/api/wallet/entries' : `/api/wallet/entries?before=${before}`,
    ),
}
