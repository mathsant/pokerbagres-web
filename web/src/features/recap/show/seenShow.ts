import { readStored, writeStored } from '../../../shared/storage'

const key = (code: string) => `pokerbagres.recapShow.${code}`

/** Whether this browser already saw, or skipped, the show of a table. */
export const wasShowSeen = (code: string) => readStored(key(code)) === 'seen'

export const markShowSeen = (code: string) => {
  writeStored(key(code), 'seen')
}
