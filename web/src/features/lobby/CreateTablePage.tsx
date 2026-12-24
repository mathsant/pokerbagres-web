import { useState, type SubmitEvent } from 'react'
import type { BotLevel } from '../../generated/messages'
import { useConfig, useCreateTable, useMe } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { MiniTable, type MiniSeat } from '../../shared/components/MiniTable'
import { avatarColor } from '../../shared/components/avatar'
import { Panel } from '../../shared/components/Panel'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { copyText } from '../../shared/clipboard'
import { formatChips } from '../../shared/format'
import { LoginNotice } from '../account/LoginNotice'
import { levelText } from '../table/labels'
import { errorText } from './errors'
import layout from './lobby.module.css'
import styles from './CreateTablePage.module.css'

const MAX_NAME = 24

type Access = 'link' | 'anyone' | 'accounts'

const ACCESS_LABELS: Record<Access, string> = {
  link: 'Só com o link',
  anyone: 'Qualquer pessoa',
  accounts: 'Só contas',
}

/**
 * Create a table (design/screens/create-table.md): name, who can join, blinds,
 * seats and bots. "Só contas" plays with the chips of the wallet, without bots.
 */
export function CreateTablePage() {
  const config = useConfig()
  const me = useMe()
  const create = useCreateTable()
  const [name, setName] = useState('')
  const [access, setAccess] = useState<Access>('link')
  const [listed, setListed] = useState(false)
  const [blind, setBlind] = useState(1)
  const [seats, setSeats] = useState<number>()
  const [bots, setBots] = useState(0)
  const [botLevel, setBotLevel] = useState<BotLevel>('medium')
  const [reveal, setReveal] = useState(false)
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

  const { blindOptions, minSeats, maxSeats, startingStackBB, botLevels, publicTables, accounts } =
    config.data
  const chosen = blindOptions[Math.min(blind, blindOptions.length - 1)]
  const seatCount = seats ?? maxSeats
  const wallet = access === 'accounts'
  // At least one seat stays for a person (RF-001).
  const botCount = wallet ? 0 : Math.min(bots, seatCount - 1)
  const accesses: Access[] = [
    'link',
    ...(publicTables ? (['anyone'] as const) : []),
    ...(accounts ? (['accounts'] as const) : []),
  ]
  const isPublic = access === 'anyone' || (wallet && publicTables && listed)
  const mustSignIn = wallet && me.data?.account === null
  const created = create.data

  // Changing any option goes back to the draft.
  function edit(fn: () => void) {
    fn()
    setCopied(false)
    create.reset()
  }

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!chosen || mustSignIn) return
    create.mutate({
      name: name.trim(),
      smallBlind: chosen.small,
      bigBlind: chosen.big,
      seats: seatCount,
      ...(isPublic ? { visibility: 'public' as const } : {}),
      ...(wallet ? { chipKind: 'wallet' as const } : {}),
      ...(botCount > 0 ? { bots: botCount, botLevel } : {}),
      ...(access === 'link' && reveal ? { revealHands: true } : {}),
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
        <LoginNotice />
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
            {accesses.length > 1 ? (
              <fieldset className={styles.group}>
                <legend className={styles.legend}>Quem pode entrar</legend>
                <div className={styles.segments}>
                  {accesses.map((a) => (
                    <button
                      key={a}
                      type="button"
                      className={styles.segment}
                      aria-pressed={a === access}
                      onClick={() => {
                        edit(() => {
                          setAccess(a)
                        })
                      }}
                    >
                      {ACCESS_LABELS[a]}
                    </button>
                  ))}
                </div>
                {access === 'anyone' && (
                  <p className={layout.note}>
                    A mesa aparece no Início quando alguém senta. Você cuida dos bots, mas não pode
                    remover pessoas nem fechar a mesa.
                  </p>
                )}
                {wallet && (
                  <p className={layout.note}>
                    Mesas só para contas usam as fichas da carteira e não aceitam bots.
                  </p>
                )}
              </fieldset>
            ) : (
              <div className={styles.group}>
                <span className={styles.legend}>Quem pode entrar</span>
                <p>Só com o link</p>
              </div>
            )}
            {wallet && publicTables && (
              <fieldset className={styles.group}>
                <legend className={styles.legend}>Como as contas chegam até ela</legend>
                <div className={styles.segments}>
                  {[false, true].map((l) => (
                    <button
                      key={String(l)}
                      type="button"
                      className={styles.segment}
                      aria-pressed={l === listed}
                      onClick={() => {
                        edit(() => {
                          setListed(l)
                        })
                      }}
                    >
                      {l ? 'Em Mesas abertas' : 'Pelo link'}
                    </button>
                  ))}
                </div>
                {listed && (
                  <p className={layout.note}>
                    A mesa aparece no Início quando alguém senta. Você não pode remover pessoas nem
                    fechar a mesa.
                  </p>
                )}
              </fieldset>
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
                  {wallet
                    ? 'Cada um escolhe quanto levar da carteira.'
                    : `Cada um começa com ${formatChips(chosen.big * startingStackBB)} fichas.`}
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
            {!wallet && (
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
            )}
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
            {access === 'link' && (
              <fieldset className={styles.group}>
                <legend className={styles.legend}>Revelar as mãos no fim</legend>
                <div className={styles.segments}>
                  {[false, true].map((r) => (
                    <button
                      key={String(r)}
                      type="button"
                      className={styles.segment}
                      aria-pressed={r === reveal}
                      onClick={() => {
                        edit(() => {
                          setReveal(r)
                        })
                      }}
                    >
                      {r ? 'Sim' : 'Não'}
                    </button>
                  ))}
                </div>
                {reveal && (
                  <p className={layout.note}>
                    Quando a mão acaba, abrem as cartas de todos, inclusive de quem desistiu. Bom
                    para quem está aprendendo. Não dá para mudar depois.
                  </p>
                )}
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
                {mustSignIn ? (
                  <>
                    <p>Para criar uma mesa só para contas, entre com a sua.</p>
                    <SignInButtons size="xl" variant="primary" fullWidth />
                  </>
                ) : (
                  <Button type="submit" size="xl" fullWidth disabled={create.isPending}>
                    Criar mesa
                  </Button>
                )}
              </>
            )}
          </div>
        </form>
      </main>
    </div>
  )
}
