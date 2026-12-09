import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { Plus, Trash2 } from 'lucide-react'
import clsx from 'clsx'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import FileUpload from '../../components/common/FileUpload'
import { SelectField, TextArea, TextField } from '../../components/common/Field'
import Skeleton from '../../components/common/Skeleton'
import CampaignCard from '../../components/campaign/CampaignCard'
import { useCampaignDetail, useCategories, useCreateCampaign, usePublishCampaign, useUpdateCampaign, useUploadCover } from '../../../controllers/useCampaigns'
import { useMyNgo } from '../../../controllers/useMyNgo'
import { useForm } from '../../../controllers/useForm'
import { useToast } from '../../../context/ToastContext'
import { formatDate, formatINR } from '../../../utils/format'
import { IMAGE_MIME_TYPES, fieldErrorsFromApi, validateCampaignBasics, validateCampaignFunding } from '../../../utils/validators'

const STEPS = ['Basics', 'Funding & tiers', 'Cover image', 'Review']
const MAX_TIERS = 10
const BASIC_FIELDS = ['title', 'category_id', 'description']

const emptyValues = () => ({
  title: '', category_id: '', description: '', target_amount: '', min_donation: '',
  end_date: '', tiers: [{ label: '', amount: '', impact_text: '' }],
})

function today() {
  return new Date().toISOString().slice(0, 10)
}

function Steps({ current }) {
  return (
    <ol className="flex flex-wrap gap-2" aria-label="Progress">
      {STEPS.map((label, i) => {
        const n = i + 1
        const state = n === current ? 'current' : n < current ? 'done' : 'todo'
        return (
          <li
            key={label}
            aria-current={state === 'current' ? 'step' : undefined}
            className={clsx(
              'flex items-center gap-2 rounded-full border px-3 py-1 text-sm',
              state === 'current' && 'border-primary-600 bg-primary-50 font-medium text-primary-700',
              state === 'done' && 'border-success/40 text-success',
              state === 'todo' && 'border-neutral-200 text-neutral-500',
            )}
          >
            <span className="font-semibold">{n}</span>
            {label}
          </li>
        )
      })}
    </ol>
  )
}

/** Campaign wizard: Basics, Funding & tiers, Cover image, Review (FR-3.1, FR-3.2, FR-3.3). */
export default function CampaignFormPage() {
  const { id } = useParams()
  const editing = Boolean(id)
  const navigate = useNavigate()
  const toast = useToast()
  const ngoQuery = useMyNgo()
  const categories = useCategories()
  const existing = useCampaignDetail(id)
  const create = useCreateCampaign()
  const update = useUpdateCampaign()
  const uploadCover = useUploadCover()
  const publish = usePublishCampaign()

  const form = useForm(emptyValues())
  const [step, setStep] = useState(1)
  const [saved, setSaved] = useState(null) // the campaign once it exists on the server
  const [cover, setCover] = useState(null)
  const [serverError, setServerError] = useState('')

  // when editing, load the campaign into the form once
  useEffect(() => {
    const c = existing.data
    if (!editing || !c) return
    setSaved(c)
    form.setValues({
      title: c.title, category_id: c.category?.id ?? '', description: c.description,
      target_amount: c.targetAmount, min_donation: c.minDonation, end_date: c.endDate,
      tiers: c.tiers.length ? c.tiers.map((t) => ({ label: t.label, amount: t.amount, impact_text: t.impactText })) : emptyValues().tiers,
    })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [existing.data?.id])

  if (ngoQuery.isLoading || (editing && existing.isLoading)) return <Skeleton className="h-72 w-full" />
  if (ngoQuery.isError) return <ErrorMessage message={ngoQuery.error?.message} onRetry={ngoQuery.refetch} />
  if (editing && existing.isError) return <ErrorMessage message={existing.error?.message} onRetry={existing.refetch} />

  if (!ngoQuery.data || ngoQuery.data.status !== 'verified') {
    return (
      <Card>
        <EmptyState
          title="Your NGO must be verified first"
          description="You can create campaigns once an administrator has verified your NGO."
          action={
            <Link to="/ngo">
              <Button>Back to your overview</Button>
            </Link>
          }
        />
      </Card>
    )
  }

  const status = saved?.status ?? 'draft'
  const tiersLocked = status !== 'draft' && Boolean(saved)
  const { values, errors, setErrors, set } = form
  const busy = create.isPending || update.isPending || uploadCover.isPending || publish.isPending

  function setTier(i, key, value) {
    set('tiers', values.tiers.map((t, idx) => (idx === i ? { ...t, [key]: value } : t)))
    if (errors[`tiers[${i}].${key}`]) setErrors((e) => Object.fromEntries(Object.entries(e).filter(([k]) => k !== `tiers[${i}].${key}`)))
  }

  function payload() {
    const body = {
      title: values.title.trim(), description: values.description.trim(), category_id: values.category_id,
      target_amount: values.target_amount.trim(), min_donation: values.min_donation.trim(), end_date: values.end_date,
      tiers: values.tiers.filter((t) => t.label.trim() || t.amount.trim()).map((t) => ({ label: t.label.trim(), amount: t.amount.trim(), impact_text: t.impact_text.trim() })),
    }
    return body
  }

  function next1() {
    const errs = validateCampaignBasics(values)
    setErrors(errs)
    if (Object.keys(errs).length === 0) setStep(2)
  }

  async function next2() {
    setServerError('')
    const errs = validateCampaignFunding(values, { tiersLocked })
    setErrors(errs)
    if (Object.keys(errs).length) return
    try {
      const body = payload()
      const result = saved ? await update.mutateAsync({ id: saved.id, payload: body }) : await create.mutateAsync(body)
      setSaved(result)
      toast.success(saved ? 'Campaign saved.' : 'Draft saved.')
      setStep(3)
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      if (Object.keys(fields).length) {
        setErrors(fields)
        if (Object.keys(fields).some((f) => BASIC_FIELDS.includes(f))) setStep(1)
      } else {
        setServerError(err.message)
      }
    }
  }

  async function onUploadCover() {
    try {
      const result = await uploadCover.mutateAsync({ id: saved.id, file: cover })
      setSaved(result)
      setCover(null)
      toast.success('Cover image uploaded.')
    } catch (err) {
      toast.error(err.message)
    }
  }

  async function onPublish() {
    try {
      await publish.mutateAsync(saved.id)
      toast.success('Your campaign is now live.')
      navigate(`/campaigns/${saved.id}`)
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      setServerError(Object.values(fields)[0] ?? err.message)
      toast.error(err.message)
    }
  }

  const category = (categories.data ?? []).find((c) => c.id === values.category_id)
  const preview = {
    id: saved?.id ?? 'preview', title: values.title || 'Your campaign title', coverUrl: saved?.coverUrl ?? null,
    category: category ?? null, ngo: { id: ngoQuery.data.id, name: ngoQuery.data.name, verified: true },
    targetAmount: values.target_amount || '0', raisedAmount: saved?.raisedAmount ?? '0', progressPercent: saved?.progressPercent ?? 0,
    daysLeft: saved?.daysLeft ?? 0, status: 'active',
  }

  return (
    <div className="space-y-6">
      <h1>{editing ? 'Edit campaign' : 'Create a campaign'}</h1>
      <Steps current={step} />
      {serverError && <ErrorMessage message={serverError} />}

      <Card padding="lg" className="max-w-2xl">
        {step === 1 && (
          <form
            noValidate
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              next1()
            }}
          >
            <h2 className="text-xl">Basics</h2>
            <TextField label="Campaign title" required {...form.bind('title')} />
            <SelectField
              label="Category"
              required
              placeholder="Choose a category"
              options={(categories.data ?? []).map((c) => ({ value: c.id, label: c.name }))}
              {...form.bind('category_id')}
            />
            <TextArea label="The story" required rows={6} hint="Explain who you will help and how the money will be used." {...form.bind('description')} />
            <Button type="submit">Next</Button>
          </form>
        )}

        {step === 2 && (
          <form
            noValidate
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              next2()
            }}
          >
            <h2 className="text-xl">Funding &amp; tiers</h2>
            <div className="grid gap-4 sm:grid-cols-2">
              <TextField label="Target amount (₹)" required inputMode="decimal" placeholder="100000" {...form.bind('target_amount')} />
              <TextField label="Minimum donation (₹)" inputMode="decimal" placeholder="100" hint="Defaults to ₹100." {...form.bind('min_donation')} />
            </div>
            <TextField label="End date" type="date" required min={today()} {...form.bind('end_date')} />

            <fieldset className="space-y-3">
              <legend className="text-sm font-medium text-neutral-900">Donation tiers</legend>
              {tiersLocked && <p className="rounded bg-neutral-50 p-3 text-sm text-neutral-700">Tiers can only be changed while the campaign is a draft.</p>}
              {errors.tiers && <p className="text-sm text-danger">{errors.tiers}</p>}
              {values.tiers.map((t, i) => (
                <div key={i} className="grid gap-3 rounded border border-neutral-200 p-3 sm:grid-cols-[1fr_8rem]">
                  <TextField label={`Tier ${i + 1} label`} value={t.label} disabled={tiersLocked} error={errors[`tiers[${i}].label`]} onChange={(e) => setTier(i, 'label', e.target.value)} />
                  <TextField label="Amount (₹)" inputMode="decimal" value={t.amount} disabled={tiersLocked} error={errors[`tiers[${i}].amount`]} onChange={(e) => setTier(i, 'amount', e.target.value)} />
                  <TextField label="What it achieves (optional)" className="sm:col-span-2" value={t.impact_text} disabled={tiersLocked} onChange={(e) => setTier(i, 'impact_text', e.target.value)} />
                  {!tiersLocked && values.tiers.length > 1 && (
                    <div className="sm:col-span-2">
                      <Button type="button" variant="ghost" size="sm" onClick={() => set('tiers', values.tiers.filter((_, idx) => idx !== i))} aria-label={`Remove tier ${i + 1}`}>
                        <Trash2 className="h-4 w-4" aria-hidden="true" />
                        Remove
                      </Button>
                    </div>
                  )}
                </div>
              ))}
              {!tiersLocked && (
                <Button type="button" variant="secondary" size="sm" disabled={values.tiers.length >= MAX_TIERS} onClick={() => set('tiers', [...values.tiers, { label: '', amount: '', impact_text: '' }])}>
                  <Plus className="h-4 w-4" aria-hidden="true" />
                  Add tier
                </Button>
              )}
            </fieldset>

            <div className="flex flex-wrap gap-3">
              <Button type="button" variant="secondary" onClick={() => setStep(1)} disabled={busy}>
                Back
              </Button>
              <Button type="submit" loading={create.isPending || update.isPending}>
                {saved ? 'Save and continue' : 'Save draft and continue'}
              </Button>
            </div>
          </form>
        )}

        {step === 3 && (
          <div className="space-y-4">
            <h2 className="text-xl">Cover image</h2>
            <p className="text-sm text-neutral-700">A good photo helps donors connect with your cause. You can skip this and add one later.</p>
            {saved?.coverUrl && <img src={saved.coverUrl} alt="Current cover" className="h-40 w-full rounded object-cover" />}
            <FileUpload label="Cover image" hint="JPG or PNG, up to 10 MB" accept={IMAGE_MIME_TYPES} file={cover} onSelect={setCover} onClear={() => setCover(null)} disabled={uploadCover.isPending} />
            <div className="flex flex-wrap gap-3">
              <Button type="button" variant="secondary" onClick={() => setStep(2)} disabled={busy}>
                Back
              </Button>
              <Button type="button" onClick={onUploadCover} disabled={!cover} loading={uploadCover.isPending}>
                Upload cover
              </Button>
              <Button type="button" variant="ghost" onClick={() => setStep(4)} disabled={busy}>
                {saved?.coverUrl ? 'Continue' : 'Skip for now'}
              </Button>
            </div>
          </div>
        )}

        {step === 4 && (
          <div className="space-y-4">
            <h2 className="text-xl">Review</h2>
            <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
              <dt className="text-neutral-500">Title</dt>
              <dd className="text-neutral-900">{values.title}</dd>
              <dt className="text-neutral-500">Category</dt>
              <dd className="text-neutral-900">{category?.name}</dd>
              <dt className="text-neutral-500">Target</dt>
              <dd className="text-neutral-900 tabular">{formatINR(values.target_amount)}</dd>
              <dt className="text-neutral-500">Ends on</dt>
              <dd className="text-neutral-900">{formatDate(values.end_date)}</dd>
              <dt className="text-neutral-500">Tiers</dt>
              <dd className="text-neutral-900">{payload().tiers.length}</dd>
            </dl>
            <div className="max-w-sm">
              <p className="mb-2 text-sm font-medium text-neutral-900">How it will look in the list</p>
              <CampaignCard campaign={preview} />
            </div>
            <div className="flex flex-wrap gap-3">
              <Button type="button" variant="secondary" onClick={() => setStep(3)} disabled={busy}>
                Back
              </Button>
              <Button type="button" variant="secondary" onClick={() => navigate('/ngo')} disabled={busy}>
                Save and close
              </Button>
              {status === 'draft' && (
                <Button type="button" loading={publish.isPending} onClick={onPublish}>
                  Publish campaign
                </Button>
              )}
            </div>
          </div>
        )}
      </Card>
    </div>
  )
}
