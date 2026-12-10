import { useState } from 'react'
import clsx from 'clsx'
import { Undo2, WalletCards } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextArea } from '../../components/common/Field'
import Modal from '../../components/common/Modal'
import Pagination from '../../components/common/Pagination'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import { useAdminDonations, useRefundDonation } from '../../../controllers/useDashboards'
import { useToast } from '../../../context/ToastContext'
import { fieldErrorsFromApi } from '../../../utils/validators'
import { formatDate, formatINR } from '../../../utils/format'

const TABS = [
  { value: '', label: 'All' },
  { value: 'success', label: 'Success' },
  { value: 'initiated', label: 'Initiated' },
  { value: 'failed', label: 'Failed' },
  { value: 'refunded', label: 'Refunded' },
]

function RefundDialog({ donation, onClose }) {
  const toast = useToast()
  const refund = useRefundDonation()
  const [reason, setReason] = useState('')
  const [error, setError] = useState('')

  async function onConfirm() {
    if (!reason.trim()) {
      setError('Reason is required')
      return
    }
    try {
      await refund.mutateAsync({ id: donation.id, reason: reason.trim() })
      toast.success(`Donation ${donation.receiptNo ?? ''} was refunded.`.replace('  ', ' '))
      onClose()
    } catch (err) {
      const fields = fieldErrorsFromApi(err)
      if (fields.reason) setError(fields.reason)
      else toast.error(err.message)
    }
  }

  return (
    <Modal
      open
      onClose={onClose}
      title="Refund this donation?"
      dismissible={!refund.isPending}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={refund.isPending}>
            Keep it
          </Button>
          <Button variant="danger" loading={refund.isPending} onClick={onConfirm}>
            Refund {formatINR(donation.amount)}
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <p className="text-sm text-neutral-700">
          {formatINR(donation.amount)} from {donation.donor?.name} to <strong>{donation.campaign?.title}</strong> will be returned. The campaign total goes down and its allocations are reversed. This is recorded in the audit trail.
        </p>
        <TextArea
          label="Reason (kept in the audit trail)"
          required
          rows={3}
          value={reason}
          error={error}
          onChange={(e) => {
            setReason(e.target.value)
            setError('')
          }}
        />
      </div>
    </Modal>
  )
}

/** All donations on the platform with a refund action (FR-4.9). */
export default function AdminDonationsPage() {
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const [target, setTarget] = useState(null)
  const query = useAdminDonations({ status, page })

  function pick(v) {
    setStatus(v)
    setPage(1)
  }

  return (
    <div className="space-y-6">
      <header>
        <h1>Donations</h1>
        <p className="mt-1 text-neutral-700">Every donation on the platform. Refund a successful donation if needed.</p>
      </header>

      <Card padding="lg" className="space-y-4">
        <div role="tablist" aria-label="Filter by status" className="flex flex-wrap gap-2">
          {TABS.map((t) => (
            <button
              key={t.value || 'all'}
              role="tab"
              type="button"
              aria-selected={status === t.value}
              onClick={() => pick(t.value)}
              className={clsx(
                'rounded-full border px-3 py-1 text-sm font-medium',
                status === t.value ? 'border-primary-600 bg-primary-600 text-white' : 'border-neutral-200 bg-white text-neutral-700 hover:bg-neutral-50',
              )}
            >
              {t.label}
            </button>
          ))}
        </div>

        {query.isLoading && (
          <div className="space-y-2" aria-label="Loading donations">
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-12 w-full" />
            ))}
          </div>
        )}
        {query.isError && <ErrorMessage message={query.error?.message} onRetry={query.refetch} />}
        {query.isSuccess && query.data.items.length === 0 && (
          <EmptyState icon={WalletCards} title="No donations here" description="Donations with this status will appear in this list." />
        )}
        {query.isSuccess && query.data.items.length > 0 && (
          <>
            <div className="overflow-x-auto">
              <table className="w-full min-w-[36rem] text-left text-sm">
                <caption className="sr-only">Donations, newest first</caption>
                <thead className="text-neutral-500">
                  <tr>
                    <th scope="col" className="py-2 pr-3 font-medium">Date</th>
                    <th scope="col" className="py-2 pr-3 font-medium">Donor</th>
                    <th scope="col" className="py-2 pr-3 font-medium">Campaign</th>
                    <th scope="col" className="py-2 pr-3 text-right font-medium">Amount</th>
                    <th scope="col" className="py-2 pr-3 font-medium">Status</th>
                    <th scope="col" className="py-2"><span className="sr-only">Actions</span></th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-neutral-200">
                  {query.data.items.map((d) => (
                    <tr key={d.id} className="align-top">
                      <td className="whitespace-nowrap py-3 pr-3">{formatDate(d.paidAt ?? d.createdAt)}</td>
                      <td className="py-3 pr-3">
                        <span className="block font-medium text-neutral-900">{d.donor?.name}</span>
                        <span className="block text-xs text-neutral-500">{d.donor?.email}</span>
                      </td>
                      <td className="max-w-[11rem] py-3 pr-3">
                        <span className="block truncate">{d.campaign?.title}</span>
                        {d.receiptNo && <span className="block text-xs text-neutral-500 tabular">{d.receiptNo}</span>}
                      </td>
                      <td className="whitespace-nowrap py-3 pr-3 text-right font-medium tabular">{formatINR(d.amount)}</td>
                      <td className="py-3 pr-3">
                        <StatusChip entity="donation" value={d.status} />
                      </td>
                      <td className="py-3 text-right">
                        {d.status === 'success' && (
                          <Button variant="secondary" size="sm" onClick={() => setTarget(d)} aria-label={`Refund ${formatINR(d.amount)} from ${d.donor?.name}`}>
                            <Undo2 className="h-3.5 w-3.5" aria-hidden="true" />
                            Refund
                          </Button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Pagination page={query.data.meta.page} totalPages={query.data.meta.total_pages} onPageChange={setPage} />
          </>
        )}
      </Card>

      {target && <RefundDialog donation={target} onClose={() => setTarget(null)} />}
    </div>
  )
}
