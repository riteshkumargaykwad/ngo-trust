import { useState } from 'react'
import { Link } from 'react-router-dom'
import { FilePlus2, Pencil, Upload } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import FileUpload from '../../components/common/FileUpload'
import { SelectField } from '../../components/common/Field'
import Skeleton from '../../components/common/Skeleton'
import DashboardHeader from '../../components/dashboard/DashboardHeader'
import NgoInsights from '../../components/dashboard/NgoInsights'
import StatusChip from '../../components/common/StatusChip'
import { useMyCampaigns, usePublishCampaign } from '../../../controllers/useCampaigns'
import { useMyNgo, useUploadDocument } from '../../../controllers/useMyNgo'
import { useToast } from '../../../context/ToastContext'
import { DOC_TYPES, docTypeLabel } from '../../../models/ngo'
import { formatBytes, formatDate, formatINR } from '../../../utils/format'

const STATUS_COPY = {
  pending: 'Your NGO is waiting for review. We will email you when an administrator has made a decision. Uploading your registration documents helps the review go faster.',
  verified: 'Your NGO is verified. You can create and publish campaigns.',
  rejected: 'Your NGO was not approved yet. Read the reason below, fix the details and submit again.',
  suspended: 'Your NGO is suspended. Please contact an administrator.',
}

function DocumentsCard({ ngo }) {
  const toast = useToast()
  const upload = useUploadDocument()
  const [file, setFile] = useState(null)
  const [docType, setDocType] = useState('registration_certificate')
  const canUpload = ngo.status === 'pending' || ngo.status === 'rejected'

  async function onUpload() {
    try {
      await upload.mutateAsync({ ngoId: ngo.id, file, docType })
      toast.success('Document uploaded.')
      setFile(null)
    } catch (err) {
      toast.error(err.message)
    }
  }

  return (
    <Card as="section" padding="lg" aria-labelledby="docs-title">
      <h2 id="docs-title" className="text-xl">
        Registration documents
      </h2>
      {ngo.documents.length === 0 ? (
        <p className="mt-2 text-sm text-neutral-500">No documents uploaded yet.</p>
      ) : (
        <ul className="mt-3 divide-y divide-neutral-200">
          {ngo.documents.map((d) => (
            <li key={d.id} className="flex flex-wrap items-baseline justify-between gap-2 py-2 text-sm">
              <span>
                <span className="font-medium text-neutral-900">{docTypeLabel(d.docType)}</span>
                <span className="text-neutral-500"> · {d.fileName}</span>
              </span>
              <span className="text-neutral-500">
                {formatBytes(d.sizeBytes)} · {formatDate(d.uploadedAt)}
              </span>
            </li>
          ))}
        </ul>
      )}
      {canUpload && (
        <div className="mt-4 space-y-3 border-t border-neutral-200 pt-4">
          <SelectField label="Document type" value={docType} onChange={(e) => setDocType(e.target.value)} options={DOC_TYPES} />
          <FileUpload label="File" file={file} onSelect={setFile} onClear={() => setFile(null)} disabled={upload.isPending} />
          <Button onClick={onUpload} disabled={!file} loading={upload.isPending}>
            <Upload className="h-4 w-4" aria-hidden="true" />
            Upload document
          </Button>
        </div>
      )}
    </Card>
  )
}

function CampaignsCard({ ngo }) {
  const toast = useToast()
  const campaigns = useMyCampaigns()
  const publish = usePublishCampaign()
  const verified = ngo.status === 'verified'

  async function onPublish(id) {
    try {
      await publish.mutateAsync(id)
      toast.success('Campaign published.')
    } catch (err) {
      toast.error(err.message)
    }
  }

  return (
    <Card as="section" padding="lg" aria-labelledby="campaigns-title">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="campaigns-title" className="text-xl">
          Your campaigns
        </h2>
        {verified ? (
          <Link to="/ngo/campaigns/new">
            <Button size="sm">
              <FilePlus2 className="h-4 w-4" aria-hidden="true" />
              New campaign
            </Button>
          </Link>
        ) : (
          <Button size="sm" disabled title="Available once your NGO is verified">
            <FilePlus2 className="h-4 w-4" aria-hidden="true" />
            New campaign
          </Button>
        )}
      </div>
      {!verified && <p className="mt-2 text-sm text-neutral-500">You can create campaigns once your NGO is verified.</p>}

      <div className="mt-4">
        {campaigns.isLoading && <Skeleton className="h-16 w-full" />}
        {campaigns.isError && <ErrorMessage message={campaigns.error?.message} onRetry={campaigns.refetch} />}
        {campaigns.isSuccess && campaigns.data.items.length === 0 && (
          <EmptyState title="No campaigns yet" description={verified ? 'Create your first campaign to start raising funds.' : 'Campaigns you create will be listed here.'} />
        )}
        {campaigns.isSuccess && campaigns.data.items.length > 0 && (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[34rem] text-left text-sm">
              <caption className="sr-only">Your campaigns</caption>
              <thead className="sticky top-0 border-b border-neutral-200 bg-white text-neutral-500">
                <tr>
                  <th scope="col" className="py-2 pr-3 font-medium">Campaign</th>
                  <th scope="col" className="py-2 pr-3 font-medium">Status</th>
                  <th scope="col" className="py-2 pr-3 text-right font-medium">Raised</th>
                  <th scope="col" className="py-2 pr-3 font-medium">Ends</th>
                  <th scope="col" className="py-2 text-right font-medium">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-neutral-200">
                {campaigns.data.items.map((c) => (
                  <tr key={c.id}>
                    <td className="py-3 pr-3">
                      <Link to={`/campaigns/${c.id}`}>{c.title}</Link>
                    </td>
                    <td className="py-3 pr-3">
                      <StatusChip entity="campaign" value={c.status} />
                    </td>
                    <td className="py-3 pr-3 text-right tabular">
                      {formatINR(c.raisedAmount)} <span className="text-neutral-500">/ {formatINR(c.targetAmount)}</span>
                    </td>
                    <td className="py-3 pr-3">{formatDate(c.endDate)}</td>
                    <td className="py-3 text-right">
                      <div className="flex justify-end gap-2">
                        {(c.status === 'draft' || c.status === 'active') && (
                          <Link to={`/ngo/campaigns/${c.id}/edit`} aria-label={`Edit ${c.title}`}>
                            <Button variant="secondary" size="sm">
                              <Pencil className="h-3 w-3" aria-hidden="true" />
                              Edit
                            </Button>
                          </Link>
                        )}
                        {c.status === 'draft' && (
                          <Button size="sm" loading={publish.isPending && publish.variables === c.id} onClick={() => onPublish(c.id)} aria-label={`Publish ${c.title}`}>
                            Publish
                          </Button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </Card>
  )
}

/** NGO admin home: verification status, documents and campaigns. */
export default function NgoDashboardPage() {
  const ngoQuery = useMyNgo()

  if (ngoQuery.isLoading) return <Skeleton className="h-40 w-full" />
  if (ngoQuery.isError) return <ErrorMessage message={ngoQuery.error?.message} onRetry={ngoQuery.refetch} />

  const ngo = ngoQuery.data
  if (!ngo) {
    return (
      <div className="space-y-6">
        <h1>Welcome</h1>
        <Card>
          <EmptyState
            title="Register your NGO to get started"
            description="Tell us about your organization and upload its registration documents. An administrator will review them, then you can create campaigns."
            action={
              <Link to="/ngo/register">
                <Button>Register your NGO</Button>
              </Link>
            }
          />
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <DashboardHeader
        eyebrow="NGO dashboard"
        title={ngo.name}
        subtitle={ngo.status === 'verified' ? 'Run your campaigns, watch donations arrive and keep your supporters informed.' : 'Complete your verification to start fundraising.'}
      />

      {ngo.status === 'verified' && <NgoInsights />}

      <Card as="section" padding="lg" aria-labelledby="status-title">
        <div className="flex flex-wrap items-center gap-3">
          <h2 id="status-title" className="text-xl">
            Verification status
          </h2>
          <StatusChip entity="ngo" value={ngo.status} />
        </div>
        <p className="mt-2 text-sm text-neutral-700">{STATUS_COPY[ngo.status]}</p>
        {ngo.status === 'rejected' && ngo.reviewNote && (
          <div role="note" className="mt-3 rounded border border-danger/30 bg-danger/10 p-3 text-sm text-neutral-900">
            <p className="font-medium">Reason from the reviewer</p>
            <p className="mt-1">{ngo.reviewNote}</p>
          </div>
        )}
        {(ngo.status === 'pending' || ngo.status === 'rejected') && (
          <div className="mt-4">
            <Link to="/ngo/register">
              <Button variant="secondary" size="sm">
                {ngo.status === 'rejected' ? 'Edit details and resubmit' : 'Edit details'}
              </Button>
            </Link>
          </div>
        )}
      </Card>

      <DocumentsCard ngo={ngo} />
      <CampaignsCard ngo={ngo} />
    </div>
  )
}
