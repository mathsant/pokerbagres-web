import { useEffect, useState } from 'react'

/**
 * `ms` plus the time since `receivedAt` (performance.now()) while it runs,
 * drawn again every quarter of a second. The server owns the real clock.
 */
export function useElapsed(ms: number, receivedAt: number, running: boolean): number {
  const [now, setNow] = useState(() => performance.now())
  useEffect(() => {
    if (!running) return
    const id = setInterval(() => {
      setNow(performance.now())
    }, 250)
    return () => {
      clearInterval(id)
    }
  }, [running])
  return running ? ms + Math.max(0, now - receivedAt) : ms
}
