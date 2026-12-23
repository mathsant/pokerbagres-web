import { readStored, writeStored } from '../../shared/storage'

const key = (code: string) => `pokerbagres.muted.${code}`

/** playerIds whose reactions this browser hides at a table (RF-027). */
export function loadMuted(code: string): string[] {
  try {
    const list: unknown = JSON.parse(readStored(key(code)) ?? '[]')
    return Array.isArray(list) ? list.filter((id) => typeof id === 'string') : []
  } catch {
    return []
  }
}

export function saveMuted(code: string, ids: string[]) {
  writeStored(key(code), JSON.stringify(ids))
}
