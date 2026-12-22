const AVATARS = 8

/** Avatar color of a seat, from the design list (tokens --color-avatar-N). */
export function avatarColor(seat: number): string {
  return `var(--color-avatar-${(seat % AVATARS) + 1})`
}

/** First letter of a nickname, upper case. */
export function initial(nickname: string): string {
  return Array.from(nickname.trim())[0]?.toLocaleUpperCase('pt-BR') ?? '?'
}
