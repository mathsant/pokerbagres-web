import { DELETED_ACCOUNT } from '../../shared/format'

/** A nickname is empty when the account was deleted. */
export function nameOf(nickname: string): string {
  return nickname || DELETED_ACCOUNT
}

/** Ana, Bia e Caio */
export function join(names: string[]): string {
  const last = names.at(-1) ?? ''
  return names.length < 2 ? last : `${names.slice(0, -1).join(', ')} e ${last}`
}
