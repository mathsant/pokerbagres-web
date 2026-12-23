import type {
  ConfigResponse,
  CreateTableRequest,
  CreateTableResponse,
  ErrorResponse,
  OpenTablesResponse,
  ScoreRow,
  SeatRequest,
  SeatResponse,
  TableRef,
  TableSummary,
} from '../../generated/messages'

/** An HTTP error with the stable code of contracts/http-api.md. */
export class ApiError extends Error {
  readonly code: string
  readonly status: number
  readonly scoreboard: ScoreRow[] | undefined
  /** With seated_elsewhere: the public table the person is at. */
  readonly table: TableRef | undefined

  constructor(status: number, body: Partial<ErrorResponse>) {
    super(body.error ?? 'internal_error')
    this.code = body.error ?? 'internal_error'
    this.status = status
    this.scoreboard = body.scoreboard
    this.table = body.table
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
}
