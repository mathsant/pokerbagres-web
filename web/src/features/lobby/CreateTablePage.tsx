import { useState, type SubmitEvent } from 'react'
import type { BotLevel, Visibility } from '../../generated/messages'
import { useConfig, useCreateTable } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { MiniTable, type MiniSeat } from '../../shared/components/MiniTable'
import { avatarColor } from '../../shared/components/avatar'
import { Panel } from '../../shared/components/Panel'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { copyText } from '../../shared/clipboard'
import { formatChips } from '../../shared/format'
import { levelText } from '../table/labels'
import { errorText } from './errors'
import layout from './lobby.module.css'
import styles from './CreateTablePage.module.css'

const MAX_NAME = 24

const VISIBILITIES: readonly { value: Visibility; label: string }[] = [
  { value: 'private', label: 'Só com o link' },
  { value: 'public', label: 'Qualquer pessoa' },
]

/**
 * Create a table (design/screens/create-table.md): name, who can join, blinds,
 * seats and bots. "Só contas" comes in a later delivery.
 */
export function CreateTablePage() {
  const config = useConfig()
  const create = useCreateTable()
  const [name, setName] = useState('')
  const [visibility, setVisibility] = useState<Visibility>('private')
  const [blind, setBlind] = useState(1)
  const [seats, setSeats] = useState<number>()
  const [bots, setBots] = useState(0)
  const [botLevel, setBotLevel] = useState<BotLevel>('medium')
  const [copied, setCopied] = useState(false)

  if (config.isPending) return <LoadingPage />
  if (config.isError) {
    return (
      <div className="page-root">
        <TopBar />
        <main className={layout.main}>
          <p role="alert">{errorText(config.error)}</p>
        </main>
      </div>
    )
  }

  const { blindOptions, minSeats, maxSeats, startingStackBB, botLevels, publicTables } = config.data
  const chosen = blindOptions[Math.min(blind, blindOptions.length - 1)]
  const seatCount = seats ?? maxSeats
  // At least one seat stays for a person (RF-001).
  const botCount = Math.min(bots, seatCount - 1)
  const created = create.data

  // Changing any option goes back to the draft.
  function edit(fn: () => void) {
    fn()
    setCopied(false)
    create.reset()
  }

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!chosen) return
    create.mutate({
      name: name.trim(),
      smallBlind: chosen.small,
      bigBlind: chosen.big,
      seats: seatCount,
      ...(visibility === 'public' ? { visibility } : {}),
      ...(botCount > 0 ? { bots: botCount, botLevel } : {}),
    })
  }

  const preview: (MiniSeat | null)[] = Array.from({ length: seatCount }, (_, i) =>
    i === 0
      ? {
          initial: 'V',
          color: 'var(--color-avatar-me)',
          caption: 'você',
          captionColor: 'var(--color-accent)',
        }
      : i <= botCount
        ? { initial: 'B', color: avatarColor(i), caption: 'bot' }
        : null,
  )

  return (
    <div className="page-root">
      <TopBar />
      <main className={layout.main}>
        <form className={layout.columns} onSubmit={submit} noValidate>
          <div className={layout.stack}>
            <h1 className={layout.h1}>Criar mesa</h1>
            <TextInput
              label="Nome da mesa"
              placeholder="Mesa de terça"
              maxLength={MAX_NAME}
              value={name}
              onChange={(e) => {
                edit(() => {
                  setName(e.target.value)
                })
              }}
            />
            {publicTables ? (
              <fieldset className={styles.group}>
                <legend className={styles.legend}>Quem pode entrar</legend>
                <div className={styles.segments}>
                  {VISIBILITIES.map((v) => (
                    <button
                      key={v.value}
                      type="button"
                      className={styles.segment}
                      aria-pressed={v.value === visibility}
                      onClick={() => {
                        edit(() => {
                          setVisibility(v.value)
                        })
                      }}
                    >
                      {v.label}
                    </button>
                  ))}
                </div>
                {visibility === 'public' && (
                  <p className={layout.note}>
                    A mesa aparece no Início quando alguém senta. Você cuida dos bots, mas não pode
                    remover pessoas nem fechar a mesa.
                  </p>
                )}
              </fieldset>
            ) : (
              <div className={styles.group}>
                <span className={styles.legend}>Quem pode entrar</span>
                <p>Só com o link</p>
              </div>
            )}
            <fieldset className={styles.group}>
              <legend className={styles.legend}>Blinds</legend>
              <div className={styles.segments}>
                {blindOptions.map((b, i) => (
                  <button
                    key={`${b.small}/${b.big}`}
                    type="button"
                    className={styles.segment}
                    aria-pressed={i === blind}
                    onClick={() => {
                      edit(() => {
                        setBlind(i)
                      })
                    }}
                  >
                    {formatChips(b.small)}/{formatChips(b.big)}
                  </button>
                ))}
              </div>
              {chosen && (
                <p className={layout.note}>
                  Cada um começa com {formatChips(chosen.big * startingStackBB)} fichas.
                </p>
              )}
            </fieldset>
            <div className={styles.group}>
              <label htmlFor="seats" className={styles.legend}>
                Lugares
              </label>
              <div className={styles.slider}>
                <input
                  id="seats"
                  type="range"
                  min={minSeats}
                  max={maxSeats}
                  step={1}
                  value={seatCount}
                  onChange={(e) => {
                    edit(() => {
                      setSeats(Number(e.target.value))
                    })
                  }}
                />
                <output htmlFor="seats" className={styles.seatCount}>
                  {seatCount}
                </output>
              </div>
            </div>
            <div className={styles.group}>
              <span id="bots" className={styles.legend}>
                Bots para completar
              </span>
              <div className={styles.stepper}>
                <Button
                  size="square"
                  variant="secondary"
                  aria-label="Menos um bot"
                  disabled={botCount === 0}
                  onClick={() => {
                    edit(() => {
                      setBots(botCount - 1)
                    })
                  }}
                >
                  −
                </Button>
                <output role="status" aria-labelledby="bots" className={styles.seatCount}>
                  {botCount}
                </output>
                <Button
                  size="square"
                  variant="secondary"
                  aria-label="Mais um bot"
                  disabled={botCount >= seatCount - 1}
                  onClick={() => {
                    edit(() => {
                      setBots(botCount + 1)
                    })
                  }}
                >
                  +
                </Button>
              </div>
            </div>
            {botCount > 0 && (
              <fieldset className={styles.group}>
                <legend className={styles.legend}>Nível dos bots</legend>
                <div className={styles.segments}>
                  {botLevels.map((l) => (
                    <button
                      key={l}
                      type="button"
                      className={styles.segment}
                      aria-pressed={l === botLevel}
                      onClick={() => {
                        edit(() => {
                          setBotLevel(l)
                        })
                      }}
                    >
                      {levelText(l)}
                    </button>
                  ))}
                </div>
              </fieldset>
            )}
          </div>
          <div className={layout.stack}>
            <MiniTable seats={preview} />
            {created ? (
              <Panel title="Mesa pronta. Chame o pessoal">
                <div className={styles.link}>
                  <input
                    readOnly
                    aria-label="Link da mesa"
                    value={created.inviteUrl}
                    className={styles.linkText}
                    onFocus={(e) => {
                      e.target.select()
                    }}
                  />
                  <Button
                    variant="light"
                    size="md"
                    onClick={() => {
                      void copyText(created.inviteUrl).then(setCopied)
                    }}
                  >
                    {copied ? 'Copiado' : 'Copiar link'}
                  </Button>
                </div>
                <Button to={`/m/${created.code}`} size="xl" fullWidth>
                  Ir para a mesa
                </Button>
              </Panel>
            ) : (
              <>
                {create.isError && (
                  <p role="alert" className={styles.error}>
                    {errorText(create.error)}
                  </p>
                )}
                <Button type="submit" size="xl" fullWidth disabled={create.isPending}>
                  Criar mesa
                </Button>
              </>
            )}
          </div>
        </form>
      </main>
    </div>
  )
}
