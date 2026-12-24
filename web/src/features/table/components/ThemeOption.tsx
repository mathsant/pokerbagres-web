import { CardBackArt } from '../../../shared/components/cardBack'
import { PlayingCard } from '../../../shared/components/PlayingCard'
import { CARD_BACKS, SCENES, TABLES, backArt, pick } from '../themes/catalog'
import styles from './ThemeOption.module.css'

interface Props {
  name: string
  selected: boolean
  onPick: () => void
  /** What the thumbnail shows, by id: a scene, a table, both (a preset) or a back. */
  scene?: string
  table?: string
  cardBack?: string
}

/** A thumbnail with a name, to choose a part of the theme (design/components.md#themeoption). */
export function ThemeOption({ name, selected, onPick, scene, table, cardBack }: Props) {
  const style = table === undefined ? null : pick(TABLES, table)
  const kind = cardBack !== undefined ? styles.back : table === undefined ? styles.scene : ''
  return (
    <button type="button" className={styles.option} aria-pressed={selected} onClick={onPick}>
      <span className={[styles.thumb, kind].filter(Boolean).join(' ')} aria-hidden="true">
        {scene !== undefined && (
          <img className={styles.sceneArt} src={pick(SCENES, scene).art} alt="" />
        )}
        {style && (
          <span className={styles.tableArt}>
            <img src={style.art} alt="" style={{ boxShadow: `0 0.6em 0 ${style.edge}` }} />
          </span>
        )}
        {cardBack !== undefined && (
          <CardBackArt value={backArt(pick(CARD_BACKS, cardBack).id)}>
            <PlayingCard width={70} />
          </CardBackArt>
        )}
      </span>
      <span className={styles.name}>{name}</span>
    </button>
  )
}
