import { useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { ShieldAlert } from 'lucide-react'
import Button from '../../components/common/Button'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextField } from '../../components/common/Field'
import PasswordField from '../../components/common/PasswordField'
import { useAuth } from '../../../controllers/useAuth'
import { useForm } from '../../../controllers/useForm'
import { homePathForRole } from '../../../models/user'
import { tokenStore } from '../../../services/tokenStore'
import { safeRedirectPath, validateLogin } from '../../../utils/validators'

export default function LoginPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const form = useForm({ email: '', password: '' })
  const [rememberDevice, setRememberDevice] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [serverError, setServerError] = useState('')
  const [isLocked, setIsLocked] = useState(false)

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    setIsLocked(false)
    const errs = validateLogin(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    setSubmitting(true)
    tokenStore.setPersistent(rememberDevice)
    try {
      const user = await login(form.values.email.trim(), form.values.password)
      const dest = safeRedirectPath(location.state?.from, homePathForRole(user.role))
      navigate(dest, { replace: true })
    } catch (err) {
      form.set('password', '')
      setIsLocked(err?.status === 429 || err?.code === 'ACCOUNT_LOCKED' || err?.code === 'RATE_LIMITED')
      setServerError(err.message)
      setSubmitting(false)
    }
  }

  return (
    <>
      <h1 className="text-2xl">Log in</h1>
      <p className="mt-1 text-sm text-neutral-500">Welcome back. Log in to donate and track, or to manage your NGO.</p>
      <form onSubmit={onSubmit} noValidate className="mt-6 space-y-4">
        {serverError &&
          (isLocked ? (
            <div role="alert" className="flex items-start gap-3 rounded-lg border border-warning/40 bg-warning/10 p-3.5 text-sm text-neutral-900">
              <ShieldAlert className="mt-0.5 h-5 w-5 shrink-0 text-warning" aria-hidden="true" />
              <div>
                <p className="font-semibold">Temporary security lockout</p>
                <p className="mt-0.5 text-neutral-700">{serverError}</p>
              </div>
            </div>
          ) : (
            <ErrorMessage message={serverError} />
          ))}

        <TextField
          label="Email"
          type="email"
          autoComplete="email"
          autoCapitalize="none"
          spellCheck={false}
          required
          {...form.bind('email')}
        />
        <PasswordField label="Password" autoComplete="current-password" required {...form.bind('password')} />

        <div className="flex items-center justify-between gap-3 text-sm">
          <label className="inline-flex cursor-pointer items-center gap-2 text-neutral-700 select-none">
            <input
              type="checkbox"
              checked={rememberDevice}
              onChange={(e) => setRememberDevice(e.target.checked)}
              className="h-4 w-4 rounded border-neutral-300 text-primary-600"
            />
            <span>Keep me signed in</span>
          </label>
          <Link to="/forgot-password">Forgot password?</Link>
        </div>
        {!rememberDevice && (
          <p className="text-xs text-neutral-500">Shared-device mode: your session will end as soon as you close this browser tab.</p>
        )}

        <Button type="submit" className="w-full" loading={submitting}>
          {submitting ? 'Logging in…' : 'Log in'}
        </Button>
      </form>
      <p className="mt-6 text-center text-sm text-neutral-700">
        New here? <Link to="/register">Create an account</Link>
      </p>
    </>
  )
}
