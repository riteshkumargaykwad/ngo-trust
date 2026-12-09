import { useState } from 'react'
import { Link } from 'react-router-dom'
import { MailCheck } from 'lucide-react'
import Button from '../../components/common/Button'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextField } from '../../components/common/Field'
import { forgotPassword } from '../../../services/authService'
import { useForm } from '../../../controllers/useForm'
import { validateForgot } from '../../../utils/validators'

export default function ForgotPasswordPage() {
  const form = useForm({ email: '' })
  const [submitting, setSubmitting] = useState(false)
  const [sent, setSent] = useState(false)
  const [serverError, setServerError] = useState('')

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    const errs = validateForgot(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    setSubmitting(true)
    try {
      await forgotPassword(form.values.email.trim())
      setSent(true)
    } catch (err) {
      setServerError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  if (sent) {
    return (
      <div className="text-center" role="status">
        <MailCheck className="mx-auto h-8 w-8 text-success" aria-hidden="true" />
        <h1 className="mt-3 text-2xl">Check your email</h1>
        <p className="mt-2 text-sm text-neutral-700">If that email is registered, we have sent a link to reset your password. It works for 30 minutes.</p>
        <p className="mt-6 text-sm">
          <Link to="/login">Back to log in</Link>
        </p>
      </div>
    )
  }
  return (
    <>
      <h1 className="text-2xl">Reset your password</h1>
      <p className="mt-1 text-sm text-neutral-500">Enter your email and we will send you a reset link.</p>
      <form onSubmit={onSubmit} noValidate className="mt-6 space-y-4">
        {serverError && <ErrorMessage message={serverError} />}
        <TextField label="Email" type="email" autoComplete="email" required {...form.bind('email')} />
        <Button type="submit" className="w-full" loading={submitting}>
          {submitting ? 'Sending…' : 'Send reset link'}
        </Button>
      </form>
      <p className="mt-6 text-center text-sm">
        <Link to="/login">Back to log in</Link>
      </p>
    </>
  )
}
