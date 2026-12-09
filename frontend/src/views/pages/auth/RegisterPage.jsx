import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { CheckCircle2, Circle } from 'lucide-react'
import clsx from 'clsx'
import Button from '../../components/common/Button'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextField } from '../../components/common/Field'
import { useAuth } from '../../../controllers/useAuth'
import { useForm } from '../../../controllers/useForm'
import { homePathForRole } from '../../../models/user'
import { PASSWORD_RULES, fieldErrorsFromApi, validateRegister } from '../../../utils/validators'

const ROLE_OPTIONS = [
  { value: 'donor', title: 'I want to donate', text: 'Find campaigns and see where your money goes.' },
  { value: 'ngo_admin', title: 'I represent an NGO', text: 'Register your NGO and run campaigns with proof of spending.' },
]

export default function RegisterPage() {
  const { register } = useAuth()
  const navigate = useNavigate()
  const form = useForm({ name: '', email: '', password: '', role: 'donor' })
  const [submitting, setSubmitting] = useState(false)
  const [serverError, setServerError] = useState('')

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    const errs = validateRegister(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    setSubmitting(true)
    try {
      const user = await register({ ...form.values, name: form.values.name.trim(), email: form.values.email.trim() })
      navigate(homePathForRole(user.role), { replace: true })
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      if (err.status === 409) fields.email = err.message
      if (Object.keys(fields).length) form.setErrors(fields)
      else setServerError(err.message)
      setSubmitting(false)
    }
  }

  const pw = form.values.password
  return (
    <>
      <h1 className="text-2xl">Create your account</h1>
      <form onSubmit={onSubmit} noValidate className="mt-6 space-y-4">
        {serverError && <ErrorMessage message={serverError} />}
        <TextField label="Full name" autoComplete="name" required {...form.bind('name')} />
        <TextField label="Email" type="email" autoComplete="email" required {...form.bind('email')} />
        <div>
          <TextField label="Password" type="password" autoComplete="new-password" required {...form.bind('password')} />
          <ul className="mt-2 space-y-1" aria-label="Password requirements">
            {PASSWORD_RULES.map((r) => {
              const ok = r.test(pw)
              const Icon = ok ? CheckCircle2 : Circle
              return (
                <li key={r.id} className={clsx('flex items-center gap-2 text-sm', ok ? 'text-success' : 'text-neutral-500')}>
                  <Icon className="h-4 w-4" aria-hidden="true" />
                  {r.label}
                  <span className="sr-only">{ok ? ' (met)' : ' (not met yet)'}</span>
                </li>
              )
            })}
          </ul>
        </div>

        <fieldset>
          <legend className="mb-1 text-sm font-medium text-neutral-900">How will you use Trust-NGO?</legend>
          <div className="space-y-2">
            {ROLE_OPTIONS.map((o) => (
              <label
                key={o.value}
                className={clsx('flex cursor-pointer items-start gap-3 rounded border p-3', form.values.role === o.value ? 'border-primary-600 bg-primary-50' : 'border-neutral-200')}
              >
                <input type="radio" name="role" value={o.value} checked={form.values.role === o.value} onChange={() => form.set('role', o.value)} className="mt-1" />
                <span>
                  <span className="block text-sm font-medium text-neutral-900">{o.title}</span>
                  <span className="block text-sm text-neutral-500">{o.text}</span>
                </span>
              </label>
            ))}
          </div>
          {form.errors.role && <p className="mt-1 text-sm text-danger">{form.errors.role}</p>}
        </fieldset>

        <Button type="submit" className="w-full" loading={submitting}>
          {submitting ? 'Creating account…' : 'Create account'}
        </Button>
      </form>
      <p className="mt-6 text-center text-sm text-neutral-700">
        Already registered? <Link to="/login">Log in</Link>
      </p>
    </>
  )
}
