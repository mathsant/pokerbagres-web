import type {
  ConfigResponse,
  CreateTableRequest,
  CreateTableResponse,
  ErrorResponse,
  Guest,
  Me,
  OpenTablesResponse,
  ScoreRow,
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
  /** With seated_elsewhere and seated: the table the person is at. */
  readonly table: TableRef | undefined
  /** With return_stack: the least to bring, for this long. */
  readonly min: number | undefined
  readonly forMs: number | undefined

  constructor(status: number, body: Partial<ErrorResponse>) {
    super(body.error ?? 'internal_error')
    this.code = body.error ?? 'internal_error'
    this.status = status
    this.scoreboard = body.scoreboard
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
  me: () => request<Me | Guest>('GET', '/api/me'),
  createAccount: (nickname: string) => request<Me>('POST', '/api/account', { nickname }),
  renameAccount: (nickname: string) => request<Me>('PATCH', '/api/account', { nickname }),
  deleteAccount: () => request<undefined>('DELETE', '/api/account', { confirm: true }),
  signOut: () => request<undefined>('POST', '/api/auth/logout'),
  collectRefill: () => request<Me>('POST', '/api/wallet/refill'),
  walletEntries: (before: number | null) =>
    request<WalletEntriesResponse>(
      'GET',
      before === null ? '/api/wallet/entries' : `/api/wallet/entries?before=${before}`,
    ),
}
