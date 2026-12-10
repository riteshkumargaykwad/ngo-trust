import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Download, ExternalLink, HandHeart } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import Modal from '../../components/common/Modal'
import Pagination from '../../components/common/Pagination'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import { useCancelSubscription, useMyDonations, useSubscriptions, openReceipt, saveReceipt } from '../../../controllers/useDonation'
import { useToast } from '../../../context/ToastContext'
import { hasReceipt } from '../../../models/donation'
import { formatDate, formatINR } from '../../../utils/format'

function ListSkeleton() {
  return (
    <div className="space-y-2" aria-label="Loading donations">
      {[0, 1, 2].map((i) => (
        <Skeleton key={i} className="h-12 w-full" />
      ))}
    </div>
  )
}

function ReceiptButton({ donation }) {
  const toast = useToast()
  const [busy, setBusy] = useState('')
  async function onAction(mode) {
    setBusy(mode)
    try {
      if (mode === 'open') await openReceipt(donation)
      else await saveReceipt(donation)
    } catch (err) {
      toast.error(err.message || 'We could not open the receipt. Please try again.')
    } finally {
      setBusy('')
    }
  }
  return (
    <div className="inline-flex items-center justify-end gap-1.5">
      <Button
        variant="ghost"
        size="sm"
        loading={busy === 'open'}
        disabled={Boolean(busy)}
        onClick={() => onAction('open')}
        aria-label={`View receipt ${donation.receiptNo}`}
      >
        <ExternalLink className="h-3.5 w-3.5" aria-hidden="true" />
        View
      </Button>
      <Button
        variant="secondary"
        size="sm"
        loading={busy === 'save'}
        disabled={Boolean(busy)}
        onClick={() => onAction('save')}
        aria-label={`Download receipt ${donation.receiptNo}`}
      >
        <Download className="h-4 w-4" aria-hidden="true" />
        Receipt
      </Button>
    </div>
  )
}

function DonationRow({ donation: d }) {
  return (
    <tr className="border-t border-neutral-200 align-top">
      <td className="px-3 py-3 whitespace-nowrap">{formatDate(d.paidAt ?? d.createdAt)}</td>
      <td className="min-w-[14rem] px-3 py-3">
        {d.campaign ? (
          <Link to={`/campaigns/${d.campaign.id}`} className="font-medium">
            {d.campaign.title}
          </Link>
        ) : (
          '—'
        )}
        {d.campaign?.ngoName && <span className="block text-xs text-neutral-500">{d.campaign.ngoName}</span>}
        <span className="mt-1 flex flex-wrap gap-1 text-xs text-neutral-500">
          {d.type === 'recurring' && <span>Monthly gift</span>}
          {d.isAnonymous && <span>Anonymous</span>}
          {d.receiptNo && <span className="tabular">Receipt {d.receiptNo}</span>}
        </span>
      </td>
      <td className="px-3 py-3 text-right font-medium text-neutral-900 tabular whitespace-nowrap">{formatINR(d.amount)}</td>
      <td className="px-3 py-3">
        <StatusChip entity="donation" value={d.status} />
        {d.status === 'failed' && d.failureReason && <span className="mt-1 block text-xs text-neutral-500">{d.failureReason}</span>}
      </td>
      <td className="px-3 py-3 text-right whitespace-nowrap">
        {hasReceipt(d) && <ReceiptButton donation={d} />}
        {(d.status === 'initiated' || d.status === 'failed') && (
          <Link to={`/pay/${d.id}`}>
            <Button size="sm">Complete payment</Button>
          </Link>
        )}
      </td>
    </tr>
  )
}

function DonationsTable() {
  const [page, setPage] = useState(1)
  const query = useMyDonations(page)

  if (query.isLoading) return <ListSkeleton />
  if (query.isError) return <ErrorMessage message={query.error?.message} onRetry={query.refetch} />
  const { items, meta } = query.data
  if (items.length === 0 && page === 1) {
    return (
      <EmptyState
        icon={HandHeart}
        title="You have not made a donation yet"
        description="When you donate, it appears here with its receipt and status."
        action={
          <Link to="/">
            <Button>Browse campaigns</Button>
          </Link>
        }
      />
    )
  }
  return (
    <div className="space-y-4">
      <div className="overflow-x-auto">
        <table className="w-full min-w-[40rem] text-left text-sm">
          <caption className="sr-only">Your donations, newest first</caption>
          <thead className="text-neutral-500">
            <tr>
              <th scope="col" className="px-3 py-2 font-medium">
                Date
              </th>
              <th scope="col" className="px-3 py-2 font-medium">
                Campaign
              </th>
              <th scope="col" className="px-3 py-2 text-right font-medium">
                Amount
              </th>
              <th scope="col" className="px-3 py-2 font-medium">
                Status
              </th>
              <th scope="col" className="px-3 py-2">
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {items.map((d) => (
              <DonationRow key={d.id} donation={d} />
            ))}
          </tbody>
        </table>
      </div>
      <Pagination page={meta.page} totalPages={meta.total_pages} onPageChange={setPage} />
    </div>
  )
}

function MonthlyGifts() {
  const toast = useToast()
  const query = useSubscriptions()
  const cancel = useCancelSubscription()
  const [target, setTarget] = useState(null)

  async function onConfirm() {
    try {
      await cancel.mutateAsync(target.id)
      toast.success('Your monthly gift was cancelled.')
      setTarget(null)
    } catch (err) {
      toast.error(err.message)
    }
  }

  if (query.isLoading) return <Skeleton className="h-12 w-full" />
  if (query.isError) return <ErrorMessage message={query.error?.message} onRetry={query.refetch} />
  if (query.data.length === 0) {
    return <p className="text-sm text-neutral-500">You have no monthly gifts. Tick “Make this a monthly gift” when you donate to start one.</p>
  }
  return (
    <>
      <ul className="divide-y divide-neutral-200">
        {query.data.map((s) => (
          <li key={s.id} className="flex items-center justify-between gap-3 py-3">
            <div className="min-w-0 flex-1">
              <Link to={`/campaigns/${s.campaign?.id}`} className="font-medium">
                {s.campaign?.title}
              </Link>
              <p className="text-sm text-neutral-500">
                <span className="tabular">{formatINR(s.amount)}</span> every month
                {s.status === 'active' && <> · next payment link on {formatDate(s.nextChargeAt)}</>}
              </p>
            </div>
            <div className="flex shrink-0 items-center gap-3">
              <StatusChip entity="subscription" value={s.status} />
              {s.status !== 'cancelled' && (
                <Button variant="secondary" size="sm" onClick={() => setTarget(s)} aria-label={`Cancel monthly gift to ${s.campaign?.title}`}>
                  Cancel
                </Button>
              )}
            </div>
          </li>
        ))}
      </ul>
      <Modal
        open={Boolean(target)}
        onClose={() => setTarget(null)}
        title="Cancel this monthly gift?"
        footer={
          <>
            <Button variant="secondary" onClick={() => setTarget(null)}>
              Keep it
            </Button>
            <Button variant="danger" loading={cancel.isPending} onClick={onConfirm}>
              Cancel monthly gift
            </Button>
          </>
        }
      >
        <p className="text-sm text-neutral-700">
          We will stop sending payment links for {target ? formatINR(target.amount) : ''} to {target?.campaign?.title}. Payments you already made stay as they are.
        </p>
      </Modal>
    </>
  )
}

/** The donor's own donations with receipts, and their monthly gifts (FR-4.7). */
export default function MyDonationsPage() {
  return (
    <div className="space-y-6">
      <header>
        <h1>My donations</h1>
        <p className="mt-1 text-neutral-700">Every donation you made, with its receipt.</p>
      </header>
      <Card padding="lg">
        <DonationsTable />
      </Card>
      <Card padding="lg">
        <h2 className="mb-2 text-xl">Monthly gifts</h2>
        <MonthlyGifts />
      </Card>
    </div>
  )
}
