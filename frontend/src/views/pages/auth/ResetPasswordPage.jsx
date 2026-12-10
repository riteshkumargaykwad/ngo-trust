import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import Button from '../../components/common/Button'
import ErrorMessage from '../../components/common/ErrorMessage'
import PasswordField, { PasswordStrength } from '../../components/common/PasswordField'
import { useToast } from '../../../context/ToastContext'
import { resetPassword } from '../../../services/authService'
import { useForm } from '../../../controllers/useForm'
import { fieldErrorsFromApi, validateReset } from '../../../utils/validators'

export default function ResetPasswordPage() {
  const [params] = useSearchParams()
  const token = params.get('token')
  const navigate = useNavigate()
  const toast = useToast()
  const form = useForm({ password: '', confirm: '' })
  const [submitting, setSubmitting] = useState(false)
  const [serverError, setServerError] = useState('')

  if (!token) {
    return (
      <>
        <h1 className="text-2xl">Reset link missing</h1>
        <div className="mt-4">
          <ErrorMessage message="This page needs the link from your reset email. Request a new link to continue." />
        </div>
        <p className="mt-6 text-center text-sm">
          <Link to="/forgot-password">Request a new link</Link>
        </p>
      </>
    )
  }

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    const errs = validateReset(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    setSubmitting(true)
    try {
      await resetPassword(token, form.values.password)
      toast.success('Your password was changed. Please log in.')
      navigate('/login', { replace: true })
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      if (fields.new_password) form.setErrors({ password: fields.new_password })
      else setServerError(err.message)
      setSubmitting(false)
    }
  }

  return (
    <>
      <h1 className="text-2xl">Choose a new password</h1>
      <form onSubmit={onSubmit} noValidate className="mt-6 space-y-4">
        {serverError && <ErrorMessage message={serverError} />}
        <div>
          <PasswordField
            label="New password"
            autoComplete="new-password"
            required
            hint="At least 8 characters with uppercase, lowercase and a digit."
            {...form.bind('password')}
          />
          <PasswordStrength password={form.values.password} />
        </div>
        <PasswordField label="Confirm new password" autoComplete="new-password" required {...form.bind('confirm')} />
        <Button type="submit" className="w-full" loading={submitting}>
          {submitting ? 'Saving…' : 'Change password'}
        </Button>
      </form>
    </>
  )
}
