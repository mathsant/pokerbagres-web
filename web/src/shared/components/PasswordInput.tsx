import { useState, type ComponentProps } from 'react'
import { TextInput } from './TextInput'
import styles from './PasswordInput.module.css'

type Props = Omit<ComponentProps<typeof TextInput>, 'type' | 'autoComplete'> & {
  /** So that password managers fill in the old one or suggest a new one. */
  autoComplete: 'current-password' | 'new-password'
}

/** A password, which the person may look at. Pasting works as in any field. */
export function PasswordInput(props: Props) {
  const [shown, setShown] = useState(false)
  return (
    <div className={styles.field}>
      <TextInput
        {...props}
        type={shown ? 'text' : 'password'}
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
      />
      <button
        type="button"
        className={styles.toggle}
        aria-pressed={shown}
        onClick={() => {
          setShown(!shown)
        }}
      >
        Mostrar {props.label.toLowerCase()}
      </button>
    </div>
  )
}
