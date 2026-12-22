const chips = new Intl.NumberFormat('pt-BR')

/** Chips in pt-BR, with a dot for thousands: 15.000. */
export function formatChips(n: number): string {
  return chips.format(n)
}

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
