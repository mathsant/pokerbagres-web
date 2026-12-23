import { useState, type SubmitEvent } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { ApiError } from '../../shared/api/client'
import { useConfig, useCreateAccount, useMe } from '../../shared/api/queries'
import { Button } from '../../shared/components/Button'
import { GoogleButton } from '../../shared/components/GoogleButton'
import { LoadingPage } from '../../shared/components/LoadingPage'
import { TextInput } from '../../shared/components/TextInput'
import { TopBar } from '../../shared/components/TopBar'
import { errorText } from '../lobby/errors'
import layout from '../lobby/lobby.module.css'
import styles from './account.module.css'

const MAX_NICKNAME = 12
const FIELD_ERRORS = ['invalid_nickname', 'blocked_nickname', 'nickname_in_use']

/** Only pages of the app: an address from a link must not lead anywhere else. */
function safeReturnTo(path: string | null): string {
  return path && /^\/(new|wallet|m\/[0-9A-Za-z-]+)?$/.test(path) ? path : '/'
}

/** First time with Google: the account exists only after this (RF-005). */
export function SignupPage() {
  const [params] = useSearchParams()
  const config = useConfig()
  const me = useMe()
  const create = useCreateAccount()
  const [nickname, setNickname] = useState('')
  const returnTo = safeReturnTo(params.get('returnTo'))

  if (config.isPending) return <LoadingPage />
  if (config.data?.accounts === false) return <Navigate to="/" replace />
  if (me.data?.account) return <Navigate to={returnTo} replace />

  const code = create.error instanceof ApiError ? create.error.code : ''
  const fieldError = FIELD_ERRORS.includes(code) ? errorText(create.error) : undefined

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    create.mutate(nickname)
  }

  return (
    <div className="page-root">
      <TopBar active="none" />
      <main className={layout.main}>
        <form className={[layout.stack, styles.form].join(' ')} onSubmit={submit} noValidate>
          <h1 className={layout.h1}>Escolha seu apelido</h1>
          <p className={layout.lead}>
            É assim que os outros veem você. Seu nome e sua foto do Google não aparecem nem ficam
            guardados.
          </p>
          <TextInput
            label="Apelido da conta"
            placeholder="Seu apelido"
            size="lg"
            maxLength={MAX_NICKNAME}
            value={nickname}
            error={fieldError}
            autoComplete="nickname"
            onChange={(e) => {
              setNickname(e.target.value)
              create.reset()
            }}
          />
          {create.isError && !fieldError && (
            <p role="alert" className={styles.notice}>
              {errorText(create.error)}
            </p>
          )}
          {code === 'signup_expired' ? (
            <GoogleButton size="xl" variant="primary" fullWidth returnTo={returnTo}>
              Entrar com Google
            </GoogleButton>
          ) : (
            <Button type="submit" size="xl" fullWidth disabled={create.isPending}>
              Criar conta
            </Button>
          )}
          <p className={layout.note}>
            A conta só é criada quando você confirma. Veja{' '}
            <Link to="/privacy">o que fica guardado</Link>.
          </p>
        </form>
      </main>
    </div>
  )
}
