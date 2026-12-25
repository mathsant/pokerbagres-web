import type { Award, AwardKind } from '../../../generated/messages'

/** The order of the show: the best and the worst of the night close it (spec 018, RF-005). */
const ORDER: AwardKind[] = ['atm', 'all_in_king', 'biggest_pot', 'bad_beat', 'shark', 'catfish']

export function showOrder(awards: Award[]): Award[] {
  return ORDER.flatMap((kind) => awards.filter((a) => a.kind === kind))
}

export interface Timing {
  /** When the climax happens and the winner shows up, in seconds. */
  revealAt: number
  /** When the next award comes by itself, in seconds. */
  duration: number
}

export const TIMING: Record<AwardKind, Timing> = {
  atm: { revealAt: 2.2, duration: 7 },
  all_in_king: { revealAt: 2.4, duration: 7 },
  biggest_pot: { revealAt: 2.6, duration: 7 },
  // Its cards take longer to read.
  bad_beat: { revealAt: 3, duration: 9 },
  shark: { revealAt: 2.6, duration: 7 },
  catfish: { revealAt: 2.6, duration: 7 },
}
