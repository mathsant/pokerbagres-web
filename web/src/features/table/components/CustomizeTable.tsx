import { useEffect, useId, useRef, useState } from 'react'
import { Button } from '../../../shared/components/Button'
import { clockProgress } from '../clock'
import type { Mode } from '../layout'
import {
  CARD_BACKS,
  DEFAULT_THEME,
  PRESETS,
  SCENES,
  TABLES,
  pick,
  sameTheme,
  type TableTheme,
} from '../themes/catalog'
import { useThemeStore } from '../themes/themeStore'
import type { TurnInfo } from './PlayerSeat'
import { ThemeOption } from './ThemeOption'
import { ThemePreview } from './ThemePreview'
import { useNow } from './TurnClock'
import styles from './CustomizeTable.module.css'

type Tab = 'presets' | keyof TableTheme

const PARTS: {
  tab: keyof TableTheme
  name: string
  list: readonly { id: string; name: string }[]
}[] = [
  { tab: 'scene', name: 'Cenário', list: SCENES },
  { tab: 'table', name: 'Mesa', list: TABLES },
  { tab: 'cardBack', name: 'Verso', list: CARD_BACKS },
]

const USED = 'Pronto, já está na mesa'

/** Any item but the current one. */
function another(list: readonly { id: string }[], current: string): string {
  const others = list.filter((o) => o.id !== current)
  return others[Math.floor(Math.random() * others.length)]?.id ?? current
}

/** What is left of the turn, second by second; not read aloud. */
function TurnTime({ turn }: { turn: TurnInfo }) {
  const now = useNow()
  const { phase, seconds } = clockProgress(
    turn.clock,
    turn.totals,
    Math.max(0, now - turn.receivedAt),
  )
  return (
    <span className={styles.time} role="timer">
      {phase === 'reserve' ? `Reserva: ${seconds} s` : `${seconds} s`}
    </span>
  )
}

interface Props {
  mode: Mode
  /** Set while the player has the turn (RF-011). */
  turn?: TurnInfo | undefined
  reconnecting: boolean
  onClose: () => void
}

/**
 * "Personalizar mesa" (design/screens/customize-table.md), over the table,
 * which goes on behind. Choosing changes the preview; only "Usar na mesa"
 * changes the table.
 */
export function CustomizeTable({ mode, turn, reconnecting, onClose }: Props) {
  const inUse = useThemeStore((s) => s.theme)
  const apply = useThemeStore((s) => s.apply)
  const [draft, setDraft] = useState(inUse)
  const [used, setUsed] = useState(false)
  const [chosenTab, setTab] = useState<Tab>(mode === 'mob' ? 'presets' : 'scene')
  // The computer shows the presets under the preview, without a tab.
  const tab = mode === 'desk' && chosenTab === 'presets' ? 'scene' : chosenTab
  const titleId = useId()
  const box = useRef<HTMLDivElement>(null)

  useEffect(() => {
    box.current?.focus()
  }, [])
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('keydown', onKey)
    }
  }, [onClose])

  const choose = (theme: TableTheme) => {
    setDraft(theme)
    setUsed(false)
  }
  const shuffle = () => {
    choose({
      scene: another(SCENES, draft.scene),
      table: another(TABLES, draft.table),
      cardBack: another(CARD_BACKS, draft.cardBack),
    })
  }
  const reset = () => {
    choose(DEFAULT_THEME)
  }

  const presets = PRESETS.map((p) => (
    <ThemeOption
      key={p.name}
      name={p.name}
      selected={sameTheme(p, draft)}
      onPick={() => {
        choose({ scene: p.scene, table: p.table, cardBack: p.cardBack })
      }}
      scene={p.scene}
      table={p.table}
    />
  ))
  const part = PARTS.find((p) => p.tab === tab)
  const tabs: { tab: Tab; name: string }[] =
    mode === 'mob' ? [{ tab: 'presets', name: 'Prontas' }, ...PARTS] : PARTS

  const header = (
    <>
      <header className={styles.header}>
        <div>
          <h1 id={titleId}>Personalizar mesa</h1>
          {mode === 'desk' && <p>Só você vê. Cada um na mesa escolhe a sua.</p>}
        </div>
        <Button size="sm" variant="secondary" onClick={onClose}>
          Fechar
        </Button>
      </header>
      {reconnecting && (
        <p className={styles.reconnecting} role="status">
          Reconectando…
        </p>
      )}
      <div className={[styles.turn, turn && styles.mine].filter(Boolean).join(' ')}>
        <span role="status">{turn && 'Sua vez'}</span>
        {turn && (
          <>
            <TurnTime turn={turn} />
            <Button size="sm" onClick={onClose}>
              Voltar à mesa
            </Button>
          </>
        )}
      </div>
    </>
  )
  const preview = (
    <div className={styles.preview}>
      <ThemePreview theme={draft} mode={mode} />
    </div>
  )
  const options = (
    <>
      <div className={styles.tabs} role="group" aria-label="O que mudar">
        {tabs.map((t) => (
          <button
            key={t.tab}
            type="button"
            aria-pressed={tab === t.tab}
            onClick={() => {
              setTab(t.tab)
            }}
          >
            {t.name}
          </button>
        ))}
      </div>
      <div className={styles.grid} role="group" aria-label={part?.name ?? 'Combinações prontas'}>
        {part
          ? part.list.map(({ id, name }) => (
              <ThemeOption
                key={id}
                name={name}
                selected={draft[part.tab] === id}
                onPick={() => {
                  choose({ ...draft, [part.tab]: id })
                }}
                {...{ [part.tab]: id }}
              />
            ))
          : presets}
      </div>
    </>
  )
  const use = (
    <>
      <Button
        fullWidth
        onClick={() => {
          apply(draft)
          setUsed(true)
        }}
      >
        {used ? USED : 'Usar na mesa'}
      </Button>
      {/* Read aloud; inside the button it would take its name away. */}
      <span className="visually-hidden" role="status">
        {used && USED}
      </span>
    </>
  )
  const change = (
    <div className={styles.change}>
      <Button size="md" variant="secondary" onClick={shuffle}>
        Sortear
      </Button>
      <Button size="md" variant="secondary" onClick={reset}>
        {mode === 'mob' ? 'Padrão' : 'Voltar ao padrão'}
      </Button>
    </div>
  )

  return (
    <div
      ref={box}
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      tabIndex={-1}
      className={[styles.screen, mode === 'mob' ? styles.phone : styles.computer].join(' ')}
    >
      {mode === 'desk' ? (
        <>
          <div className={styles.main}>
            {header}
            {preview}
            <div className={styles.presets} role="group" aria-label="Combinações prontas">
              {presets}
            </div>
          </div>
          <div className={styles.side}>
            {options}
            <div className={styles.foot}>
              {use}
              {change}
            </div>
          </div>
        </>
      ) : (
        <>
          {header}
          <div className={styles.scroll}>
            <div className={styles.summary}>
              {preview}
              <div className={styles.chosen}>
                <dl>
                  {PARTS.map((p) => (
                    <div key={p.tab}>
                      <dt>{p.name}</dt>
                      <dd>{pick(p.list, draft[p.tab]).name}</dd>
                    </div>
                  ))}
                </dl>
                {change}
              </div>
            </div>
            {options}
          </div>
          <div className={styles.foot}>
            {use}
            <p>Só você vê. Cada um na mesa escolhe a sua.</p>
          </div>
        </>
      )}
    </div>
  )
}
