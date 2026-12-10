import { forwardRef, useId, useState } from 'react'
import clsx from 'clsx'
import { AlertTriangle, Eye, EyeOff } from 'lucide-react'
import { passwordStrength } from '../../../utils/validators'

const CONTROL =
  'block w-full rounded border bg-white py-2 pl-3 pr-10 text-base text-neutral-900 placeholder:text-neutral-500 ' +
  'disabled:cursor-not-allowed disabled:bg-neutral-50 disabled:text-neutral-500'

/**
 * Secure password input with a Show/Hide toggle, Caps Lock detection, and safe browser attributes
 * (no autocorrect/autocapitalize/spellcheck).
 */
const PasswordField = forwardRef(function PasswordField(
  { label, hint, error, required, className, inputClassName, id: idProp, onKeyDown, onKeyUp, onBlur, ...rest },
  ref,
) {
  const auto = useId()
  const id = idProp || auto
  const [visible, setVisible] = useState(false)
  const [capsLock, setCapsLock] = useState(false)

  function checkCaps(e) {
    if (typeof e.getModifierState === 'function') {
      setCapsLock(Boolean(e.getModifierState('CapsLock')))
    }
  }

  const described = [error ? `${id}-error` : hint ? `${id}-hint` : null, capsLock ? `${id}-caps` : null]
    .filter(Boolean)
    .join(' ') || undefined

  return (
    <div className={className}>
      {label && (
        <label htmlFor={id} className="mb-1 block text-sm font-medium text-neutral-900">
          {label}
          {required && (
            <span className="text-danger" aria-hidden="true">
              {' '}
              *
            </span>
          )}
        </label>
      )}
      <div className="relative">
        <input
          ref={ref}
          id={id}
          type={visible ? 'text' : 'password'}
          required={required}
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          aria-invalid={error ? true : undefined}
          aria-describedby={described}
          className={clsx(CONTROL, error ? 'border-danger' : 'border-neutral-200', inputClassName)}
          onKeyDown={(e) => {
            checkCaps(e)
            onKeyDown?.(e)
          }}
          onKeyUp={(e) => {
            checkCaps(e)
            onKeyUp?.(e)
          }}
          onBlur={(e) => {
            setCapsLock(false)
            onBlur?.(e)
          }}
          {...rest}
        />
        <button
          type="button"
          onClick={() => setVisible((v) => !v)}
          aria-label={visible ? 'Conceal characters' : 'Reveal characters'}
          title={visible ? 'Hide characters' : 'Show characters'}
          aria-pressed={visible}
          className="absolute inset-y-0 right-0 flex items-center px-3 text-neutral-500 hover:text-neutral-900"
        >
          {visible ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}
        </button>
      </div>
      {capsLock && (
        <p id={`${id}-caps`} className="mt-1 flex items-center gap-1.5 text-xs font-medium text-warning">
          <AlertTriangle className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          Caps Lock is on
        </p>
      )}
      {hint && !error && (
        <p id={`${id}-hint`} className="mt-1 text-sm text-neutral-500">
          {hint}
        </p>
      )}
      {error && (
        <p id={`${id}-error`} className="mt-1 text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  )
})

const TONES = ['bg-neutral-200', 'bg-danger', 'bg-warning', 'bg-primary-500', 'bg-success']
const TEXT_TONES = ['text-neutral-500', 'text-danger', 'text-warning', 'text-primary-700', 'text-success']

/** Live 4-bar strength indicator shown below a new password input. */
export function PasswordStrength({ password }) {
  if (!password) return null
  const { score, label } = passwordStrength(password)
  return (
    <div className="mt-2" aria-live="polite">
      <div className="flex items-center justify-between text-xs">
        <span className="text-neutral-500">Password strength</span>
        <span className={clsx('font-medium', TEXT_TONES[score])}>{label}</span>
      </div>
      <div className="mt-1 grid grid-cols-4 gap-1.5" aria-hidden="true">
        {[1, 2, 3, 4].map((step) => (
          <span key={step} className={clsx('h-1.5 rounded-full transition-colors', score >= step ? TONES[score] : 'bg-neutral-200')} />
        ))}
      </div>
    </div>
  )
}

export default PasswordField
