import { useId, type InputHTMLAttributes } from 'react'
import styles from './TextInput.module.css'

interface Props extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size'> {
  label: string
  size?: 'md' | 'lg'
  /** Shown under the field and announced. */
  error?: string | undefined
  /** Hides the label visually (still read by screen readers). */
  hideLabel?: boolean
}

/** One-line text field with its label above (design/components.md#textinput). */
export function TextInput({ label, size = 'md', error, hideLabel, className, ...rest }: Props) {
  const id = useId()
  const errorId = `${id}-error`
  return (
    <div className={[styles.field, className].filter(Boolean).join(' ')}>
      <label htmlFor={id} className={hideLabel ? 'visually-hidden' : styles.label}>
        {label}
      </label>
      <input
        id={id}
        className={[styles.input, styles[size]].join(' ')}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : undefined}
        {...rest}
      />
      {error && (
        <p id={errorId} className={styles.error} role="alert">
          {error}
        </p>
      )}
    </div>
  )
}
