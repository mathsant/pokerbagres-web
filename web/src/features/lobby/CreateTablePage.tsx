import { useState, type SubmitEvent } from 'react'
import { useConfig, useCreateTable } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { MiniTable, type MiniSeat } from '../../shared/components/MiniTable'
import { Panel } from '../../shared/components/Panel'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { copyText } from '../../shared/clipboard'
import { formatChips } from '../../shared/format'
import { errorText } from './errors'
import layout from './lobby.module.css'
import styles from './CreateTablePage.module.css'

const MAX_NAME = 24

/**
 * Create a table (design/screens/create-table.md): name, blinds and seats
 * only. Bots, "Qualquer pessoa" and "Só contas" come in later deliveries.
 */
export function CreateTablePage() {
  const config = useConfig()
  const create = useCreateTable()
  const [name, setName] = useState('')
  const [blind, setBlind] = useState(1)
  const [seats, setSeats] = useState<number>()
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

  const { blindOptions, minSeats, maxSeats, startingStackBB } = config.data
  const chosen = blindOptions[Math.min(blind, blindOptions.length - 1)]
  const seatCount = seats ?? maxSeats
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
            <div className={styles.group}>
              <span className={styles.legend}>Quem pode entrar</span>
              <p>Só com o link</p>
            </div>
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
