import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TableSocket, type SocketStatus } from './socket'

class FakeSocket {
  static all: FakeSocket[] = []
  readyState = 0
  sent: string[] = []
  onopen: (() => void) | null = null
  onmessage: ((ev: { data: string }) => void) | null = null
  onclose: ((ev: { code: number }) => void) | null = null
  constructor(readonly url: string) {
    FakeSocket.all.push(this)
  }
  send(s: string) {
    this.sent.push(s)
  }
  close() {
    this.readyState = 3
  }
  open() {
    this.readyState = 1
    this.onopen?.()
  }
}

function setup() {
  const statuses: [SocketStatus, number | undefined][] = []
  const messages: unknown[] = []
  const socket = new TableSocket('7K2QM9XA', {
    onMessage: (m) => messages.push(m),
    onStatus: (s, code) => statuses.push([s, code]),
    makeSocket: (url) => new FakeSocket(url) as unknown as WebSocket,
  })
  socket.connect()
  return { socket, statuses, messages }
}

beforeEach(() => {
  vi.useFakeTimers()
  FakeSocket.all = []
  vi.stubGlobal('WebSocket', { OPEN: 1 })
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('TableSocket', () => {
  it('opens the table path, passes messages and sends JSON', () => {
    const { socket, statuses, messages } = setup()
    const ws = sock(0)
    expect(ws.url).toMatch(/\/ws\/tables\/7K2QM9XA$/)
    expect(socket.send({ type: 'leave' })).toBe(false)
    ws.open()
    ws.onmessage?.({ data: '{"type":"removed"}' })
    expect(messages).toEqual([{ type: 'removed' }])
    expect(socket.send({ type: 'leave', actionSeq: 1 })).toBe(true)
    expect(ws.sent).toEqual(['{"type":"leave","actionSeq":1}'])
    expect(statuses).toEqual([
      ['connecting', undefined],
      ['open', undefined],
    ])
  })

  it('reconnects with a growing wait up to 5 s', () => {
    const { statuses } = setup()
    const waits = [500, 1000, 2000, 4000, 5000, 5000]
    for (const [i, wait] of waits.entries()) {
      sock(i).onclose?.({ code: 1006 })
      vi.advanceTimersByTime(wait - 1)
      expect(FakeSocket.all).toHaveLength(i + 1)
      vi.advanceTimersByTime(1)
      expect(FakeSocket.all).toHaveLength(i + 2)
    }
    expect(statuses.at(-1)).toEqual(['reconnecting', undefined])
  })

  it('resets the wait after a good connection and reconnects after 1008', () => {
    setup()
    sock(0).onclose?.({ code: 1006 })
    vi.advanceTimersByTime(500)
    sock(1).onclose?.({ code: 1006 })
    vi.advanceTimersByTime(1000)
    sock(2).open()
    sock(2).onclose?.({ code: 1008 })
    vi.advanceTimersByTime(500)
    expect(FakeSocket.all).toHaveLength(4)
  })

  it.each([4401, 4403, 4404, 4410])('stops for good on close %i', (code) => {
    const { statuses } = setup()
    sock(0).open()
    sock(0).onclose?.({ code })
    vi.advanceTimersByTime(10_000)
    expect(FakeSocket.all).toHaveLength(1)
    expect(statuses.at(-1)).toEqual(['closed', code])
  })

  it('does not reconnect after close()', () => {
    const { socket } = setup()
    socket.close()
    sock(0).onclose?.({ code: 1000 })
    vi.advanceTimersByTime(10_000)
    expect(FakeSocket.all).toHaveLength(1)
  })
})

function sock(i: number): FakeSocket {
  const s = FakeSocket.all[i]
  if (!s) throw new Error(`no socket ${i}`)
  return s
}
