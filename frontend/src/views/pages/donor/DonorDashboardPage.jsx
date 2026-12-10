import { Link } from 'react-router-dom'
import { ArrowRight, Heart, HandHeart, Megaphone, Repeat, Wallet } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import Reveal from '../../components/common/Reveal'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import DonationsLine from '../../components/charts/DonationsLine'
import UtilizationDonut from '../../components/charts/UtilizationDonut'
import DashboardHeader from '../../components/dashboard/DashboardHeader'
import StatCard from '../../components/dashboard/StatCard'
import { useAuth } from '../../../controllers/useAuth'
import { useDonorDashboard } from '../../../controllers/useDashboards'
import { formatDate, formatINR } from '../../../utils/format'

function DashboardSkeleton() {
  return (
    <div className="space-y-6" aria-label="Loading your dashboard">
      <Skeleton className="h-32 w-full" />
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {[0, 1, 2, 3].map((i) => (
          <Skeleton key={i} className="h-24 w-full" />
        ))}
      </div>
      <Skeleton className="h-64 w-full" />
    </div>
  )
}

/** The donor's home: totals, giving over time, where the money went, recent donations (FR-6.1). */
export default function DonorDashboardPage() {
  const { user } = useAuth()
  const query = useDonorDashboard()
  const first = (user?.name ?? '').split(' ')[0]

  if (query.isLoading) return <DashboardSkeleton />
  if (query.isError) return <ErrorMessage message={query.error?.message} onRetry={query.refetch} />
  const d = query.data
  const empty = d.stats.donationCount === 0

  return (
    <div className="space-y-6">
      <DashboardHeader
        eyebrow="Donor dashboard"
        title={first ? `Welcome back, ${first}` : 'Welcome back'}
        subtitle="Every rupee you give, in one place: what you gave, where it went and your receipts."
        actions={
          <>
            <Link to="/">
              <Button variant="glass">Browse campaigns</Button>
            </Link>
            <Link to="/donations">
              <Button variant="light">My donations</Button>
            </Link>
          </>
        }
      />

      <section aria-label="Your giving in numbers" className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard icon={Wallet} label="Total donated" value={d.stats.totalDonated} format="inr" hint="Successful donations only" />
        <StatCard icon={Heart} label="Donations made" value={d.stats.donationCount} tone="danger" delay={80} />
        <StatCard icon={Megaphone} label="Campaigns supported" value={d.stats.campaignsSupported} tone="info" delay={160} />
        <StatCard
          icon={Repeat}
          label="Monthly gifts"
          value={d.stats.activeMonthlyGifts}
          tone="success"
          delay={240}
          hint={d.stats.activeMonthlyGifts ? `${formatINR(d.stats.monthlyCommitment)} every month` : 'None active'}
        />
      </section>

      {empty ? (
        <Card padding="lg">
          <EmptyState
            icon={HandHeart}
            title="Your first donation starts the story"
            description="Pick a campaign you care about. You will get a receipt, and the totals on this page will fill in."
            action={
              <Link to="/">
                <Button>Find a campaign</Button>
              </Link>
            }
          />
        </Card>
      ) : (
        <div className="grid gap-6 lg:grid-cols-5">
          <Reveal className="lg:col-span-3">
            <Card padding="lg" className="h-full">
              <h2 className="text-xl">Your giving, month by month</h2>
              <p className="mb-3 text-sm text-neutral-500">Last 6 months</p>
              <DonationsLine data={d.monthly} unit="month" label="Your donations per month" />
            </Card>
          </Reveal>
          <Reveal delay={100} className="lg:col-span-2">
            <Card padding="lg" className="h-full">
              <h2 className="text-xl">Where your money went</h2>
              <p className="mb-3 text-sm text-neutral-500">By campaign category</p>
              <UtilizationDonut segments={d.byCategory.map((c) => ({ label: c.name, value: c.amount }))} title="Donated" />
            </Card>
          </Reveal>
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-5">
        <Reveal className="lg:col-span-3">
          <Card padding="lg" className="h-full">
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-xl">Recent donations</h2>
              <Link to="/donations" className="inline-flex items-center gap-1 text-sm font-medium">
                See all <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
            </div>
            {d.recent.length === 0 ? (
              <p className="mt-3 text-sm text-neutral-500">Nothing here yet.</p>
            ) : (
              <ul className="mt-2 divide-y divide-neutral-200">
                {d.recent.map((r) => (
                  <li key={r.id} className="flex items-center justify-between gap-3 py-3">
                    <div className="min-w-0 flex-1">
                      <p className="truncate font-medium text-neutral-900">{r.campaign?.title}</p>
                      <p className="text-xs text-neutral-500">
                        {formatDate(r.paidAt ?? r.createdAt)}
                        {r.receiptNo ? ` · ${r.receiptNo}` : ''}
                      </p>
                    </div>
                    <div className="flex shrink-0 items-center gap-3">
                      <span className="font-semibold text-neutral-900 tabular">{formatINR(r.amount)}</span>
                      <StatusChip entity="donation" value={r.status} />
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </Reveal>
        <Reveal delay={100} className="lg:col-span-2">
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Monthly gifts</h2>
            {d.subscriptions.filter((s) => s.status !== 'cancelled').length === 0 ? (
              <p className="mt-3 text-sm text-neutral-500">No monthly gifts. Tick “Make this a monthly gift” on any campaign to start one.</p>
            ) : (
              <ul className="mt-2 divide-y divide-neutral-200">
                {d.subscriptions
                  .filter((s) => s.status !== 'cancelled')
                  .map((s) => (
                    <li key={s.id} className="py-3">
                      <p className="truncate font-medium text-neutral-900">{s.campaign?.title}</p>
                      <p className="text-sm text-neutral-500">
                        <span className="tabular">{formatINR(s.amount)}</span> every month · next {formatDate(s.nextChargeAt)}
                      </p>
                    </li>
                  ))}
              </ul>
            )}
            <Link to="/donations" className="mt-3 inline-block text-sm font-medium">
              Manage monthly gifts
            </Link>
          </Card>
        </Reveal>
      </div>
    </div>
  )
}
