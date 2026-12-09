import { useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import Button from '../../components/common/Button'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextField } from '../../components/common/Field'
import { useAuth } from '../../../controllers/useAuth'
import { useForm } from '../../../controllers/useForm'
import { homePathForRole } from '../../../models/user'
import { validateLogin } from '../../../utils/validators'

export default function LoginPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const form = useForm({ email: '', password: '' })
  const [submitting, setSubmitting] = useState(false)
  const [serverError, setServerError] = useState('')

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    const errs = validateLogin(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    setSubmitting(true)
    try {
      const user = await login(form.values.email.trim(), form.values.password)
      navigate(location.state?.from || homePathForRole(user.role), { replace: true })
    } catch (err) {
      setServerError(err.message)
      setSubmitting(false)
    }
  }

  return (
    <>
      <h1 className="text-2xl">Log in</h1>
      <p className="mt-1 text-sm text-neutral-500">Welcome back. Log in to donate and track, or to manage your NGO.</p>
      <form onSubmit={onSubmit} noValidate className="mt-6 space-y-4">
        {serverError && <ErrorMessage message={serverError} />}
        <TextField label="Email" type="email" autoComplete="email" required {...form.bind('email')} />
        <TextField label="Password" type="password" autoComplete="current-password" required {...form.bind('password')} />
        <div className="text-right text-sm">
          <Link to="/forgot-password">Forgot password?</Link>
        </div>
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
