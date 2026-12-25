import { Navigate } from 'react-router'
import type { LeagueResult } from '../../generated/messages'
import { ApiError } from '../../shared/api/client'
import { useConfig, useLeagueResult } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { DataTable } from '../../shared/components/DataTable'
import { Panel } from '../../shared/components/Panel'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TopBar } from '../../shared/components/TopBar'
import { formatWhen } from '../../shared/format'
import { handsWonColumn } from '../../shared/handsWon'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import { handName } from '../table/handName'
import styles from './league.module.css'
import { join, nameOf } from './text'

/** How a match of a league goes, or went. */
export function LeagueResultPage({ code }: { code: string }) {
  const config = useConfig()
  const result = useLeagueResult(code)
  if (config.data && !config.data.leagues) return <Navigate to="/" replace />
  const failure = result.error instanceof ApiError ? result.error.code : undefined
  return (
    <div className="page-root">
      <TopBar active="league" />
      <main className={layout.main}>
        {result.data ? (
          <Result result={result.data} />
        ) : result.isPending ? (
          <p role="status">Carregando o resultado…</p>
        ) : (
          <div className={layout.stack}>
            <h1 className={layout.h1}>Não deu para abrir o resultado</h1>
            <p role="alert">
              {failure === 'league_not_found'
                ? 'Só quem é da liga, ou jogou a partida, pode abrir.'
                : errorText(result.error)}
            </p>
            <div className={styles.buttons}>
              {failure === 'signed_out' && <SignInButtons size="md" variant="primary" />}
              {failure !== 'signed_out' && failure !== 'league_not_found' && (
                <Button
                  variant="secondary"
                  onClick={() => {
                    void result.refetch()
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

function Result({ result }: { result: LeagueResult }) {
  const won = handsWonColumn(result.players)
  const mine = result.players.findIndex((p) => p.isYou)
  const me = result.players[mine]
  const playing = result.status === 'playing'
  const cancelled = result.status === 'cancelled'
  const inGame = playing && me?.position === 0
  const { title, lines } = summary(result)
  return (
    <div className={styles.columns}>
      <div className={styles.wide}>
        <div aria-live="polite" className={styles.titles}>
          <h1 className={layout.h1}>{title}</h1>
          <p className={layout.lead}>
            {result.league}. {formatWhen(result.startsAt)}.
          </p>
          {lines.map((line) => (
            <p key={line}>{line}</p>
          ))}
        </div>
        <div className={styles.buttons}>
          {playing && me && (
            <Button to={`/m/${result.code}${inGame ? '' : '?watch'}`} variant="light">
              {inGame ? 'Voltar para a mesa' : 'Assistir'}
            </Button>
          )}
          <Button to={result.leagueId ? `/league/${result.leagueId}` : '/league'}>
            {result.leagueId ? 'Ver o ranking' : 'Ver minhas ligas'}
          </Button>
        </div>
      </div>
      <Panel title="Classificação" className={styles.aside}>
        <DataTable
          ariaLabel="Classificação"
          columns={[
            { label: 'Lugar' },
            { label: 'Jogador' },
            ...won.columns,
            { label: 'Pontos', align: 'right' },
          ]}
          rows={result.players.map((p) => [
            p.position > 0 ? `${p.position}º` : cancelled ? '–' : 'Em jogo',
            p.isYou ? 'Você' : nameOf(p.nickname),
            ...won.cell(p),
            p.position > 0 && !cancelled ? p.points : '–',
          ])}
          highlightRow={mine}
        />
      </Panel>
    </div>
  )
}

function summary(r: LeagueResult): { title: string; lines: string[] } {
  const me = r.players.find((p) => p.isYou)
  const winner = r.players.find((p) => p.position === 1)
  const lines: string[] = []
  const missing =
    r.absent.length > 0
      ? [`${r.absent.length === 1 ? 'Faltou' : 'Faltaram'}: ${join(r.absent.map(nameOf))}.`]
      : []
  if (r.status === 'cancelled') {
    return {
      title: 'Partida cancelada',
      lines: ['Ela não vale pontos nem conta para a temporada.', ...missing],
    }
  }
  const hand = r.winningHand ? ` com ${handName(r.winningHand)}` : ''
  if (me && me.position > 0) {
    lines.push(`${me.points === 1 ? '1 ponto' : `${me.points} pontos`} no ranking.`)
  }
  if (winner && !winner.isYou) lines.push(`${nameOf(winner.nickname)} venceu a final${hand}.`)
  if (winner?.isYou) lines.push(`A última mão foi sua${hand}.`)
  if (r.status === 'playing' && me?.position !== 0) lines.push('A partida continua.')
  lines.push(...missing)
  if (!me) return { title: r.status === 'playing' ? 'Partida em andamento' : 'Resultado', lines }
  if (me.position === 0) return { title: 'Você ainda está no jogo', lines }
  if (me.position === 1) return { title: 'Você venceu!', lines }
  const tied = r.players.some((p) => p.position === me.position && !p.isYou)
  return { title: `Você ${tied ? 'empatou' : 'ficou'} em ${me.position}º`, lines }
}
