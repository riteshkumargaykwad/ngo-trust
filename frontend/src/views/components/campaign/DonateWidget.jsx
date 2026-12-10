import { useState } from 'react'
import { Link } from 'react-router-dom'
import Button from '../common/Button'
import { TextField } from '../common/Field'
import TierCard from './TierCard'
import CheckoutDialog from '../donation/CheckoutDialog'
import { useAuth } from '../../../controllers/useAuth'
import { useCreateDonation, useSubscribe } from '../../../controllers/useDonation'
import { useToast } from '../../../context/ToastContext'
import { ROLES, ROLE_LABELS } from '../../../models/user'
import { statusLabel } from '../../../models/constants'
import { fieldErrorsFromApi, validateDonationAmount } from '../../../utils/validators'
import { formatINR } from '../../../utils/format'

const OTHER = 'other'

/**
 * Donate box on the campaign page (FR-4.1). Donors pick a tier or type an amount, may give
 * anonymously or monthly, and then pay in the CheckoutDialog. Signed-out visitors are sent to log in
 * and come back here; NGO and platform admins are told that donating needs a donor account.
 */
export default function DonateWidget({ campaign }) {
  const { user, isAuthenticated } = useAuth()
  const toast = useToast()
  const createDonation = useCreateDonation()
  const subscribe = useSubscribe()
  const [choice, setChoice] = useState(campaign.tiers[0]?.id ?? OTHER)
  const [amount, setAmount] = useState(campaign.tiers[0]?.amount ? plain(campaign.tiers[0].amount) : '')
  const [anonymous, setAnonymous] = useState(false)
  const [monthly, setMonthly] = useState(false)
  const [error, setError] = useState('')
  const [formError, setFormError] = useState('')
  const [donation, setDonation] = useState(null)

  const accepting = campaign.status === 'active'
  const isDonor = user?.role === ROLES.DONOR
  const submitting = createDonation.isPending || subscribe.isPending

  function pickTier(tier) {
    setChoice(tier.id)
    setAmount(plain(tier.amount))
    setError('')
  }

  function pickOther() {
    setChoice(OTHER)
    setAmount('')
    setError('')
  }

  async function onSubmit(e) {
    e.preventDefault()
    setFormError('')
    const problem = validateDonationAmount(amount, campaign.minDonation)
    if (problem) {
      setError(problem)
      return
    }
    const input = { campaignId: campaign.id, amount: amount.trim(), isAnonymous: anonymous }
    if (choice !== OTHER) input.tierId = choice
    try {
      const result = monthly ? (await subscribe.mutateAsync(input)).donation : await createDonation.mutateAsync(input)
      setDonation(result)
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      if (fields.amount) setError(fields.amount)
      else if (Object.keys(fields).length) setFormError(Object.values(fields)[0])
      else {
        setFormError(err.message)
        toast.error(err.message)
      }
    }
  }

  const heading = <h2 className="text-xl">Make a donation</h2>

  if (!accepting) {
    return (
      <section aria-label="Donate" className="space-y-2">
        {heading}
        <p className="rounded bg-neutral-50 p-3 text-sm text-neutral-700">
          This campaign is {statusLabel(campaign.status).toLowerCase()} and is not accepting donations.
        </p>
      </section>
    )
  }

  if (isAuthenticated && !isDonor) {
    return (
      <section aria-label="Donate" className="space-y-3">
        {heading}
        <TierList tiers={campaign.tiers} />
        <p className="rounded bg-neutral-50 p-3 text-sm text-neutral-700">
          Only donor accounts can donate. You are signed in as {ROLE_LABELS[user.role]}.
        </p>
      </section>
    )
  }

  return (
    <section aria-label="Donate" className="space-y-4">
      {heading}
      <form onSubmit={onSubmit} noValidate className="space-y-4">
        {campaign.tiers.length > 0 && (
          <fieldset className="space-y-2">
            <legend className="mb-1 text-sm font-medium text-neutral-900">Choose an amount</legend>
            {campaign.tiers.map((t) => (
              <TierCard key={t.id} tier={t} name="tier" selected={choice === t.id} onSelect={pickTier} disabled={submitting} />
            ))}
            <label className="flex cursor-pointer items-center gap-3 rounded border border-neutral-200 p-3 hover:bg-neutral-50">
              <input type="radio" name="tier" checked={choice === OTHER} onChange={pickOther} disabled={submitting} className="h-4 w-4 accent-primary-600" />
              <span className="font-medium text-neutral-900">Other amount</span>
            </label>
          </fieldset>
        )}

        <TextField
          label="Amount (₹)"
          required
          inputMode="decimal"
          autoComplete="off"
          value={amount}
          onChange={(e) => {
            setAmount(e.target.value)
            setError('')
          }}
          readOnly={choice !== OTHER}
          disabled={submitting}
          error={error}
          hint={`Minimum ${formatINR(campaign.minDonation)}`}
        />

        <div className="space-y-2">
          <label className="flex items-center gap-2 text-sm text-neutral-900">
            <input type="checkbox" checked={anonymous} onChange={(e) => setAnonymous(e.target.checked)} className="h-4 w-4 accent-primary-600" />
            Give anonymously
          </label>
          <label className="flex items-center gap-2 text-sm text-neutral-900">
            <input type="checkbox" checked={monthly} onChange={(e) => setMonthly(e.target.checked)} className="h-4 w-4 accent-primary-600" />
            Make this a monthly gift
          </label>
          {monthly && <p className="text-sm text-neutral-500">Each month we email you a link to pay. You can cancel any time from My donations.</p>}
        </div>

        {formError && (
          <p role="alert" className="rounded border border-danger/30 bg-danger/10 p-3 text-sm text-neutral-900">
            {formError}
          </p>
        )}

        {isAuthenticated ? (
          <Button type="submit" loading={submitting} className="w-full">
            {monthly ? 'Give monthly' : 'Donate now'}
          </Button>
        ) : (
          <Link to="/login" state={{ from: `/campaigns/${campaign.id}` }} className="block">
            <Button className="w-full">Log in to donate</Button>
          </Link>
        )}
      </form>

      {donation && <CheckoutDialog donation={donation} open onClose={() => setDonation(null)} />}
    </section>
  )
}

/** "500.00" -> "500", "250.50" -> "250.5": what a person would type. */
function plain(value) {
  const n = Number(value)
  return Number.isFinite(n) ? String(n) : ''
}

function TierList({ tiers }) {
  if (tiers.length === 0) return null
  return (
    <ul className="space-y-2">
      {tiers.map((t) => (
        <li key={t.id} className="rounded border border-neutral-200 p-3">
          <div className="flex items-baseline justify-between gap-2">
            <span className="font-medium text-neutral-900">{t.label}</span>
            <span className="font-semibold text-neutral-900 tabular">{formatINR(t.amount)}</span>
          </div>
          {t.impactText && <p className="mt-1 text-sm text-neutral-500">{t.impactText}</p>}
        </li>
      ))}
    </ul>
  )
}
