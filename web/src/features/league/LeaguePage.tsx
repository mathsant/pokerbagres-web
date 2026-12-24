import { useState } from 'react'
import { Link, Navigate, useNavigate } from 'react-router'
import type { League } from '../../generated/messages'
import { ApiError, api } from '../../shared/api/client'
import { useConfig, useLeague, useLeagueAction, useMe } from '../../shared/api/queries'
import { copyText } from '../../shared/clipboard'
import { Button } from '../../shared/components/Button'
import { DataTable } from '../../shared/components/DataTable'
import { Panel } from '../../shared/components/Panel'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TopBar } from '../../shared/components/TopBar'
import { formatDay, formatWhen } from '../../shared/format'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import { ConfirmDialog, type Question } from './components/ConfirmDialog'
import { MatchPanel } from './components/MatchPanel'
import { Members } from './components/Members'
import { NewSeason, Organize } from './components/Organize'
import styles from './league.module.css'
import { join, nameOf } from './text'

/** A league, for its members (design/screens/league.md). */
export function LeaguePage({ id }: { id: number }) {
  const config = useConfig()
  const league = useLeague(id)
  if (config.data && !config.data.leagues) return <Navigate to="/" replace />
  const code = league.error instanceof ApiError ? league.error.code : undefined
  // Signed out or removed meanwhile: what was on screen is no longer theirs.
  const refused = code === 'signed_out' || code === 'league_not_found'
  return (
    <div className="page-root">
      <TopBar active="league" />
      <main className={layout.main}>
        {league.data && !refused ? (
          <Content league={league.data} />
        ) : league.isPending ? (
          <p role="status">Carregando a liga…</p>
        ) : (
          <div className={layout.stack}>
            <h1 className={layout.h1}>Não deu para abrir a liga</h1>
            <p role="alert">{errorText(league.error)}</p>
            <div className={styles.buttons}>
              {code === 'signed_out' && <SignInButtons size="md" variant="primary" />}
              {!refused && (
                <Button
                  variant="secondary"
                  onClick={() => {
                    void league.refetch()
                  }}
                >
                  Tentar de novo
                </Button>
              )}
              <Button variant="secondary" to="/league">
                Ver minhas ligas
              </Button>
            </div>
          </div>
        )}
      </main>
    </div>
  )
}

function Content({ league }: { league: League }) {
  const { id } = league
  const action = useLeagueAction()
  const navigate = useNavigate()
  const playing = useMe().data
  const myCode = playing?.account ? playing.leagueMatch?.code : undefined
  const [question, setQuestion] = useState<Question | null>(null)
  const run = (change: () => Promise<unknown>, done?: () => void) => {
    action.mutate(change, { onSuccess: () => done?.() })
  }
  const [next, ...later] = league.matches
  const panel = (m: League['matches'][number], title: string) => (
    <MatchPanel
      key={m.id}
      title={title}
      match={m}
      myCode={myCode}
      busy={action.isPending}
      onGoing={(going) => {
        run(() => api.confirmMatch(id, m.id, going))
      }}
      onCancel={
        league.isOrganizer
          ? () => {
              setQuestion({
                title: 'Desmarcar a partida?',
                text: `${formatWhen(m.startsAt)}. As confirmações se perdem.`,
                yes: 'Desmarcar',
                run: () => {
                  run(() => api.cancelMatch(id, m.id))
                },
              })
            }
          : undefined
      }
    />
  )
  return (
    <>
      <div className={styles.head}>
        <div className={styles.titles}>
          <h1 className={layout.h1}>{league.name}</h1>
          <p className={layout.lead}>
            Temporada {league.season}, com {league.played} de {league.seasonMatches}{' '}
            {league.seasonMatches === 1 ? 'partida jogada' : 'partidas jogadas'}.
          </p>
        </div>
        <Invite code={league.inviteCode} />
      </div>
      {action.isError && (
        <p role="alert" className={styles.alert}>
          {errorText(action.error)}
        </p>
      )}
      <div className={styles.columns}>
        <div className={styles.wide}>
          <Panel>
            <DataTable
              ariaLabel="Ranking da temporada"
              columns={[
                { label: 'Lugar', hideLabel: true },
                { label: 'Jogador' },
                { label: 'Vitórias', align: 'center' },
                { label: 'Últimas', align: 'center' },
                { label: 'Pontos', align: 'right' },
              ]}
              rows={league.ranking.map((r) => [
                r.position,
                <strong key="name" className={styles.player}>
                  {r.isYou ? 'Você' : nameOf(r.nickname)}
                </strong>,
                r.wins,
                r.last.map((p) => `${p}º`).join(' ') || '–',
                r.points,
              ])}
              highlightRow={league.ranking.findIndex((r) => r.isYou)}
            />
            <p className={layout.note}>
              Cada adversário que termina atrás de você vale 1 ponto.
              {league.winBonus > 0 && ` Vencer vale ${league.winBonus} a mais.`}
            </p>
          </Panel>
        </div>
        <aside className={styles.aside}>
          {league.isOver ? (
            <Panel tone="felt" title="Temporada encerrada">
              <p className={styles.when}>
                {league.champions.length === 0
                  ? 'Nenhuma partida foi jogada.'
                  : `${league.champions.length > 1 ? 'Campeões' : 'Campeão'}: ${join(league.champions.map(nameOf))}`}
              </p>
              {league.isOrganizer ? (
                <NewSeason
                  busy={action.isPending}
                  onStart={(matches) => {
                    run(() => api.startSeason(id, matches))
                  }}
                />
              ) : (
                <p>Quem organiza a liga pode começar outra.</p>
              )}
            </Panel>
          ) : next ? (
            panel(next, 'Próxima partida')
          ) : (
            <Panel tone="felt" title="Próxima partida">
              <p>
                Nenhuma partida marcada.
                {!league.isOrganizer && ' Quem organiza a liga marca a próxima.'}
              </p>
            </Panel>
          )}
          {league.missedAt && (
            <p className={layout.note}>
              A partida de {formatDay(league.missedAt)} não aconteceu: menos de 2 pessoas vieram.
              Ela não conta para a temporada.
            </p>
          )}
          {later.map((m) => panel(m, 'Depois'))}
          {league.isOrganizer && !league.isOver && (
            <Organize
              league={league}
              busy={action.isPending}
              onSchedule={(at, done) => {
                run(() => api.scheduleMatch(id, at), done)
              }}
              onEndSeason={() => {
                setQuestion({
                  title: 'Encerrar a temporada?',
                  text: 'O ranking de agora vira o final, e as partidas marcadas são desmarcadas.',
                  yes: 'Encerrar',
                  run: () => {
                    run(() => api.endSeason(id))
                  },
                })
              }}
              onChangeInvite={() => {
                setQuestion({
                  title: 'Trocar o link de convite?',
                  text: 'O link antigo deixa de valer. Quem já está na liga continua.',
                  yes: 'Trocar',
                  run: () => {
                    run(() => api.changeInvite(id))
                  },
                })
              }}
            />
          )}
          {league.winners.length > 0 && (
            <section>
              <h2 className={styles.h2}>Vencedores</h2>
              <ul className={styles.rows}>
                {league.winners.map((w) => (
                  <li key={w.code}>
                    <Link to={`/league/result/${w.code}`}>{formatDay(w.playedAt)}</Link>
                    <strong>{nameOf(w.nickname)}</strong>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </aside>
        <div className={styles.rest}>
          {league.pastSeasons.length > 0 && (
            <section>
              <h2 className={styles.h2}>Temporadas anteriores</h2>
              <ul className={styles.rows}>
                {league.pastSeasons.map((s) => (
                  <li key={s.number}>
                    <span className={layout.note}>Temporada {s.number}</span>
                    <strong>{join(s.champions.map(nameOf)) || 'Sem campeão'}</strong>
                  </li>
                ))}
              </ul>
            </section>
          )}
          <Members
            league={league}
            busy={action.isPending}
            onRemove={(m) => {
              setQuestion(
                m.isYou
                  ? {
                      title: 'Sair da liga?',
                      text: 'Seus pontos continuam no ranking. Para voltar, será preciso um convite.',
                      yes: 'Sair da liga',
                      run: () => {
                        run(
                          () => api.removeMember(id, m.id),
                          () => void navigate('/league'),
                        )
                      },
                    }
                  : {
                      title: `Remover ${m.nickname}?`,
                      text: 'Os pontos continuam no ranking. O link de convite muda, e o antigo deixa de valer.',
                      yes: 'Remover',
                      run: () => {
                        run(() => api.removeMember(id, m.id))
                      },
                    },
              )
            }}
          />
        </div>
      </div>
      {question && (
        <ConfirmDialog
          question={question}
          onClose={() => {
            setQuestion(null)
          }}
        />
      )}
    </>
  )
}

/** Copies the link; shows it when the browser refuses. */
function Invite({ code }: { code: string }) {
  const [copied, setCopied] = useState<{ code: string; ok: boolean } | null>(null)
  const url = `${window.location.origin}/league/invite/${code}`
  // Another link came: the notice was about the old one.
  const notice = copied?.code === code ? copied : null
  return (
    <div className={styles.invite}>
      <Button
        variant="secondary"
        size="md"
        onClick={() => {
          void copyText(url).then((ok) => {
            setCopied({ code, ok })
          })
        }}
      >
        Convidar para a liga
      </Button>
      <p role="status" className={layout.note}>
        {notice && (notice.ok ? 'Link copiado. Mande para seus amigos.' : `Copie o link: ${url}`)}
      </p>
    </div>
  )
}
