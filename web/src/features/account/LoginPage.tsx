import { useState, type SubmitEvent } from 'react'
import { Link, Navigate } from 'react-router'
import { usePasswordLogin } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { GoogleButton } from '../../shared/components/GoogleButton'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { PasswordInput } from '../../shared/components/PasswordInput'
import { TextInput } from '../../shared/components/TextInput'
import { withReturnTo } from '../../shared/returnTo'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import { AccountPage } from './components/AccountPage'
import styles from './account.module.css'
import { useWayIn } from './useWayIn'

/** Signing in, with email and password or with Google (spec 007). */
export function LoginPage() {
  const { returnTo, leaveTo, loading, googleLogin, byCode } = useWayIn()
  const login = usePasswordLogin()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  if (leaveTo !== null) return <Navigate to={leaveTo} replace />
  if (loading) return <LoadingPage />

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    login.mutate({ email, password })
  }

  return (
    <AccountPage title="Entrar na sua conta" withIcon>
      <form className={layout.stack} onSubmit={submit} noValidate>
        <TextInput
          label="E-mail"
          type="email"
          size="lg"
          autoComplete="username"
          value={email}
          onChange={(e) => {
            setEmail(e.target.value)
            login.reset()
          }}
        />
        <PasswordInput
          label="Senha"
          size="lg"
          autoComplete="current-password"
          value={password}
          onChange={(e) => {
            setPassword(e.target.value)
            login.reset()
          }}
        />
        {login.isError && (
          <p role="alert" className={styles.problem}>
            {errorText(login.error)}
          </p>
        )}
        <Button
          type="submit"
          size="xl"
          fullWidth
          disabled={login.isPending || email.trim() === '' || password === ''}
        >
          Entrar
        </Button>
      </form>
      {byCode && (
        <p>
          <Link to={withReturnTo('/forgot-password', returnTo)}>Esqueci minha senha</Link>
        </p>
      )}
      <p>
        Ainda não tem conta? <Link to={withReturnTo('/register', returnTo)}>Criar conta</Link>
      </p>
      {googleLogin && (
        <GoogleButton size="md" fullWidth returnTo={returnTo}>
          Entrar com Google
        </GoogleButton>
      )}
      <p className={layout.note}>
        Veja <Link to="/privacy">o que fica guardado</Link>.
      </p>
    </AccountPage>
  )
}
