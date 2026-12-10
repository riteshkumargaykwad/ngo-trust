import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { CheckCircle2, Circle } from 'lucide-react'
import clsx from 'clsx'
import Button from '../../components/common/Button'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextField } from '../../components/common/Field'
import PasswordField, { PasswordStrength } from '../../components/common/PasswordField'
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
  const form = useForm({ name: '', email: '', password: '', confirm: '', role: 'donor', website_url: '' })
  const [submitting, setSubmitting] = useState(false)
  const [serverError, setServerError] = useState('')

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    if (form.values.website_url.trim()) {
      setServerError('Registration could not be completed.')
      return
    }
    const errs = validateRegister(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    setSubmitting(true)
    try {
      const user = await register({
        name: form.values.name.trim(),
        email: form.values.email.trim(),
        password: form.values.password,
        role: form.values.role,
      })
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
      <p className="mt-1 text-sm text-neutral-500">Join with a verified email and a strong, unique password.</p>
      <form onSubmit={onSubmit} noValidate className="mt-6 space-y-4">
        {serverError && <ErrorMessage message={serverError} />}

        {/* Anti-bot honeypot: hidden from sighted users and screen readers */}
        <div className="hidden" aria-hidden="true">
          <label htmlFor="register-website-url">Website</label>
          <input
            id="register-website-url"
            name="website_url"
            type="text"
            tabIndex={-1}
            autoComplete="off"
            value={form.values.website_url}
            onChange={(e) => form.set('website_url', e.target.value)}
          />
        </div>

        <TextField label="Full name" autoComplete="name" required {...form.bind('name')} />
        <TextField
          label="Email"
          type="email"
          autoComplete="email"
          autoCapitalize="none"
          spellCheck={false}
          required
          {...form.bind('email')}
        />

        <div>
          <PasswordField label="Password" autoComplete="new-password" required {...form.bind('password')} />
          <PasswordStrength password={pw} />
          <ul className="mt-2 grid grid-cols-2 gap-x-2 gap-y-1" aria-label="Password requirements">
            {PASSWORD_RULES.map((r) => {
              const ok = r.test(pw)
              const Icon = ok ? CheckCircle2 : Circle
              return (
                <li key={r.id} className={clsx('flex items-center gap-1.5 text-xs', ok ? 'text-success font-medium' : 'text-neutral-500')}>
                  <Icon className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  {r.label}
                  <span className="sr-only">{ok ? ' (met)' : ' (not met yet)'}</span>
                </li>
              )
            })}
          </ul>
        </div>

        <PasswordField label="Confirm password" autoComplete="new-password" required {...form.bind('confirm')} />

        <fieldset>
          <legend className="mb-1 text-sm font-medium text-neutral-900">How will you use Trust-NGO?</legend>
          <div className="space-y-2">
            {ROLE_OPTIONS.map((o) => (
              <label
                key={o.value}
                className={clsx(
                  'flex cursor-pointer items-start gap-3 rounded-lg border p-3 transition-colors',
                  form.values.role === o.value ? 'border-primary-600 bg-primary-50' : 'border-neutral-200 hover:border-neutral-300',
                )}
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
