import { describe, expect, it } from 'vitest'
import type { Award, AwardPlayer } from '../../generated/messages'
import { awardReason, awardValue, playerNames } from './recapText'

const person = (nickname: string, extra: Partial<AwardPlayer> = {}): AwardPlayer => ({
  nickname,
  isBot: false,
  isDeleted: false,
  ...extra,
})
const full = { category: 'full_house', ranks: ['K', '7'], cards: [] }
const quads = { category: 'four_of_a_kind', ranks: ['7', 'K'], cards: [] }

describe('recap texts', () => {
  it('names people, bots and deleted accounts', () => {
    expect(
      playerNames([
        person('Bia'),
        person('Piaba', { isBot: true }),
        person('', { isDeleted: true }),
      ]),
    ).toBe('Bia, Piaba (bot) e Conta apagada')
  })

  it('writes the value of each award', () => {
    const of = (kind: Award['kind'], value: number) => awardValue({ kind, value, players: [] })
    expect(of('shark', 8200)).toBe('+8.200')
    expect(of('catfish', -5000)).toBe('−5.000')
    expect(of('atm', 1)).toBe('1 vez')
    expect(of('atm', 3)).toBe('3 vezes')
    expect(of('all_in_king', 1)).toBe('1 mão')
    expect(of('all_in_king', 4)).toBe('4 mãos')
    expect(of('biggest_pot', 12400)).toBe('12.400')
    expect(of('bad_beat', 0)).toBe('')
  })

  it('says why, for one and for many', () => {
    expect(awardReason({ kind: 'atm', value: 1, players: [person('Bia')] })).toBe(
      'Quem mais voltou para pegar fichas.',
    )
    expect(awardReason({ kind: 'atm', value: 2, players: [person('Bia'), person('Rafa')] })).toBe(
      'Foram os que mais voltaram para pegar fichas.',
    )
  })

  it('tells the biggest pot with, without and with many hands', () => {
    const pot = (players: AwardPlayer[]) => awardReason({ kind: 'biggest_pot', value: 1, players })
    expect(pot([person('Bia')])).toBe('Levou sem precisar mostrar as cartas.')
    expect(pot([person('Bia', { rank: full })])).toBe('Levou com full house, reis com setes.')
    expect(pot([person('Bia', { rank: full }), person('Rafa', { rank: quads })])).toBe(
      'Pote dividido: Bia com full house, reis com setes e Rafa com quadra de setes.',
    )
  })

  it('tells the bad beat with both hands', () => {
    expect(
      awardReason({
        kind: 'bad_beat',
        value: 0,
        players: [person('Duda', { rank: full })],
        beatenBy: [person('Piaba', { isBot: true, rank: quads })],
      }),
    ).toBe('Perdeu com full house, reis com setes para Piaba (bot), com quadra de setes.')
  })
})
