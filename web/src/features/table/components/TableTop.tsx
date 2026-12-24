import { FlipCard } from '../../../shared/components/FlipCard'
import { geometry, type Mode } from '../layout'
import { DEFAULT_THEME, TABLES, pick, type TableStyle } from '../themes/catalog'
import styles from './TableTop.module.css'

const EDGE_COLORS = ['#0B0506', '#12080A', '#170B0D', '#1C0D10', '#221013', '#2A1417']

interface Props {
  mode: Mode
  board: string[]
  /** How many of the last board cards are face down. */
  boardDown?: number
  /** Board cards turning now, by index. */
  turning?: ReadonlySet<number>
  /** Cards of the winning hand, with the amber ring. */
  winning: ReadonlySet<string>
  /** Screen position of the dealer button, or null without a hand. */
  dealer: number | null
  /** Id of the rail and felt; the classic ones by default. */
  table?: string
}

/** The felt while its art does not arrive, or if it never does. */
const plainFelt = ({ felt }: TableStyle) =>
  `radial-gradient(ellipse at 50% 44%, ${felt[0]} 0%, ${felt[1]} 60%, ${felt[2]} 100%)`

/**
 * The table in perspective: chairs, rail, felt, the five board places and
 * the dealer button (design/screens/table.md, "Perspectiva").
 */
export function TableTop({
  mode,
  board,
  boardDown = 0,
  turning,
  winning,
  dealer,
  table = DEFAULT_THEME.table,
}: Props) {
  // Null: the classic table, drawn here by the CSS.
  const style = table === DEFAULT_THEME.table ? null : pick(TABLES, table)
  const g = geometry(mode)
  const dealerAt = dealer === null ? undefined : g.dealer[dealer]
  return (
    <>
      {g.chairs.map(([x, y, w, h, r], i) => (
        <div
          key={i}
          className={styles.chair}
          style={{ left: x, top: y, width: w, height: h, transform: `rotate(${r}deg)` }}
          aria-hidden="true"
        >
          <i />
        </div>
      ))}
      <div
        className={styles.camera}
        style={{
          width: g.w,
          height: g.h,
          perspective: g.perspective,
          perspectiveOrigin: `${g.cx}px ${g.cy}px`,
        }}
      >
        <div
          className={styles.plane}
          style={{
            left: g.cx - g.tw / 2,
            top: g.cy - g.th / 2,
            width: g.tw,
            height: g.th,
            transform: `rotateX(${g.tilt}deg)`,
          }}
        >
          <div
            className={styles.layer}
            style={{
              borderRadius: g.radius,
              background: 'rgba(0,0,0,.5)',
              filter: `blur(${g.rail * 0.7}px)`,
              transform: `translateZ(${(g.edges[0] ?? 0) * 2.4}px)`,
            }}
          />
          {g.edges.map((z, i) => (
            <div
              key={z}
              className={styles.layer}
              style={{
                borderRadius: g.radius,
                background: style?.edge ?? EDGE_COLORS[i + 6 - g.edges.length],
                transform: `translateZ(${z}px)`,
              }}
            />
          ))}
          <div
            className={[styles.layer, styles.rail].join(' ')}
            style={{
              borderRadius: g.radius,
              background: style?.edge,
              boxShadow: `inset 0 0 0 ${g.rail / 16}px rgba(255,220,200,.16)`,
            }}
          />
          <div
            className={[styles.layer, styles.felt].join(' ')}
            style={{
              inset: g.rail,
              borderRadius: g.radius - g.rail,
              background: style ? plainFelt(style) : undefined,
              boxShadow: `inset 0 0 0 ${g.rail / 9}px ${style?.felt[2] ?? '#0A2C31'}, inset 0 ${g.rail / 2}px ${g.rail}px rgba(0,0,0,.5)`,
            }}
          />
          {style ? (
            <div
              className={[styles.layer, styles.art].join(' ')}
              style={{
                borderRadius: g.radius,
                backgroundImage: `url("${(mode === 'mob' && style.portrait) || style.art}")`,
              }}
              data-table={style.id}
            />
          ) : (
            g.line > 0 && (
              <div
                className={[styles.layer, styles.line].join(' ')}
                style={{ inset: g.line, borderRadius: g.radius - g.line }}
              />
            )
          )}
          <div
            className={styles.board}
            style={{
              left: (g.tw - 5 * g.boardCard - 4 * g.boardGap) / 2,
              top: g.boardTop,
              gap: g.boardGap,
            }}
            aria-label="Cartas da mesa"
            role="group"
          >
            {[0, 1, 2, 3, 4].map((i) => {
              const card = board[i]
              return card ? (
                <div key={i} className={styles.boardCard} data-motion={`board-${i}`}>
                  <FlipCard
                    card={i < board.length - boardDown ? card : undefined}
                    turning={turning?.has(i)}
                    width={g.boardCard}
                    glow={winning.has(card)}
                    dim={winning.size > 0 && !winning.has(card)}
                  />
                </div>
              ) : (
                <div
                  key={i}
                  className={styles.slot}
                  style={{ width: g.boardCard, height: g.boardCard * 1.4 }}
                />
              )
            })}
          </div>
          {dealerAt && (
            <div
              className={styles.dealer}
              style={{
                left: (g.tw - g.dealerSize) / 2,
                top: (g.th - g.dealerSize) / 2,
                transform: `translate(${dealerAt[0]}px, ${dealerAt[1]}px)`,
                width: g.dealerSize,
                height: g.dealerSize,
                fontSize: g.dealerSize * 0.56,
              }}
              aria-label="Dealer"
              role="img"
            >
              D
            </div>
          )}
        </div>
      </div>
    </>
  )
}
