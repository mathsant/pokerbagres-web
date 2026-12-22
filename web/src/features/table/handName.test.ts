import { describe, expect, it } from 'vitest'
import type { HandResult } from '../../generated/messages'
import { handName, resultText } from './handName'

const rank = (category: string, ranks: string[]) => ({ category, ranks, cards: [] })

describe('handName', () => {
  it.each([
    ['high_card', ['A', 'J', '9', '7', '4'], 'carta alta, ás'],
    ['one_pair', ['K', 'Q', '9', '4'], 'um par de reis'],
    ['one_pair', ['T', 'A', '9', '4'], 'um par de dez'],
    ['two_pair', ['K', '7', 'J'], 'dois pares, reis e setes'],
    ['three_of_a_kind', ['Q', 'A', '2'], 'trinca de damas'],
    ['straight', ['5'], 'sequência até o 5'],
    ['straight', ['Q'], 'sequência até a dama'],
    ['straight', ['A'], 'sequência até o ás'],
    ['flush', ['A', 'J', '8', '4', '2'], 'flush, ás alto'],
    ['full_house', ['K', '7'], 'full house, reis com setes'],
    ['four_of_a_kind', ['3', 'A'], 'quadra de três'],
    ['straight_flush', ['9'], 'straight flush até o 9'],
    ['straight_flush', ['A'], 'royal flush'],
  ])('%s %j', (category, ranks, text) => {
    expect(handName(rank(category, ranks))).toBe(text)
  })
})

describe('resultText', () => {
  const names = (seat: number) => ['Você', 'Duda', 'Bia'][seat] ?? '?'

  function result(pots: HandResult['pots']): HandResult {
    return { pots, shown: [], finalStacks: [] }
  }

  it('says who won, how much and with what', () => {
    const r = result([
      {
        amount: 3375,
        winners: [{ seat: 1, amount: 3375, rank: rank('one_pair', ['K', 'Q', '9', '4']) }],
      },
    ])
    expect(resultText(r, names, 0)).toBe('Duda leva 3.375 com um par de reis')
  })

  it('speaks to the player when they win', () => {
    const r = result([
      {
        amount: 3375,
        winners: [{ seat: 0, amount: 3375, rank: rank('two_pair', ['K', '7', 'J']) }],
      },
    ])
    expect(resultText(r, names, 0)).toBe('Você venceu 3.375 com dois pares, reis e setes')
  })

  it('has no hand when everybody folded', () => {
    const won = result([{ amount: 150, winners: [{ seat: 0, amount: 150 }] }])
    expect(resultText(won, names, 0)).toBe('O pote é seu')
    const lost = result([{ amount: 150, winners: [{ seat: 1, amount: 150 }] }])
    expect(resultText(lost, names, 0)).toBe('Duda leva o pote')
  })

  it('joins several pots and split pots with ". "', () => {
    const r = result([
      {
        amount: 600,
        winners: [
          { seat: 1, amount: 300, rank: rank('straight', ['5']) },
          { seat: 2, amount: 300, rank: rank('straight', ['5']) },
        ],
      },
      {
        amount: 400,
        winners: [{ seat: 0, amount: 400, rank: rank('flush', ['A', 'J', '8', '4', '2']) }],
      },
    ])
    expect(resultText(r, names, 0)).toBe(
      'Duda leva 300 com sequência até o 5. Bia leva 300 com sequência até o 5. Você venceu 400 com flush, ás alto',
    )
  })
})
