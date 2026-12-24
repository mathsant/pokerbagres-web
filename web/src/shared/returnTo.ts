/** Only pages of the app: an address from a link must not lead anywhere else. */
export function safeReturnTo(path: string | null): string {
  return path &&
    /^\/(new|tables|wallet|sit-and-go(\/[0-9A-Za-z-]+)?|m\/[0-9A-Za-z-]+|league(\/(\d+|(invite|result)\/[0-9A-Za-z-]+))?)?$/.test(
      path,
    )
    ? path
    : '/'
}

/** A page of the way in, which knows where to come back to. */
export function withReturnTo(page: string, returnTo: string): string {
  return returnTo === '/' ? page : `${page}?returnTo=${encodeURIComponent(returnTo)}`
}
