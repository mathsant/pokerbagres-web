import { Navigate, useNavigate } from 'react-router'
import { ApiError } from '../../shared/api/client'
import { useConfig, useJoinLeague, useLeagueInvite, useMe } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TopBar } from '../../shared/components/TopBar'
import { LoginNotice } from '../account/LoginNotice'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import styles from './league.module.css'

/** What opens from the link of a league. */
export function LeagueInvitePage({ code }: { code: string }) {
  const config = useConfig()
  const invite = useLeagueInvite(code)
  const me = useMe()
  const join = useJoinLeague()
  const navigate = useNavigate()
  if (config.data && !config.data.leagues) return <Navigate to="/" replace />
  if (invite.data?.leagueId) return <Navigate to={`/league/${invite.data.leagueId}`} replace />

  const gone = invite.error instanceof ApiError && invite.error.code === 'league_invite_not_found'
  return (
    <div className="page-root">
      <TopBar active="league" />
      <main className={layout.main}>
        <LoginNotice />
        {invite.data ? (
          <div className={layout.stack}>
            <h1 className={layout.h1}>{invite.data.name}</h1>
            <p className={layout.lead}>
              Você foi convidado para esta liga, que tem{' '}
              {invite.data.members === 1 ? '1 membro' : `${invite.data.members} membros`}. As
              partidas não gastam fichas da carteira.
            </p>
            {join.isError && <p role="alert">{errorText(join.error)}</p>}
            <div className={styles.buttons}>
              {me.data?.account === null ? (
                <SignInButtons size="md" variant="primary" />
              ) : (
                <Button
                  size="md"
                  disabled={!me.data || join.isPending}
                  onClick={() => {
                    join.mutate(code, {
                      onSuccess: ({ id }) => void navigate(`/league/${id}`, { replace: true }),
                    })
                  }}
                >
                  Entrar na liga
                </Button>
              )}
            </div>
          </div>
        ) : invite.isPending ? (
          <p role="status">Carregando o convite…</p>
        ) : (
          <div className={layout.stack}>
            <h1 className={layout.h1}>Não deu para abrir o convite</h1>
            <p role="alert">{errorText(invite.error)}</p>
            <div className={styles.buttons}>
              {!gone && (
                <Button
                  variant="secondary"
                  onClick={() => {
                    void invite.refetch()
                  }}
                >
                  Tentar de novo
                </Button>
              )}
              <Button variant="secondary" to="/">
                Voltar às mesas
              </Button>
            </div>
          </div>
        )}
      </main>
    </div>
  )
}
