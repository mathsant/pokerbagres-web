import type { SitAndGoResult } from '../../../generated/messages'
import { ChipStack } from '../../../shared/components/ChipStack'
import { formatChips } from '../../../shared/format'
import { playerName } from '../resultText'
import styles from './Podium.module.css'

/** The paid places: second, first and third, side by side. */
export function Podium({ result }: { result: SitAndGoResult }) {
  const steps = [2, 1, 3]
    .filter((place) => place <= result.prizes.length)
    .map((place) => {
      const players = result.players.filter((p) => p.position === place)
      return { place, players, prize: players[0]?.prize ?? result.prizes[place - 1] ?? 0 }
    })
    // Who ties for a place takes the next ones too.
    .filter(
      ({ place, players }) =>
        players.length > 0 ||
        !result.players.some((p) => {
          const tied = result.players.filter((q) => q.position === p.position).length
          return p.position > 0 && p.position < place && place < p.position + tied
        }),
    )
  return (
    <ol className={styles.podium} aria-label="Pódio">
      {steps.map(({ place, players, prize }) => (
        <li key={place} className={styles.step} style={{ order: [2, 1, 3].indexOf(place) }}>
          <ChipStack amount={prize} width={78} />
          <div
            className={styles.block}
            data-place={place}
            data-mine={players.some((p) => p.isYou) ? '' : undefined}
          >
            <span className={styles.place}>{place}º</span>
            <strong className={styles.name}>
              {players.length > 0 ? players.map(playerName).join(' e ') : 'Em jogo'}
            </strong>
            <span>
              {formatChips(prize)}
              {players.length > 1 && ' cada'}
            </span>
          </div>
        </li>
      ))}
    </ol>
  )
}
