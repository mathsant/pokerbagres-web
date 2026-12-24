export type SocketStatus = 'connecting' | 'open' | 'reconnecting' | 'closed'

/** Close codes after which reconnecting is pointless (contracts/ws-protocol.md). */
/** Signed out, or a wallet table without a session (spec 006). */
export const CLOSE_SIGNED_OUT = 4401
export const CLOSE_REMOVED = 4403
export const CLOSE_NOT_FOUND = 4404
export const CLOSE_CLOSED = 4410
const FINAL = new Set([CLOSE_SIGNED_OUT, CLOSE_REMOVED, CLOSE_NOT_FOUND, CLOSE_CLOSED])

const DELAYS = [500, 1000, 2000, 4000, 5000]

interface Options {
  onMessage: (data: unknown) => void
  onStatus: (status: SocketStatus, closeCode?: number) => void
  /** For tests. */
  makeSocket?: (url: string) => WebSocket
}

/**
 * A connection to the server. It reconnects with a growing wait (0.5 s up
 * to 5 s) unless the server closed for good (removed, not found, closed).
 */
export class ServerSocket {
  private ws: WebSocket | null = null
  private attempt = 0
  private timer: ReturnType<typeof setTimeout> | undefined
  private stopped = false
  private readonly url: string
  private readonly opts: Options

  constructor(path: string, opts: Options) {
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    this.url = `${proto}//${window.location.host}${path}`
    this.opts = opts
  }

  connect() {
    this.stopped = false
    this.open()
  }

  /** Sends a JSON command; false when the connection is not open. */
  send(msg: unknown): boolean {
    if (this.ws?.readyState !== WebSocket.OPEN) return false
    this.ws.send(JSON.stringify(msg))
    return true
  }

  close() {
    this.stopped = true
    clearTimeout(this.timer)
    this.ws?.close(1000)
    this.ws = null
  }

  private open() {
    this.opts.onStatus(this.attempt === 0 ? 'connecting' : 'reconnecting')
    const ws = this.opts.makeSocket ? this.opts.makeSocket(this.url) : new WebSocket(this.url)
    this.ws = ws
    ws.onopen = () => {
      this.attempt = 0
      this.opts.onStatus('open')
    }
    ws.onmessage = (ev: MessageEvent<string>) => {
      try {
        this.opts.onMessage(JSON.parse(ev.data))
      } catch {
        // not JSON: ignore
      }
    }
    ws.onclose = (ev: CloseEvent) => {
      if (this.ws !== ws || this.stopped) return
      this.ws = null
      if (FINAL.has(ev.code)) {
        this.opts.onStatus('closed', ev.code)
        return
      }
      const delay = DELAYS[Math.min(this.attempt, DELAYS.length - 1)]
      this.attempt++
      this.opts.onStatus('reconnecting')
      this.timer = setTimeout(() => {
        this.open()
      }, delay)
    }
  }
}

/** The connection of one table. */
export class TableSocket extends ServerSocket {
  constructor(code: string, opts: Options) {
    super(`/ws/tables/${encodeURIComponent(code)}`, opts)
  }
}
