import { Link } from 'react-router-dom'
import { ImageOff } from 'lucide-react'
import clsx from 'clsx'
import Card from '../common/Card'
import StatusChip from '../common/StatusChip'
import VerifiedBadge from '../common/VerifiedBadge'
import ProgressBar from './ProgressBar'
import { formatINR, daysLeftLabel } from '../../../utils/format'

/**
 * One campaign in a list (style guide: card, progress bar, status chip, verified badge).
 * The photo zooms slightly on hover; `index` staggers the entrance of a grid of cards.
 */
export default function CampaignCard({ campaign, index = 0 }) {
  const c = campaign
  return (
    <Card
      as="article"
      padding="md"
      interactive
      className={clsx('group relative flex h-full animate-fade-up flex-col overflow-hidden !p-0')}
      style={{ animationDelay: `${Math.min(index, 8) * 60}ms` }}
    >
      <Link to={`/campaigns/${c.id}`} className="relative block overflow-hidden text-neutral-900 hover:text-neutral-900" aria-label={`${c.title}, open campaign`}>
        {c.coverUrl ? (
          <img src={c.coverUrl} alt="" loading="lazy" className="aspect-[16/10] w-full object-cover transition-transform duration-700 ease-out group-hover:scale-105" />
        ) : (
          <div className="flex aspect-[16/10] w-full items-center justify-center bg-primary-50 text-neutral-500" aria-hidden="true">
            <ImageOff className="h-8 w-8" />
          </div>
        )}
        <div className="pointer-events-none absolute inset-x-0 bottom-0 h-1/3 bg-gradient-to-t from-neutral-900/40 to-transparent" aria-hidden="true" />
      </Link>
      <div className="flex flex-1 flex-col gap-3 p-4">
        <div className="flex flex-wrap items-center gap-2">
          {c.category && <span className="rounded-full bg-primary-50 px-2.5 py-0.5 text-xs font-medium text-primary-700">{c.category.name}</span>}
          {c.status !== 'active' && <StatusChip entity="campaign" value={c.status} />}
        </div>
        <h3 className="text-lg leading-snug">
          {/* the ::after makes the whole card one click target, not just the title text */}
          <Link to={`/campaigns/${c.id}`} className="text-neutral-900 after:absolute after:inset-0 after:content-[''] hover:text-primary-700">
            {c.title}
          </Link>
        </h3>
        {c.ngo && (
          <p className="flex flex-wrap items-center gap-2 text-sm text-neutral-700">
            <span>{c.ngo.name}</span>
            {c.ngo.verified && <VerifiedBadge />}
          </p>
        )}
        <div className="mt-auto space-y-2">
          <ProgressBar value={c.progressPercent} max={100} label={`${c.title} progress`} />
          <div className="flex items-baseline justify-between gap-2 text-sm">
            <span className="font-semibold text-neutral-900 tabular">{formatINR(c.raisedAmount)}</span>
            <span className="text-neutral-500 tabular">of {formatINR(c.targetAmount)}</span>
          </div>
          <p className="text-sm text-neutral-500">{daysLeftLabel(c.daysLeft, c.status)}</p>
        </div>
      </div>
    </Card>
  )
}
