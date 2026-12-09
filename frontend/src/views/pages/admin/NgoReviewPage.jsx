import { useState } from 'react'
import { Check, ExternalLink, FileText, X } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import { TextArea } from '../../components/common/Field'
import Modal from '../../components/common/Modal'
import Pagination from '../../components/common/Pagination'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import { useAdminNgos, useApproveNgo, useRejectNgo } from '../../../controllers/useAdminQueue'
import { useToast } from '../../../context/ToastContext'
import { docTypeLabel } from '../../../models/ngo'
import { fetchDocumentObjectUrl } from '../../../services/ngoService'
import { formatBytes, formatDate } from '../../../utils/format'
import { fieldErrorsFromApi } from '../../../utils/validators'

const TABS = [
  { value: 'pending', label: 'Pending' },
  { value: 'verified', label: 'Verified' },
  { value: 'rejected', label: 'Rejected' },
]

function Detail({ label, value }) {
  if (!value) return null
  return (
    <>
      <dt className="text-neutral-500">{label}</dt>
      <dd className="break-words text-neutral-900">{value}</dd>
    </>
  )
}

function NgoReviewCard({ ngo, onApprove, onReject }) {
  const toast = useToast()
  const [opening, setOpening] = useState('')

  async function view(doc) {
    setOpening(doc.id)
    try {
      const url = await fetchDocumentObjectUrl(doc.downloadUrl)
      window.open(url, '_blank', 'noopener')
    } catch (err) {
      toast.error(err.message)
    } finally {
      setOpening('')
    }
  }

  return (
    <Card as="article" padding="lg" aria-label={ngo.name}>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="text-xl">{ngo.name}</h2>
        <StatusChip entity="ngo" value={ngo.status} />
      </div>
      <dl className="mt-3 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
        <Detail label="Registration no." value={ngo.registrationNo} />
        <Detail label="80G no." value={ngo.tax80gNo} />
        <Detail label="Owner" value={ngo.owner ? `${ngo.owner.name} (${ngo.owner.email})` : ''} />
        <Detail label="Location" value={[ngo.city, ngo.state].filter(Boolean).join(', ')} />
        <Detail label="Website" value={ngo.website} />
        <Detail label="Submitted" value={ngo.createdAt ? formatDate(ngo.createdAt) : ''} />
        <Detail label="About" value={ngo.description} />
        {ngo.status === 'rejected' && <Detail label="Rejection reason" value={ngo.reviewNote} />}
      </dl>

      <h3 className="mt-4 text-sm font-semibold text-neutral-900">Documents</h3>
      {ngo.documents.length === 0 ? (
        <p className="mt-1 text-sm text-neutral-500">No documents uploaded.</p>
      ) : (
        <ul className="mt-1 divide-y divide-neutral-200">
          {ngo.documents.map((d) => (
            <li key={d.id} className="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
              <span className="flex items-center gap-2">
                <FileText className="h-4 w-4 text-neutral-500" aria-hidden="true" />
                <span className="font-medium text-neutral-900">{docTypeLabel(d.docType)}</span>
                <span className="text-neutral-500">
                  {d.fileName} · {formatBytes(d.sizeBytes)}
                </span>
              </span>
              <Button variant="secondary" size="sm" loading={opening === d.id} onClick={() => view(d)} aria-label={`View ${docTypeLabel(d.docType)} document`}>
                <ExternalLink className="h-3 w-3" aria-hidden="true" />
                View
              </Button>
            </li>
          ))}
        </ul>
      )}

      {ngo.status === 'pending' && (
        <div className="mt-4 flex flex-wrap gap-3 border-t border-neutral-200 pt-4">
          <Button onClick={() => onApprove(ngo)}>
            <Check className="h-4 w-4" aria-hidden="true" />
            Approve
          </Button>
          <Button variant="danger" onClick={() => onReject(ngo)}>
            <X className="h-4 w-4" aria-hidden="true" />
            Reject
          </Button>
        </div>
      )}
    </Card>
  )
}

/** NGO review queue for platform admins (FR-2.3 to FR-2.5). */
export default function NgoReviewPage() {
  const toast = useToast()
  const [status, setStatus] = useState('pending')
  const [page, setPage] = useState(1)
  const queue = useAdminNgos(status, page)
  const approve = useApproveNgo()
  const reject = useRejectNgo()

  const [approving, setApproving] = useState(null)
  const [rejecting, setRejecting] = useState(null)
  const [reason, setReason] = useState('')
  const [reasonError, setReasonError] = useState('')

  function changeTab(value) {
    setStatus(value)
    setPage(1)
  }

  async function confirmApprove() {
    try {
      await approve.mutateAsync(approving.id)
      toast.success(`${approving.name} is now verified.`)
      setApproving(null)
    } catch (err) {
      toast.error(err.message)
    }
  }

  function openReject(ngo) {
    setRejecting(ngo)
    setReason('')
    setReasonError('')
  }

  async function confirmReject() {
    const text = reason.trim()
    if (text.length < 3) {
      setReasonError(text ? 'Give a reason of at least 3 characters' : 'A reason is required, so the NGO knows what to fix')
      return
    }
    try {
      await reject.mutateAsync({ id: rejecting.id, reason: text })
      toast.success(`${rejecting.name} was rejected. The owner was told why.`)
      setRejecting(null)
    } catch (err) {
      const f = fieldErrorsFromApi(err)
      if (f.reason) setReasonError(f.reason)
      else toast.error(err.message)
    }
  }

  const items = queue.data?.items ?? []
  const meta = queue.data?.meta

  return (
    <div className="space-y-6">
      <h1>NGO review</h1>

      <div role="group" aria-label="Filter by status" className="flex flex-wrap gap-2">
        {TABS.map((t) => (
          <Button key={t.value} variant={status === t.value ? 'primary' : 'secondary'} size="sm" aria-pressed={status === t.value} onClick={() => changeTab(t.value)}>
            {t.label}
          </Button>
        ))}
      </div>

      {queue.isLoading && <Skeleton className="h-48 w-full" />}
      {queue.isError && <ErrorMessage message={queue.error?.message} onRetry={queue.refetch} />}
      {queue.isSuccess && items.length === 0 && (
        <Card>
          <EmptyState title={status === 'pending' ? 'No NGOs are waiting for review' : `No ${status} NGOs`} description="New registrations will appear here." />
        </Card>
      )}
      <div className="space-y-4">
        {items.map((n) => (
          <NgoReviewCard key={n.id} ngo={n} onApprove={setApproving} onReject={openReject} />
        ))}
      </div>
      <Pagination page={page} totalPages={meta?.total_pages} onPageChange={setPage} />

      <Modal
        open={Boolean(approving)}
        onClose={() => setApproving(null)}
        title="Approve this NGO?"
        footer={
          <>
            <Button variant="secondary" onClick={() => setApproving(null)} disabled={approve.isPending}>
              Cancel
            </Button>
            <Button onClick={confirmApprove} loading={approve.isPending}>
              Approve NGO
            </Button>
          </>
        }
      >
        <p className="text-sm text-neutral-700">
          <strong>{approving?.name}</strong> will get a verified badge and will be able to create campaigns. The owner is told by email.
        </p>
      </Modal>

      <Modal
        open={Boolean(rejecting)}
        onClose={() => setRejecting(null)}
        title="Reject this NGO?"
        footer={
          <>
            <Button variant="secondary" onClick={() => setRejecting(null)} disabled={reject.isPending}>
              Cancel
            </Button>
            <Button variant="danger" onClick={confirmReject} loading={reject.isPending}>
              Reject NGO
            </Button>
          </>
        }
      >
        <p className="mb-3 text-sm text-neutral-700">
          Tell <strong>{rejecting?.name}</strong> what to fix. They can correct the details and submit again.
        </p>
        <TextArea
          label="Reason"
          required
          rows={4}
          value={reason}
          error={reasonError}
          onChange={(e) => {
            setReason(e.target.value)
            setReasonError('')
          }}
        />
      </Modal>
    </div>
  )
}
