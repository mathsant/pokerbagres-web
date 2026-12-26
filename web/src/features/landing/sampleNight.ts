import type { Award, ScoreRow } from '../../generated/messages'

// A made-up night. The chips add up: 7 stacks of 5.000.
const person = { isBot: false, isDeleted: false }
const row = { ...person, seated: true, position: 0 }

export const SAMPLE_SCORES: ScoreRow[] = [
  { ...row, nickname: 'Bia', buyIns: 1, handsWon: 21, stack: 18_400, net: 13_400 },
  { ...row, nickname: 'Rafa', buyIns: 1, handsWon: 14, stack: 11_250, net: 6_250 },
  { ...row, nickname: 'Duda', buyIns: 1, handsWon: 12, stack: 5_350, net: 350 },
  { ...row, nickname: 'Caio', buyIns: 4, handsWon: 8, stack: 0, net: -20_000 },
]

/** In the order of the show. */
export const SAMPLE_AWARDS: Award[] = [
  { kind: 'atm', value: 3, players: [{ ...person, nickname: 'Caio' }] },
  { kind: 'all_in_king', value: 6, players: [{ ...person, nickname: 'Rafa' }] },
  {
    kind: 'biggest_pot',
    value: 14_200,
    players: [
      {
        ...person,
        nickname: 'Bia',
        holeCards: ['Ah', 'Jh'],
        rank: { category: 'flush', ranks: ['A'], cards: ['Ah', 'Jh', '9h', '6h', '2h'] },
      },
    ],
    board: ['9h', '6h', '2h', 'Kc', '4s'],
  },
  {
    kind: 'bad_beat',
    value: 0,
    players: [
      {
        ...person,
        nickname: 'Duda',
        holeCards: ['Kh', 'Kd'],
        rank: { category: 'full_house', ranks: ['K', '7'], cards: ['Kh', 'Kd', 'Ks', '7c', '7d'] },
      },
    ],
    board: ['Ks', '7c', '7d', '2h', '9s'],
    beatenBy: [
      {
        ...person,
        nickname: 'Rafa',
        holeCards: ['7h', '7s'],
        rank: {
          category: 'four_of_a_kind',
          ranks: ['7', 'K'],
          cards: ['7h', '7s', '7c', '7d', 'Ks'],
        },
      },
    ],
  },
  { kind: 'shark', value: 13_400, players: [{ ...person, nickname: 'Bia' }] },
  { kind: 'catfish', value: -20_000, players: [{ ...person, nickname: 'Caio' }] },
]
