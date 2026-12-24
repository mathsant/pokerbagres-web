const chips = new Intl.NumberFormat('pt-BR')

/** Chips in pt-BR, with a dot for thousands: 15.000. */
export function formatChips(n: number): string {
  return chips.format(n)
}

/** Typed chips, with or without dots for thousands, or null when not a whole number. */
export function parseChips(text: string): number | null {
  const t = text.trim()
  return /^(\d+|\d{1,3}(\.\d{3})+)$/.test(t) ? Number(t.replaceAll('.', '')) : null
}

/** Stands for the nickname in the scoreboard of who deleted the account. */
export const DELETED_ACCOUNT = 'Conta apagada'

/** Signed chips for the scoreboard: +2.000, −500, 0. */
export function formatNet(n: number): string {
  if (n > 0) return `+${formatChips(n)}`
  if (n < 0) return `−${formatChips(-n)}`
  return '0'
}

/** Short code as people read it: 7K2Q-M9XA. */
export function formatCode(code: string): string {
  return code.length === 8 ? `${code.slice(0, 4)}-${code.slice(4)}` : code
}

/** Accepts a full invite link or a typed code and returns the code, or null. */
export function codeFromInvite(input: string): string | null {
  const text = input.trim()
  const fromLink = /\/m\/([0-9a-z-]+)/i.exec(text)
  const raw = (fromLink?.[1] ?? text).replaceAll('-', '').toUpperCase()
  return /^[0-9A-HJKMNP-TV-Z]{8}$/.test(raw) ? raw : null
}

export function inviteUrl(code: string): string {
  return `${window.location.origin}/m/${code}`
}

/** A wait in hours and minutes, rounded up: 3h 59min, 12min. */
export function formatWait(ms: number): string {
  const minutes = Math.max(1, Math.ceil(ms / 60_000))
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  if (h === 0) return `${m}min`
  return m === 0 ? `${h}h` : `${h}h ${m}min`
}

/** Local time of an instant: 17h30. */
export function formatTime(at: number): string {
  const d = new Date(at)
  return `${d.getHours()}h${String(d.getMinutes()).padStart(2, '0')}`
}

/** Day and time of an instant: Terça, 29 de dezembro, às 21h. */
export function formatWhen(iso: string): string {
  const d = new Date(iso)
  const weekday = d.toLocaleDateString('pt-BR', { weekday: 'long' }).replace('-feira', '')
  const day = d.toLocaleDateString('pt-BR', { day: 'numeric', month: 'long' })
  const time = d.getMinutes() === 0 ? `${d.getHours()}h` : formatTime(d.getTime())
  return `${weekday.charAt(0).toUpperCase()}${weekday.slice(1)}, ${day}, às ${time}`
}

const MONTHS = 'jan fev mar abr mai jun jul ago set out nov dez'.split(' ')

/** Local day of an instant: 22 dez. */
export function formatDay(iso: string): string {
  const d = new Date(iso)
  return `${d.getDate()} ${MONTHS[d.getMonth()] ?? ''}`
}
