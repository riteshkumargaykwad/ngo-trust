import { useState } from 'react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextField } from '../../components/common/Field'
import { useAuth } from '../../../controllers/useAuth'
import { useForm } from '../../../controllers/useForm'
import { useToast } from '../../../context/ToastContext'
import { ROLE_LABELS } from '../../../models/user'
import { fieldErrorsFromApi, validateProfile } from '../../../utils/validators'

/** My profile (FR-1.7): any signed-in user can change their name and phone. */
export default function ProfilePage() {
  const { user, updateProfile } = useAuth()
  const toast = useToast()
  const form = useForm({ name: user.name, phone: user.phone })
  const [saving, setSaving] = useState(false)
  const [serverError, setServerError] = useState('')

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    const errs = validateProfile(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    setSaving(true)
    try {
      await updateProfile({ name: form.values.name.trim(), phone: form.values.phone.trim() })
      toast.success('Your profile was saved.')
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      if (Object.keys(fields).length) form.setErrors(fields)
      else setServerError(err.message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6">
      <h1>My profile</h1>
      <Card padding="lg" className="max-w-xl">
        <form onSubmit={onSubmit} noValidate className="space-y-4">
          {serverError && <ErrorMessage message={serverError} />}
          <TextField label="Email" value={user.email} disabled readOnly hint="Your email is your login and cannot be changed here." onChange={() => {}} />
          <TextField label="Role" value={ROLE_LABELS[user.role]} disabled readOnly onChange={() => {}} />
          <TextField label="Full name" autoComplete="name" required {...form.bind('name')} />
          <TextField label="Phone (optional)" type="tel" autoComplete="tel" {...form.bind('phone')} />
          <Button type="submit" loading={saving}>
            {saving ? 'Saving…' : 'Save changes'}
          </Button>
        </form>
      </Card>
    </div>
  )
}
