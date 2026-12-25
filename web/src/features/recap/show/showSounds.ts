import type { AwardKind } from '../../../generated/messages'
import { noise, tone, withAudio } from '../../table/sound'
import { TIMING } from './order'

export interface Cue {
  /** Seconds from the start of the scene. */
  at: number
  play: () => void
}

const cue = (at: number, play: Parameters<typeof withAudio>[0]): Cue => ({
  at,
  play: () => {
    withAudio(play)
  },
})

const clink = (at: number, volume = 0.4) =>
  cue(at, (ac, to) => {
    noise(ac, to, 0, 0.03, 5200, 5, volume)
    tone(ac, to, 0, 2900 + Math.random() * 900, 0.06, 0.025)
  })

const thud = (at: number, volume = 0.9) =>
  cue(at, (ac, to) => {
    noise(ac, to, 0, 0.22, 110, 1, volume)
    tone(ac, to, 0, 70, 0.28, 0.16)
  })

const splash = (at: number, volume = 0.5) =>
  cue(at, (ac, to) => {
    noise(ac, to, 0, 0.7, 900, 0.5, volume)
    noise(ac, to, 0.06, 0.5, 2600, 0.7, volume * 0.6)
  })

/** The winner shows up. */
const fanfare = (at: number, notes: number[]) =>
  cue(at, (ac, to) => {
    notes.forEach((f, i) => {
      tone(ac, to, i * 0.09, f, 0.4, 0.06)
    })
  })

const every = (from: number, to: number, step: number) =>
  Array.from({ length: Math.floor((to - from) / step) }, (_, i) => from + i * step)

/** The sounds of each scene, made on the spot like the ones of the table: no files. */
export const CUES: Record<AwardKind, Cue[]> = {
  atm: [
    thud(0.45),
    ...every(1, 2.1, 0.12).map((at) =>
      cue(at, (ac, to) => {
        tone(ac, to, 0, 90 + at * 60, 0.09, 0.07)
      }),
    ),
    fanfare(TIMING.atm.revealAt, [880, 1175, 1568]),
    ...every(2.3, 6.8, 0.11).map((at) => clink(at, 0.28)),
  ],
  all_in_king: [
    ...every(0.3, 1.6, 0.16).map((at) => clink(at)),
    thud(TIMING.all_in_king.revealAt),
    fanfare(TIMING.all_in_king.revealAt, [523, 659, 784, 1047]),
  ],
  biggest_pot: [
    ...every(0.4, 2.4, 0.09).map((at) => clink(at, 0.3)),
    thud(TIMING.biggest_pot.revealAt, 1),
    fanfare(TIMING.biggest_pot.revealAt, [659, 784, 988, 1319]),
    ...every(2.8, 5.6, 0.09).map((at) => clink(at, 0.25)),
  ],
  bad_beat: [
    ...every(0.3, 2.3, 0.27).map((at) =>
      cue(at, (ac, to) => {
        noise(ac, to, 0, 0.09, 2600, 0.8, 0.35)
      }),
    ),
    cue(TIMING.bad_beat.revealAt, (ac, to) => {
      noise(ac, to, 0, 0.12, 1800, 1.5, 0.9)
      noise(ac, to, 0.05, 0.2, 500, 1, 0.7)
      ;[440, 415, 392, 330].forEach((f, i) => {
        tone(ac, to, 0.2 + i * 0.22, f, 0.42, 0.06)
      })
    }),
  ],
  shark: [
    ...every(0.1, 2, 0.42).map((at, i) =>
      cue(at, (ac, to) => {
        tone(ac, to, 0, i % 2 ? 87 : 82, 0.3, 0.16)
        tone(ac, to, 0, i % 2 ? 175 : 165, 0.2, 0.05)
      }),
    ),
    splash(2.2),
    thud(TIMING.shark.revealAt, 1),
    fanfare(TIMING.shark.revealAt + 0.1, [392, 523, 659, 784]),
    ...every(2.8, 4, 0.1).map((at) => clink(at)),
  ],
  catfish: [
    splash(0.5, 0.2),
    cue(1.6, (ac, to) => {
      tone(ac, to, 0, 220, 0.12, 0.1)
      tone(ac, to, 0.1, 165, 0.16, 0.1)
    }),
    splash(TIMING.catfish.revealAt - 0.15, 0.6),
    // The sad trombone.
    cue(TIMING.catfish.revealAt, (ac, to) => {
      ;[311, 294, 277, 233].forEach((f, i) => {
        tone(ac, to, 0.15 + i * 0.26, f, i === 3 ? 0.9 : 0.3, 0.08)
      })
    }),
    ...every(3.4, 6.6, 0.55).map((at) => splash(at, 0.12)),
  ],
}
