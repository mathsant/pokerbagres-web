import type { Me } from '../generated/messages'

/** Someone signed in, with a refill still to wait for. */
export const ME: Me = {
  account: { nickname: 'Traíra', email: 'ana@example.com', hasGoogle: true, hasPassword: false },
  balance: 15000,
  refill: { amount: 15000, availableInMs: 4 * 3600_000, intervalMs: 4 * 3600_000 },
  inPlay: null,
  sitAndGo: null,
  leagueMatch: null,
}
