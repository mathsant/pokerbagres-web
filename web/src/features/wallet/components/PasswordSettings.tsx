import { useState, type SubmitEvent } from 'react'
import type { AccountInfo } from '../../../generated/messages'
import { ApiError } from '../../../shared/api/client'
import {
  useChangePassword,
  useConfig,
  useEmailCreatePassword,
  useEmailStep,
} from '../../../shared/api/queries'
import { Button } from '../../../shared/components/Button'
import { PasswordInput } from '../../../shared/components/PasswordInput'
import { CodeForm } from '../../account/components/CodeForm'
import { errorText } from '../../lobby/errors'
import styles from './wallet.module.css'

/** The ways in of the account, and its password (spec 007, RF-021). */
export function PasswordSettings({ account }: { account: AccountInfo }) {
  const config = useConfig()
  const [changed, setChanged] = useState(false)
  if (!config.data?.passwordLogin) return null
  let ways = 'com o Google'
  if (account.hasPassword) {
    ways = account.hasGoogle ? 'com o Google ou com e-mail e senha' : 'com e-mail e senha'
  }
  return (
    <>
      <p>Você pode entrar {ways}.</p>
      {account.hasPassword ? (
        <Change
          done={changed}
          onDone={() => {
            setChanged(true)
          }}
        />
      ) : (
        config.data.emailConfirmation && <Create />
      )}
    </>
  )
}

function Create() {
  const step = useEmailStep()
  const begin = useEmailCreatePassword()
  if (step.data?.purpose === 'create_password') {
    return (
      <CodeForm
        step={step.data}
        receivedAt={step.dataUpdatedAt}
        submitText="Criar senha"
        cancelText="Cancelar"
      />
    )
  }
  return (
    <>
      <Button
        variant="light"
        size="md"
        disabled={begin.isPending}
        onClick={() => {
          begin.mutate()
        }}
      >
        Criar uma senha
      </Button>
      {begin.isError && (
        <p role="alert" className={styles.message}>
          {errorText(begin.error)}
        </p>
      )}
    </>
  )
}

function Change({ done, onDone }: { done: boolean; onDone: () => void }) {
  const change = useChangePassword()
  const [open, setOpen] = useState(false)
  const [current, setCurrent] = useState('')
  const [password, setPassword] = useState('')

  if (!open) {
    return (
      <>
        <Button
          variant="light"
          size="md"
          onClick={() => {
            setOpen(true)
          }}
        >
          Trocar a senha
        </Button>
        {done && <p role="status">Senha trocada. Os outros aparelhos saíram da conta.</p>}
      </>
    )
  }

  const code = change.error instanceof ApiError ? change.error.code : ''
  const text = change.isError ? errorText(change.error) : undefined
  const onNew = code === 'invalid_password' || code === 'common_password'

  function close() {
    setOpen(false)
    setCurrent('')
    setPassword('')
    change.reset()
  }

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    change.mutate(
      { current, password },
      {
        onSuccess: () => {
          onDone()
          close()
        },
      },
    )
  }

  return (
    <form className={styles.password} onSubmit={submit} noValidate>
      <PasswordInput
        label="Senha atual"
        autoComplete="current-password"
        value={current}
        error={onNew ? undefined : text}
        onChange={(e) => {
          setCurrent(e.target.value)
          change.reset()
        }}
      />
      <PasswordInput
        label="Nova senha"
        autoComplete="new-password"
        value={password}
        error={onNew ? text : undefined}
        onChange={(e) => {
          setPassword(e.target.value)
          change.reset()
        }}
      />
      <div className={styles.buttons}>
        <Button
          type="submit"
          variant="light"
          size="md"
          disabled={change.isPending || current === '' || password === ''}
        >
          Salvar a senha
        </Button>
        <Button variant="secondary" size="md" onClick={close}>
          Cancelar
        </Button>
      </div>
    </form>
  )
}
