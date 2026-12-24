import { useState } from 'react'
import { Link, Navigate, useNavigate } from 'react-router'
import { useConfig, useCreateLeague, useLeagues, useMe } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { Panel } from '../../shared/components/Panel'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { formatWhen } from '../../shared/format'
import { LoginNotice } from '../account/LoginNotice'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import styles from './league.module.css'

/** The leagues of the person, and the way to create one. */
export function LeaguesPage() {
  const config = useConfig()
  const me = useMe()
  const list = useLeagues()
  if (config.data && !config.data.leagues) return <Navigate to="/" replace />

  const failed = config.isError
    ? config
    : me.isError
      ? me
      : list.isError && !list.data
        ? list
        : null
  return (
    <div className="page-root">
      <TopBar active="league" />
      <main className={layout.main}>
        <LoginNotice />
        <div className={styles.intro}>
          <h1 className={layout.h1}>Ligas</h1>
          <p className={layout.lead}>
            Um campeonato entre amigos: partidas marcadas e um ranking por temporada.
          </p>
        </div>
        {me.data?.account === null ? (
          <div className={layout.stack}>
            <p>Para criar uma liga ou entrar em uma, use sua conta.</p>
            <div className={styles.buttons}>
              <SignInButtons size="md" variant="primary" />
            </div>
          </div>
        ) : failed ? (
          <div className={layout.stack}>
            <p role="alert">{errorText(failed.error)}</p>
            <div>
              <Button
                variant="secondary"
                onClick={() => {
                  void failed.refetch()
                }}
              >
                Tentar de novo
              </Button>
            </div>
          </div>
        ) : !list.data ? (
          <p role="status">Carregando suas ligas…</p>
        ) : (
          <div className={styles.columns}>
            <div className={styles.wide}>
              {list.data.leagues.length === 0 ? (
                <p>
                  Você ainda não está em nenhuma liga. Crie a sua ou abra o convite de quem já tem
                  uma.
                </p>
              ) : (
                <ul className={styles.leagues} aria-label="Suas ligas">
                  {list.data.leagues.map((l) => (
                    <li key={l.id}>
                      <Link to={`/league/${l.id}`} className={styles.leagueName}>
                        {l.name}
                      </Link>
                      <span className={layout.note}>
                        {l.members === 1 ? '1 membro' : `${l.members} membros`}.{' '}
                        {l.nextMatchAt
                          ? `Próxima partida: ${formatWhen(l.nextMatchAt)}.`
                          : 'Nenhuma partida marcada.'}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
            <CreateLeague />
          </div>
        )}
      </main>
    </div>
  )
}

function CreateLeague() {
  const create = useCreateLeague()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [matches, setMatches] = useState('8')
  return (
    <Panel title="Criar liga" className={styles.aside}>
      <form
        className={styles.form}
        onSubmit={(e) => {
          e.preventDefault()
          create.mutate(
            { name, matches: Number(matches) },
            { onSuccess: ({ id }) => void navigate(`/league/${id}`) },
          )
        }}
      >
        <TextInput
          label="Nome da liga"
          value={name}
          maxLength={24}
          required
          onChange={(e) => {
            setName(e.target.value)
          }}
        />
        <MatchCount value={matches} onChange={setMatches} />
        {create.isError && <p role="alert">{errorText(create.error)}</p>}
        <Button type="submit" size="md" disabled={create.isPending}>
          Criar liga
        </Button>
      </form>
    </Panel>
  )
}

/** How many matches a season has. */
export function MatchCount(props: { value: string; onChange: (value: string) => void }) {
  return (
    <TextInput
      label="Partidas na temporada"
      type="number"
      inputMode="numeric"
      min={1}
      max={30}
      required
      value={props.value}
      onChange={(e) => {
        props.onChange(e.target.value)
      }}
    />
  )
}
