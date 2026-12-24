import { useState, type SubmitEvent } from 'react'
import { Link, Navigate } from 'react-router'
import { ApiError } from '../../shared/api/client'
import { useEmailSignup } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { GoogleButton } from '../../shared/components/GoogleButton'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { PasswordInput } from '../../shared/components/PasswordInput'
import { TextInput } from '../../shared/components/TextInput'
import { withReturnTo } from '../../shared/returnTo'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import { AccountPage } from './components/AccountPage'
import { CodeForm } from './components/CodeForm'
import styles from './account.module.css'
import { useWayIn } from './useWayIn'

/**
 * A new account by email: address and password, then the code. The nickname
 * comes in SignupPage, as with Google. For an email that already has an
 * account, the right code opens it instead (spec 007, RF-018).
 */
export function RegisterPage() {
  const { returnTo, leaveTo, loading, googleLogin, byCode, step, receivedAt } = useWayIn()
  const signup = useEmailSignup()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  if (leaveTo !== null) return <Navigate to={leaveTo} replace />
  if (loading) return <LoadingPage />
  if (step?.confirmed) return <Navigate to={withReturnTo('/signup', returnTo)} replace />
  if (step?.purpose === 'signup') {
    return (
      <AccountPage title="Confirme seu e-mail">
        <CodeForm
          step={step}
          receivedAt={receivedAt}
          submitText="Confirmar"
          cancelText="Usar outro e-mail"
        />
      </AccountPage>
    )
  }

  const code = signup.error instanceof ApiError ? signup.error.code : ''
  const text = signup.isError ? errorText(signup.error) : undefined
  const onEmail = code === 'invalid_email' || code === 'email_in_use'
  const onPassword = code === 'invalid_password' || code === 'common_password'

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    signup.mutate({ email, password })
  }

  return (
    <AccountPage title="Criar conta">
      <p className={layout.lead}>Com uma conta, suas fichas ficam guardadas entre as visitas.</p>
      <form className={layout.stack} onSubmit={submit} noValidate>
        <TextInput
          label="E-mail"
          type="email"
          size="lg"
          autoComplete="username"
          value={email}
          error={onEmail ? text : undefined}
          onChange={(e) => {
            setEmail(e.target.value)
            signup.reset()
          }}
        />
        <PasswordInput
          label="Senha"
          size="lg"
          autoComplete="new-password"
          value={password}
          error={onPassword ? text : undefined}
          onChange={(e) => {
            setPassword(e.target.value)
            signup.reset()
          }}
        />
        <p className={layout.note}>
          Pelo menos 8 caracteres. Uma frase curta funciona bem.
          {!byCode && ' Guarde bem: por enquanto, não dá para recuperar a senha.'}
        </p>
        {signup.isError && !onEmail && !onPassword && (
          <p role="alert" className={styles.problem}>
            {text}
          </p>
        )}
        <Button
          type="submit"
          size="xl"
          fullWidth
          disabled={signup.isPending || email.trim() === '' || password === ''}
        >
          {byCode ? 'Receber o código' : 'Continuar'}
        </Button>
      </form>
      <p>
        Já tem conta? <Link to={withReturnTo('/login', returnTo)}>Entrar</Link>
      </p>
      {googleLogin && (
        <GoogleButton size="md" fullWidth returnTo={returnTo}>
          Entrar com Google
        </GoogleButton>
      )}
      <p className={layout.note}>
        A conta só é criada depois {byCode && 'do código e '}do apelido. Veja{' '}
        <Link to="/privacy">o que fica guardado</Link>.
      </p>
    </AccountPage>
  )
}
