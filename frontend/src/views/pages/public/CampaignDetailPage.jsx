import { Link, useParams } from 'react-router-dom'
import { ArrowLeft, ImageOff, SearchX } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import VerifiedBadge from '../../components/common/VerifiedBadge'
import ProgressBar from '../../components/campaign/ProgressBar'
import { useAuth } from '../../../controllers/useAuth'
import { useCampaignDetail, usePublishCampaign } from '../../../controllers/useCampaigns'
import { useMyNgo } from '../../../controllers/useMyNgo'
import { useToast } from '../../../context/ToastContext'
import { ROLES } from '../../../models/user'
import { daysLeftLabel, formatDate, formatINR } from '../../../utils/format'

function DetailSkeleton() {
  return (
    <div className="space-y-4" aria-label="Loading campaign">
      <Skeleton className="h-64 w-full" />
      <Skeleton className="h-8 w-2/3" />
      <Skeleton className="h-4 w-1/3" />
    </div>
  )
}

export default function CampaignDetailPage() {
  const { id } = useParams()
  const toast = useToast()
  const { user } = useAuth()
  const isNgoAdmin = user?.role === ROLES.NGO_ADMIN
  const query = useCampaignDetail(id)
  const myNgo = useMyNgo(isNgoAdmin)
  const publish = usePublishCampaign()

  if (query.isLoading) return <DetailSkeleton />
  if (query.isError) {
    if (query.error?.status === 404) {
      return (
        <EmptyState
          icon={SearchX}
          title="Campaign not found"
          description="This campaign does not exist, or it has not been published yet."
          action={
            <Link to="/">
              <Button>Browse campaigns</Button>
            </Link>
          }
        />
      )
    }
    return <ErrorMessage message={query.error?.message} onRetry={query.refetch} />
  }

  const c = query.data
  const isOwner = isNgoAdmin && myNgo.data && c.ngo && myNgo.data.id === c.ngo.id

  async function onPublish() {
    try {
      await publish.mutateAsync(c.id)
      toast.success('Your campaign is now live.')
    } catch (err) {
      toast.error(err.message)
    }
  }

  return (
    <article className="space-y-6">
      <Link to="/" className="inline-flex items-center gap-1 text-sm">
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        All campaigns
      </Link>

      <div className="grid gap-8 lg:grid-cols-3">
        <div className="space-y-6 lg:col-span-2">
          {c.coverUrl ? (
            <img src={c.coverUrl} alt={`Cover for ${c.title}`} className="h-64 w-full rounded object-cover md:h-80" />
          ) : (
            <div className="flex h-64 w-full items-center justify-center rounded bg-primary-50 text-neutral-500 md:h-80" aria-hidden="true">
              <ImageOff className="h-10 w-10" />
            </div>
          )}
          <header className="space-y-3">
            <div className="flex flex-wrap items-center gap-2">
              {c.category && <span className="rounded-full bg-neutral-50 px-2 py-0.5 text-xs text-neutral-700">{c.category.name}</span>}
              {c.status !== 'active' && <StatusChip entity="campaign" value={c.status} />}
            </div>
            <h1>{c.title}</h1>
            {c.ngo && (
              <p className="flex flex-wrap items-center gap-2 text-neutral-700">
                <span>by {c.ngo.name}</span>
                {c.ngo.verified && <VerifiedBadge />}
              </p>
            )}
          </header>
          <section aria-labelledby="story-title">
            <h2 id="story-title" className="text-xl">
              The story
            </h2>
            <p className="mt-2 whitespace-pre-wrap text-neutral-700">{c.description}</p>
          </section>
        </div>

        <aside className="space-y-4">
          <Card padding="lg" className="space-y-4">
            <div>
              <p className="text-3xl font-semibold text-neutral-900 tabular">{formatINR(c.raisedAmount)}</p>
              <p className="text-sm text-neutral-500 tabular">raised of {formatINR(c.targetAmount)}</p>
            </div>
            <ProgressBar value={c.progressPercent} max={100} label="Funding progress" />
            <dl className="grid grid-cols-2 gap-2 text-sm">
              <dt className="text-neutral-500">Time left</dt>
              <dd className="text-right font-medium text-neutral-900">{daysLeftLabel(c.daysLeft, c.status)}</dd>
              <dt className="text-neutral-500">Ends on</dt>
              <dd className="text-right font-medium text-neutral-900">{formatDate(c.endDate)}</dd>
              <dt className="text-neutral-500">Minimum donation</dt>
              <dd className="text-right font-medium text-neutral-900 tabular">{formatINR(c.minDonation)}</dd>
            </dl>
            {isOwner && (
              <div className="flex flex-wrap gap-2 border-t border-neutral-200 pt-4">
                <Link to={`/ngo/campaigns/${c.id}/edit`}>
                  <Button variant="secondary" size="sm">
                    Edit campaign
                  </Button>
                </Link>
                {c.status === 'draft' && (
                  <Button size="sm" loading={publish.isPending} onClick={onPublish}>
                    Publish
                  </Button>
                )}
              </div>
            )}
          </Card>

          <Card padding="lg">
            <h2 className="text-xl">Donation tiers</h2>
            {c.tiers.length === 0 ? (
              <p className="mt-2 text-sm text-neutral-500">No tiers yet.</p>
            ) : (
              <ul className="mt-3 space-y-3">
                {c.tiers.map((t) => (
                  <li key={t.id} className="rounded border border-neutral-200 p-3">
                    <div className="flex items-baseline justify-between gap-2">
                      <span className="font-medium text-neutral-900">{t.label}</span>
                      <span className="font-semibold text-neutral-900 tabular">{formatINR(t.amount)}</span>
                    </div>
                    {t.impactText && <p className="mt-1 text-sm text-neutral-500">{t.impactText}</p>}
                  </li>
                ))}
              </ul>
            )}
            <p className="mt-4 rounded bg-neutral-50 p-3 text-sm text-neutral-700">Online donations open in the next release. Until then you can follow this campaign and its progress.</p>
          </Card>
        </aside>
      </div>
    </article>
  )
}
