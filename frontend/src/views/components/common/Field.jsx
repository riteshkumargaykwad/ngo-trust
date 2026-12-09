import { forwardRef, useId } from 'react'
import clsx from 'clsx'

const CONTROL =
  'block w-full rounded border bg-white px-3 py-2 text-base text-neutral-900 placeholder:text-neutral-500 ' +
  'disabled:cursor-not-allowed disabled:bg-neutral-50 disabled:text-neutral-500'

/** Shared label / helper text / inline error layout (style guide, section 5). */
function FieldShell({ id, label, hint, error, required, children, className }) {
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
      {children}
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
}

function describedBy(id, hint, error) {
  if (error) return `${id}-error`
  if (hint) return `${id}-hint`
  return undefined
}

/** Text input with a label above, helper text below and an inline error in `danger`. */
export const TextField = forwardRef(function TextField(
  { label, hint, error, required, className, inputClassName, id: idProp, ...rest },
  ref,
) {
  const auto = useId()
  const id = idProp || auto
  return (
    <FieldShell id={id} label={label} hint={hint} error={error} required={required} className={className}>
      <input
        ref={ref}
        id={id}
        required={required}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(id, hint, error)}
        className={clsx(CONTROL, error ? 'border-danger' : 'border-neutral-200', inputClassName)}
        {...rest}
      />
    </FieldShell>
  )
})

export const TextArea = forwardRef(function TextArea({ label, hint, error, required, className, id: idProp, rows = 5, ...rest }, ref) {
  const auto = useId()
  const id = idProp || auto
  return (
    <FieldShell id={id} label={label} hint={hint} error={error} required={required} className={className}>
      <textarea
        ref={ref}
        id={id}
        rows={rows}
        required={required}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(id, hint, error)}
        className={clsx(CONTROL, error ? 'border-danger' : 'border-neutral-200')}
        {...rest}
      />
    </FieldShell>
  )
})

/** Select with options [{ value, label }] and an optional placeholder option. */
export const SelectField = forwardRef(function SelectField(
  { label, hint, error, required, className, id: idProp, options = [], placeholder, ...rest },
  ref,
) {
  const auto = useId()
  const id = idProp || auto
  return (
    <FieldShell id={id} label={label} hint={hint} error={error} required={required} className={className}>
      <select
        ref={ref}
        id={id}
        required={required}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(id, hint, error)}
        className={clsx(CONTROL, error ? 'border-danger' : 'border-neutral-200')}
        {...rest}
      >
        {placeholder !== undefined && <option value="">{placeholder}</option>}
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </FieldShell>
  )
})
