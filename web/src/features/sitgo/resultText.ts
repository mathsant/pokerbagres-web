import type { ResultPlayer, SitAndGoResult } from '../../generated/messages'
import { DELETED_ACCOUNT, formatChips } from '../../shared/format'
import { handName } from '../table/handName'

export function playerName(p: ResultPlayer): string {
  return p.isDeleted ? DELETED_ACCOUNT : p.nickname
}

/** The title and the lines about how it ended for the reader (RF-027). */
export function resultSummary(r: SitAndGoResult): { title: string; lines: string[] } {
  const me = r.players.find((p) => p.isYou)
  const hand = r.winningHand ? ` com ${handName(r.winningHand)}` : ''
  const lines: string[] = []
  if (!me) return { title: 'Resultado', lines }
  const prize = `Prêmio de ${formatChips(me.prize)} fichas, já na carteira.`
  if (r.status === 'cancelled') {
    if (me.position > 0) {
      lines.push(`Você já tinha ficado em ${me.position}º lugar.`)
      lines.push(me.prize > 0 ? prize : 'Essa posição não tem prêmio.')
    } else {
      lines.push(`${formatChips(me.refund)} fichas voltaram para a sua carteira.`)
    }
    lines.push('O prêmio que faltava pagar foi dividido entre quem ainda jogava.')
    return { title: 'Partida cancelada', lines }
  }
  if (me.position === 0) return { title: 'Você ainda está no jogo', lines }
  if (me.position === 1)
    return { title: 'Você venceu!', lines: [prize, `A última mão foi sua${hand}.`] }

  const tied = r.players.filter((p) => p.position === me.position && !p.isYou)
  if (tied.length > 0) {
    lines.push(`Você dividiu o ${me.position}º lugar com ${tied.map(playerName).join(' e ')}.`)
  }
  lines.push(me.prize > 0 ? prize : 'Essa posição não tem prêmio.')
  const winner = r.players.find((p) => p.position === 1)
  lines.push(winner ? `${playerName(winner)} venceu a final${hand}.` : 'A partida continua.')
  return { title: `Você ${tied.length > 0 ? 'empatou' : 'ficou'} em ${me.position}º`, lines }
}
