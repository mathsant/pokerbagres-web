import { useState, type SubmitEvent } from 'react'
import { Link, Navigate } from 'react-router'
import { useEmailReset } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { TextInput } from '../../shared/components/TextInput'
import { withReturnTo } from '../../shared/returnTo'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import { AccountPage } from './components/AccountPage'
import { CodeForm } from './components/CodeForm'
import { useWayIn } from './useWayIn'

/** A new password, with a code sent to the email of the account (RF-020). */
export function ForgotPasswordPage() {
  const { returnTo, leaveTo, loading, byCode, step, receivedAt } = useWayIn()
  const reset = useEmailReset()
  const [email, setEmail] = useState('')

  if (leaveTo !== null) return <Navigate to={leaveTo} replace />
  if (loading) return <LoadingPage />
  if (!byCode) return <Navigate to={withReturnTo('/login', returnTo)} replace />
  if (step?.purpose === 'reset_password') {
    return (
      <AccountPage title="Escolha uma nova senha">
        <CodeForm
          step={step}
          receivedAt={receivedAt}
          submitText="Trocar a senha e entrar"
          cancelText="Usar outro e-mail"
        />
      </AccountPage>
    )
  }

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    reset.mutate({ email })
  }

  return (
    <AccountPage title="Esqueci minha senha">
      <p className={layout.lead}>Diga o e-mail da conta, e enviamos um código para trocá-la.</p>
      <form className={layout.stack} onSubmit={submit} noValidate>
        <TextInput
          label="E-mail"
          type="email"
          size="lg"
          autoComplete="username"
          value={email}
          error={reset.isError ? errorText(reset.error) : undefined}
          onChange={(e) => {
            setEmail(e.target.value)
            reset.reset()
          }}
        />
        <Button type="submit" size="xl" fullWidth disabled={reset.isPending || email.trim() === ''}>
          Receber o código
        </Button>
      </form>
      <p>
        <Link to={withReturnTo('/login', returnTo)}>Voltar para a entrada</Link>
      </p>
    </AccountPage>
  )
}
