import { useEffect, useState, type SubmitEvent } from 'react'
import type { EmailStep } from '../../../generated/messages'
import { ApiError } from '../../../shared/api/client'
import { useCancelEmail, useConfirmCode, useResendCode } from '../../../shared/api/queries'
import { Button } from '../../../shared/components/Button'
import { PasswordInput } from '../../../shared/components/PasswordInput'
import { TextInput } from '../../../shared/components/TextInput'
import { errorText } from '../../lobby/errors'
import layout from '../../lobby/lobby.module.css'
import styles from '../account.module.css'

const PASSWORD_ERRORS = ['invalid_password', 'common_password']

interface Props {
  step: EmailStep
  /** Date.now() when `step` came. */
  receivedAt: number
  submitText: string
  /** What leaving says: another email, or giving up. */
  cancelText: string
}

/**
 * The code sent by email and, when it is for a password, the new one. What
 * comes next is up to the page, which watches who is signed in and the step.
 */
export function CodeForm({ step, receivedAt, submitText, cancelText }: Props) {
  const confirm = useConfirmCode()
  const resend = useResendCode()
  const cancel = useCancelEmail()
  const [code, setCode] = useState('')
  const [password, setPassword] = useState('')
  const wait = useSecondsLeft(step.resendInMs, receivedAt)
  const withPassword = step.purpose !== 'signup'

  const failure = confirm.error instanceof ApiError ? confirm.error.code : ''
  const text = confirm.isError ? errorText(confirm.error) : undefined
  const onPassword = PASSWORD_ERRORS.includes(failure)

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    resend.reset()
    confirm.mutate(withPassword ? { code, password } : { code })
  }

  return (
    <form className={layout.stack} onSubmit={submit} noValidate>
      <p className={styles.sent}>
        {step.purpose === 'reset_password' ? (
          <>
            Se houver uma conta com <strong>{step.email}</strong>, enviamos um código para lá.
          </>
        ) : (
          <>
            Enviamos um código para <strong>{step.email}</strong>.
          </>
        )}{' '}
        Ele tem 6 números. Se não chegar, confira o spam.
      </p>
      <TextInput
        label="Código"
        size="lg"
        inputMode="numeric"
        autoComplete="one-time-code"
        maxLength={12}
        value={code}
        error={onPassword ? undefined : text}
        onChange={(e) => {
          setCode(e.target.value.replace(/\D/g, '').slice(0, 6))
          confirm.reset()
        }}
      />
      {withPassword && (
        <PasswordInput
          label="Nova senha"
          size="lg"
          autoComplete="new-password"
          value={password}
          error={onPassword ? text : undefined}
          onChange={(e) => {
            setPassword(e.target.value)
            confirm.reset()
          }}
        />
      )}
      <Button
        type="submit"
        size="xl"
        fullWidth
        disabled={confirm.isPending || code.length < 6 || (withPassword && password === '')}
      >
        {submitText}
      </Button>
      {resend.isError && (
        <p role="alert" className={styles.problem}>
          {errorText(resend.error)}
        </p>
      )}
      {resend.isSuccess && <p role="status">Enviamos outro código. O anterior não vale mais.</p>}
      <div className={styles.choices}>
        <Button
          variant="secondary"
          size="md"
          disabled={wait > 0 || resend.isPending}
          onClick={() => {
            setCode('')
            confirm.reset()
            resend.mutate()
          }}
        >
          {wait > 0 ? `Enviar outro código em ${wait}s` : 'Enviar outro código'}
        </Button>
        <Button
          variant="secondary"
          size="md"
          disabled={cancel.isPending}
          onClick={() => {
            cancel.mutate()
          }}
        >
          {cancelText}
        </Button>
      </div>
      {cancel.isError && (
        <p role="alert" className={styles.problem}>
          {errorText(cancel.error)}
        </p>
      )}
    </form>
  )
}

/** Seconds until `ms` after `since` have passed, counting down. */
function useSecondsLeft(ms: number, since: number): number {
  const [now, setNow] = useState(() => Date.now())
  const left = Math.ceil((ms - Math.max(0, now - since)) / 1000)
  const waiting = left > 0
  useEffect(() => {
    if (!waiting) return
    const id = setInterval(() => {
      setNow(Date.now())
    }, 1000)
    return () => {
      clearInterval(id)
    }
  }, [waiting, since])
  return Math.max(0, left)
}
