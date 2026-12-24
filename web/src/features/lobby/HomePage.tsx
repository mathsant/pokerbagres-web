import { useState, type SubmitEvent } from 'react'
import { useNavigate } from 'react-router'
import { useConfig } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { MiniTable, type MiniSeat } from '../../shared/components/MiniTable'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { avatarColor } from '../../shared/components/avatar'
import { codeFromInvite } from '../../shared/format'
import { LoginNotice } from '../account/LoginNotice'
import { AdultNotice } from './components/AdultNotice'
import { OpenTables } from './components/OpenTables'
import layout from './lobby.module.css'
import styles from './HomePage.module.css'

// Decorative table of the opening, as in the design.
const SAMPLE: (MiniSeat | null)[] = [
  { initial: 'M', color: 'var(--color-avatar-me)' },
  { initial: 'R', color: avatarColor(0) },
  { initial: 'B', color: avatarColor(1) },
  null,
  { initial: 'D', color: avatarColor(3) },
  { initial: 'L', color: avatarColor(4) },
]

/** Home: the opening and, when public tables are on, the open ones (design/screens/home.md). */
export function HomePage() {
  const navigate = useNavigate()
  const config = useConfig()
  const [invite, setInvite] = useState('')
  const [error, setError] = useState<string>()

  function join(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    const code = codeFromInvite(invite)
    if (!code) {
      setError('Não reconhecemos esse link ou código.')
      return
    }
    void navigate(`/m/${code}`)
  }

  return (
    <div className="page-root">
      <TopBar />
      <main className={layout.main}>
        <LoginNotice />
        <div className={layout.columns}>
          <div className={layout.stack}>
            <h1 className={layout.h1}>Poker com os amigos, sem valer dinheiro</h1>
            <p className={layout.lead}>
              Crie a mesa, mande o link no grupo e cada um entra só com um apelido.
            </p>
            <div>
              <Button to="/new" size="xl">
                Criar mesa
              </Button>
            </div>
            <form className={styles.invite} onSubmit={join} noValidate>
              <TextInput
                label="Recebeu um convite?"
                placeholder="Cole o link ou o código"
                value={invite}
                error={error}
                onChange={(e) => {
                  setInvite(e.target.value)
                  setError(undefined)
                }}
                className={styles.inviteField}
              />
              <Button type="submit" variant="light" size="md" className={styles.inviteButton}>
                Entrar
              </Button>
            </form>
            <AdultNotice />
          </div>
          <MiniTable seats={SAMPLE} piles={[675, 3375]} />
        </div>
        {config.data?.publicTables && <OpenTables />}
      </main>
    </div>
  )
}
