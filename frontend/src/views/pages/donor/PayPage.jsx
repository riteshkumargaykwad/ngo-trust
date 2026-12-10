import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { SearchX } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import CheckoutDialog from '../../components/donation/CheckoutDialog'
import { useDonation } from '../../../controllers/useDonation'
import { isPayable } from '../../../models/donation'
import { formatINR } from '../../../utils/format'

/**
 * Finishes an unpaid donation: the link in the monthly-gift email and "Complete payment" in My
 * donations both land here (/pay/:donationId).
 */
export default function PayPage() {
  const { donationId } = useParams()
  const query = useDonation(donationId)
  const [pay, setPay] = useState(null) // the donation being paid; kept even after it turns paid, so the dialog can show the receipt

  if (query.isLoading) return <Skeleton className="h-40 w-full" aria-label="Loading donation" />
  if (query.isError) {
    if (query.error?.status === 404) {
      return (
        <EmptyState
          icon={SearchX}
          title="Donation not found"
          description="This donation does not exist, or it belongs to another account."
          action={
            <Link to="/donations">
              <Button>My donations</Button>
            </Link>
          }
        />
      )
    }
    return <ErrorMessage message={query.error?.message} onRetry={query.refetch} />
  }

  const d = query.data
  const payable = isPayable(d)
  return (
    <div className="mx-auto max-w-xl space-y-4">
      <h1>Complete your donation</h1>
      <Card padding="lg" className="space-y-4">
        <dl className="grid grid-cols-2 gap-2 text-sm">
          <dt className="text-neutral-500">Campaign</dt>
          <dd className="text-right font-medium text-neutral-900">{d.campaign?.title}</dd>
          <dt className="text-neutral-500">Amount</dt>
          <dd className="text-right text-lg font-semibold text-neutral-900 tabular">{formatINR(d.amount)}</dd>
          <dt className="text-neutral-500">Status</dt>
          <dd className="text-right">
            <StatusChip entity="donation" value={d.status} />
          </dd>
        </dl>
        {d.status === 'failed' && d.failureReason && <p className="text-sm text-neutral-700">{d.failureReason}</p>}
        {payable && <Button onClick={() => setPay(d)}>Pay {formatINR(d.amount)}</Button>}
        {d.status === 'success' && <p className="text-sm text-neutral-700">This donation is already paid. Thank you! Your receipt is in My donations.</p>}
        {d.status === 'refunded' && <p className="text-sm text-neutral-700">This donation was refunded.</p>}
        <Link to="/donations" className="inline-block text-sm">
          Back to My donations
        </Link>
      </Card>
      {pay && <CheckoutDialog donation={pay} open onClose={() => setPay(null)} />}
    </div>
  )
}
