import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextArea, TextField } from '../../components/common/Field'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import { useCreateNgo, useMyNgo, useUpdateNgo } from '../../../controllers/useMyNgo'
import { useForm } from '../../../controllers/useForm'
import { useToast } from '../../../context/ToastContext'
import { fieldErrorsFromApi, validateNgo } from '../../../utils/validators'

const EMPTY = { name: '', registration_no: '', tax_80g_no: '', description: '', address: '', city: '', state: '', website: '' }

/** Register the NGO, or edit it while it is pending or rejected (editing a rejected NGO resubmits it). */
export default function NgoRegisterPage() {
  const navigate = useNavigate()
  const toast = useToast()
  const ngoQuery = useMyNgo()
  const create = useCreateNgo()
  const update = useUpdateNgo()
  const form = useForm(EMPTY)
  const [serverError, setServerError] = useState('')
  const ngo = ngoQuery.data

  // fill the form with the saved details when editing
  useEffect(() => {
    if (!ngo) return
    form.setValues({
      name: ngo.name, registration_no: ngo.registrationNo, tax_80g_no: ngo.tax80gNo, description: ngo.description,
      address: ngo.address, city: ngo.city, state: ngo.state, website: ngo.website,
    })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ngo?.id])

  if (ngoQuery.isLoading) return <Skeleton className="h-64 w-full" />
  if (ngoQuery.isError) return <ErrorMessage message={ngoQuery.error?.message} onRetry={ngoQuery.refetch} />

  const locked = ngo && ngo.status !== 'pending' && ngo.status !== 'rejected'
  const editing = Boolean(ngo)
  const saving = create.isPending || update.isPending

  async function onSubmit(e) {
    e.preventDefault()
    setServerError('')
    const errs = validateNgo(form.values)
    form.setErrors(errs)
    if (Object.keys(errs).length) return
    const payload = Object.fromEntries(Object.entries(form.values).map(([k, v]) => [k, v.trim()]))
    try {
      if (editing) {
        const wasRejected = ngo.status === 'rejected'
        await update.mutateAsync({ id: ngo.id, payload })
        toast.success(wasRejected ? 'Your NGO was resubmitted for review.' : 'Your NGO details were saved.')
      } else {
        await create.mutateAsync(payload)
        toast.success('Your NGO is registered. Upload your documents so we can verify it.')
      }
      navigate('/ngo')
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      if (err.status === 409 && /registration number/i.test(err.message)) fields.registration_no = err.message
      if (Object.keys(fields).length) form.setErrors(fields)
      else setServerError(err.message)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center gap-3">
        <h1>{editing ? 'NGO details' : 'Register your NGO'}</h1>
        {ngo && <StatusChip entity="ngo" value={ngo.status} />}
      </div>

      {locked ? (
        <Card padding="lg">
          <p className="text-neutral-700">Registration details cannot be changed once an NGO is verified. Please contact an administrator if something is wrong.</p>
          <p className="mt-4">
            <Link to="/ngo">Back to your overview</Link>
          </p>
        </Card>
      ) : (
        <Card padding="lg" className="max-w-2xl">
          <form onSubmit={onSubmit} noValidate className="space-y-4">
            {serverError && <ErrorMessage message={serverError} />}
            {ngo?.status === 'rejected' && <p className="rounded border border-warning/30 bg-warning/10 p-3 text-sm text-neutral-900">Saving your changes sends the NGO back for another review.</p>}
            <TextField label="NGO name" required {...form.bind('name')} />
            <TextField label="Registration number" required hint="As printed on your registration certificate." {...form.bind('registration_no')} />
            <TextField label="80G number (optional)" {...form.bind('tax_80g_no')} />
            <TextArea label="About your NGO (optional)" rows={4} {...form.bind('description')} />
            <TextField label="Address (optional)" {...form.bind('address')} />
            <div className="grid gap-4 sm:grid-cols-2">
              <TextField label="City (optional)" {...form.bind('city')} />
              <TextField label="State (optional)" {...form.bind('state')} />
            </div>
            <TextField label="Website (optional)" type="url" placeholder="https://" {...form.bind('website')} />
            <div className="flex flex-wrap gap-3">
              <Button type="submit" loading={saving}>
                {saving ? 'Saving…' : editing ? (ngo.status === 'rejected' ? 'Save and resubmit' : 'Save changes') : 'Register NGO'}
              </Button>
              <Link to="/ngo">
                <Button type="button" variant="secondary">
                  Cancel
                </Button>
              </Link>
            </div>
          </form>
        </Card>
      )}
    </div>
  )
}
