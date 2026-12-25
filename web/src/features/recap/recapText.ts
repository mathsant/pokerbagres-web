import type { Award, AwardKind, AwardPlayer } from '../../generated/messages'
import { DELETED_ACCOUNT, formatChips, formatNet } from '../../shared/format'
import { handName } from '../table/handName'

export const AWARDS: Record<AwardKind, { title: string; emoji: string }> = {
  shark: { title: 'Tubarão', emoji: '🦈' },
  catfish: { title: 'Bagre da noite', emoji: '🐟' },
  atm: { title: 'Caixa eletrônico', emoji: '🏧' },
  all_in_king: { title: 'Rei do all-in', emoji: '👑' },
  biggest_pot: { title: 'Maior pote', emoji: '💰' },
  bad_beat: { title: 'Pior azar', emoji: '💔' },
}

const list = new Intl.ListFormat('pt-BR', { type: 'conjunction' })

/** Name in running text, where there is no badge. */
export function playerName(p: Pick<AwardPlayer, 'nickname' | 'isBot' | 'isDeleted'>): string {
  const name = p.isDeleted ? DELETED_ACCOUNT : p.nickname
  return p.isBot ? `${name} (bot)` : name
}

export const playerNames = (players: AwardPlayer[]) => list.format(players.map(playerName))

/** What goes next to the names; empty when the reason says it all. */
export function awardValue({ kind, value }: Award): string {
  switch (kind) {
    case 'shark':
    case 'catfish':
      return formatNet(value)
    case 'atm':
      return `${value} ${value === 1 ? 'vez' : 'vezes'}`
    case 'all_in_king':
      return `${value} ${value === 1 ? 'mão' : 'mãos'}`
    case 'biggest_pot':
      return formatChips(value)
    case 'bad_beat':
      return ''
  }
}

/** Why they got it. */
export function awardReason({ kind, players, beatenBy = [] }: Award): string {
  const many = players.length > 1
  switch (kind) {
    case 'shark':
      return many ? 'Foram os que mais ganharam na noite.' : 'Quem mais ganhou na noite.'
    case 'catfish':
      return many
        ? 'Morderam a isca: foram os que mais perderam.'
        : 'Mordeu a isca: quem mais perdeu na noite.'
    case 'atm':
      return many
        ? 'Foram os que mais voltaram para pegar fichas.'
        : 'Quem mais voltou para pegar fichas.'
    case 'all_in_king':
      return many ? 'Foram os que mais puseram tudo na mesa.' : 'Quem mais pôs tudo na mesa.'
    case 'biggest_pot': {
      const hands = players.flatMap((p) => (p.rank ? [{ p, hand: handName(p.rank) }] : []))
      if (hands.length === 0) return 'Levou sem precisar mostrar as cartas.'
      if (!many) return `Levou com ${hands[0]?.hand ?? ''}.`
      return `Pote dividido: ${list.format(hands.map(({ p, hand }) => `${playerName(p)} com ${hand}`))}.`
    }
    case 'bad_beat': {
      const mine = players[0]?.rank
      const theirs = beatenBy[0]?.rank
      return (
        `Perdeu com ${mine ? handName(mine) : 'uma mão forte'} para ${playerNames(beatenBy)}` +
        (theirs ? `, com ${handName(theirs)}.` : '.')
      )
    }
  }
}
