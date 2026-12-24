import { useState, type SubmitEvent } from 'react'
import { Link } from 'react-router'
import type { AccountInfo } from '../../../generated/messages'
import { ApiError } from '../../../shared/api/client'
import { useDeleteAccount, useRenameAccount, useSignOut } from '../../../shared/api/queries'
import { Button } from '../../../shared/components/Button'
import { Panel } from '../../../shared/components/Panel'
import { TextInput } from '../../../shared/components/TextInput'
import { errorText } from '../../lobby/errors'
import { Dialog } from '../../table/components/Dialog'
import { PasswordSettings } from './PasswordSettings'
import styles from './wallet.module.css'

const MAX_NICKNAME = 12

/** Refused at a table: says which one, and leads there. */
function Failure({ error }: { error: Error }) {
  const table = error instanceof ApiError ? error.table : undefined
  return (
    <p role="alert" className={styles.message}>
      {table ? (
        <>
          Você está sentado na {table.name}. Saia dela antes.{' '}
          <Link to={`/m/${table.code}`}>Ir para a {table.name}</Link>
        </>
      ) : (
        errorText(error)
      )}
    </p>
  )
}

/** Nickname, signing out and deleting the account (RF-007, RF-008, RF-013). */
export function AccountSettings({ account }: { account: AccountInfo }) {
  const rename = useRenameAccount()
  const signOut = useSignOut()
  const remove = useDeleteAccount()
  const [nickname, setNickname] = useState(account.nickname)
  const [asking, setAsking] = useState(false)

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    rename.mutate(nickname, {
      onSuccess: (me) => {
        setNickname(me.account.nickname)
      },
    })
  }

  return (
    <Panel title="Conta">
      <p className={styles.soft}>Você entrou com {account.email}. Só você vê este e-mail.</p>
      <form className={styles.row} onSubmit={submit} noValidate>
        <TextInput
          label="Apelido da conta"
          maxLength={MAX_NICKNAME}
          value={nickname}
          autoComplete="nickname"
          onChange={(e) => {
            setNickname(e.target.value)
            rename.reset()
          }}
        />
        <Button
          type="submit"
          variant="light"
          size="md"
          disabled={rename.isPending || nickname.trim() === account.nickname}
        >
          Salvar
        </Button>
      </form>
      {rename.isError && <Failure error={rename.error} />}
      {rename.isSuccess && <p role="status">Apelido salvo.</p>}
      <PasswordSettings account={account} />
      <div className={styles.buttons}>
        <Button
          variant="secondary"
          size="md"
          disabled={signOut.isPending}
          onClick={() => {
            signOut.mutate()
          }}
        >
          Sair da conta
        </Button>
        <Button
          variant="secondary"
          size="md"
          onClick={() => {
            remove.reset()
            setAsking(true)
          }}
        >
          Apagar conta
        </Button>
      </div>
      {signOut.isError && <Failure error={signOut.error} />}
      <p>
        <Link to="/privacy">Privacidade: o que fica guardado</Link>
      </p>
      {asking && (
        <Dialog
          title="Apagar a conta?"
          onClose={() => {
            setAsking(false)
          }}
        >
          <p>
            Seu apelido, seu e-mail{account.hasGoogle && ', a ligação com o Google'} e sua senha são
            apagados, e o saldo se perde. Não há volta.
          </p>
          {remove.isError && <Failure error={remove.error} />}
          <Button
            size="md"
            fullWidth
            disabled={remove.isPending}
            onClick={() => {
              remove.mutate()
            }}
          >
            Apagar para sempre
          </Button>
          <Button
            variant="secondary"
            size="md"
            fullWidth
            onClick={() => {
              setAsking(false)
            }}
          >
            Cancelar
          </Button>
        </Dialog>
      )}
    </Panel>
  )
}
