import { useEffect, useState } from 'react'

/**
 * How much is left of `ms`, counted from `receivedAt` (performance.now()) and
 * drawn again every quarter of a second. The server owns the real clock.
 */
export function useCountdown(ms: number, receivedAt: number, running = true): number {
  const [now, setNow] = useState(() => performance.now())
  const ticking = running && ms > 0
  useEffect(() => {
    if (!ticking) return
    const id = setInterval(() => {
      setNow(performance.now())
    }, 250)
    return () => {
      clearInterval(id)
    }
  }, [ticking])
  return ticking ? Math.max(0, ms - Math.max(0, now - receivedAt)) : ms
}
