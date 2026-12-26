import { Navigate } from 'react-router'
import type { SitAndGoResult } from '../../generated/messages'
import { ApiError } from '../../shared/api/client'
import { useConfig, useSitAndGoResult } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { DataTable } from '../../shared/components/DataTable'
import { Panel } from '../../shared/components/Panel'
import { SignInButtons } from '../../shared/components/SignInButtons'
import { TopBar } from '../../shared/components/TopBar'
import { formatChips } from '../../shared/format'
import { handsWonColumn } from '../../shared/handsWon'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import { Podium } from './components/Podium'
import { playerName, resultSummary } from './resultText'
import styles from './sitgo.module.css'

/** How a Sit & Go ended, for who played it (design/screens/sit-and-go-result.md). */
export function SitAndGoResultPage({ code }: { code: string }) {
  const config = useConfig()
  const result = useSitAndGoResult(code)
  if (config.data && !config.data.sitAndGo) return <Navigate to="/" replace />
  const failure = result.error instanceof ApiError ? result.error.code : undefined
  return (
    <div className="page-root">
      <TopBar active="sitAndGo" />
      <main className={layout.main}>
        {result.data ? (
          <Result result={result.data} />
        ) : result.isPending ? (
          <p role="status">Carregando o resultado…</p>
        ) : (
          <div className={layout.stack}>
            <h1 className={layout.h1}>Não deu para abrir o resultado</h1>
            <p role="alert">{errorText(result.error)}</p>
            <div className={styles.buttons}>
              {failure === 'signed_out' && <SignInButtons size="md" variant="primary" />}
              {failure !== 'signed_out' && failure !== 'result_not_found' && (
                <Button
                  variant="secondary"
                  onClick={() => {
                    void result.refetch()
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

function Result({ result }: { result: SitAndGoResult }) {
  const { title, lines } = resultSummary(result)
  const won = handsWonColumn(result.players)
  const mine = result.players.findIndex((p) => p.isYou)
  const playing = result.status === 'playing'
  const inGame = playing && result.players[mine]?.position === 0
  const cancelled = result.status === 'cancelled'
  return (
    <div className={styles.columns}>
      <div className={[layout.stack, styles.offers].join(' ')}>
        <div aria-live="polite">
          <h1 className={layout.h1}>{title}</h1>
          {lines.map((line) => (
            <p key={line} className={layout.lead}>
              {line}
            </p>
          ))}
        </div>
        {!cancelled && <Podium result={result} />}
        <div className={styles.buttons}>
          {playing && (
            <Button to={`/m/${result.code}${inGame ? '' : '?watch'}`} variant="light">
              {inGame ? 'Voltar para a mesa' : 'Assistir'}
            </Button>
          )}
          {!inGame && <Button to="/sit-and-go">Jogar outro</Button>}
          <Button to="/" variant="secondary">
            Voltar às mesas
          </Button>
        </div>
        <p className={layout.note}>Fichas são fictícias e não valem dinheiro.</p>
      </div>
      <Panel title="Classificação" className={styles.blinds}>
        <DataTable
          ariaLabel="Classificação"
          columns={[
            { label: 'Lugar' },
            { label: 'Jogador' },
            ...won.columns,
            { label: cancelled ? 'Recebeu' : 'Prêmio', align: 'right' },
          ]}
          rows={result.players.map((p) => [
            p.position > 0 ? `${p.position}º` : cancelled ? '–' : 'Em jogo',
            p.isYou ? 'Você' : playerName(p),
            ...won.cell(p),
            p.prize + p.refund > 0 ? formatChips(p.prize + p.refund) : '–',
          ])}
          highlightRow={mine}
        />
      </Panel>
    </div>
  )
}
