/**
 * localStorage that never throws: in private windows or with storage
 * blocked, a choice simply does not outlive the page.
 */
export function readStored(key: string): string | null {
  try {
    return window.localStorage.getItem(key)
  } catch {
    return null
  }
}

export function writeStored(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value)
  } catch {
    // not available: keep going without it
  }
}
