import { useState, type SubmitEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { useConfig } from '../../shared/api/queries'
import { Brand } from '../../shared/components/Brand'
import { Button } from '../../shared/components/Button'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { codeFromInvite } from '../../shared/format'
import { LoginNotice } from '../account/LoginNotice'
import { HeroTable } from '../landing/HeroTable'
import { LandingFooter, LandingSections } from '../landing/LandingSections'
import styles from '../landing/landing.module.css'
import { OpenTables } from './components/OpenTables'

/**
 * Home: the landing page (design/screens/landing.md) and, when public tables
 * are on, the open ones (design/screens/home.md).
 */
export function HomePage() {
  const navigate = useNavigate()
  const config = useConfig().data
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
      <div className={styles.page}>
        {config?.accounts || config?.sitAndGo || config?.leagues ? <TopBar /> : <PlainTop />}
        <main>
          <div className={styles.wrap}>
            <LoginNotice />
          </div>
          <section aria-labelledby="opening" className={[styles.wrap, styles.opening].join(' ')}>
            <div className={styles.pitch}>
              <h1 id="opening" className={styles.h1}>
                Poker com os amigos, sem valer dinheiro
              </h1>
              <p className={styles.lead}>
                Crie a mesa, mande o link no grupo e cada um entra só com um apelido.
              </p>
              <Button to="/new" size="xl" fullWidth>
                Criar mesa
              </Button>
              <form className={styles.invite} onSubmit={join} noValidate>
                <TextInput
                  label="Recebeu um convite?"
                  placeholder="Cole o link ou o código"
                  autoComplete="off"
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
            </div>
            <div className={styles.heroTable}>
              <HeroTable />
            </div>
          </section>
          {config?.publicTables && (
            <div className={[styles.wrap, styles.openTables].join(' ')}>
              <OpenTables />
            </div>
          )}
          <LandingSections />
        </main>
        <LandingFooter />
      </div>
    </div>
  )
}

/** The top while there are no tabs and no account to show. */
function PlainTop() {
  return (
    <header className={[styles.wrap, styles.top].join(' ')}>
      <Link to="/" className={styles.brand}>
        <Brand className={styles.logo} />
      </Link>
      <Button to="/new" size="sm" variant="secondary">
        Criar mesa
      </Button>
    </header>
  )
}
