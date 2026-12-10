import { Link } from 'react-router-dom'
import { ArrowRight, BadgeCheck, Banknote, HeartHandshake, Hourglass, Megaphone, Users } from 'lucide-react'
import Button from '../../components/common/Button'
import Card from '../../components/common/Card'
import ErrorMessage from '../../components/common/ErrorMessage'
import Reveal from '../../components/common/Reveal'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import CampaignBar from '../../components/charts/CampaignBar'
import DonationsLine from '../../components/charts/DonationsLine'
import UtilizationDonut from '../../components/charts/UtilizationDonut'
import DashboardHeader from '../../components/dashboard/DashboardHeader'
import StatCard from '../../components/dashboard/StatCard'
import { useAdminDashboard } from '../../../controllers/useDashboards'
import { activityActor, activityLabel, timeAgo } from '../../../utils/activity'
import { formatINR } from '../../../utils/format'

function DashboardSkeleton() {
  return (
    <div className="space-y-6" aria-label="Loading the platform overview">
      <Skeleton className="h-32 w-full" />
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {[0, 1, 2, 3, 4, 5].map((i) => (
          <Skeleton key={i} className="h-24 w-full" />
        ))}
      </div>
      <Skeleton className="h-64 w-full" />
    </div>
  )
}

/** The platform administrator's home: health of the platform and what needs a decision (FR-6.5). */
export default function AdminDashboardPage() {
  const query = useAdminDashboard()
  if (query.isLoading) return <DashboardSkeleton />
  if (query.isError) return <ErrorMessage message={query.error?.message} onRetry={query.refetch} />
  const d = query.data
  const s = d.stats

  return (
    <div className="space-y-6">
      <DashboardHeader
        eyebrow="Platform administrator"
        title="Platform overview"
        subtitle="Verify NGOs, watch donations and keep every rupee accountable."
        actions={
          <Link to="/admin/ngos">
            <Button variant="light">
              <BadgeCheck className="h-4 w-4" aria-hidden="true" />
              Review NGOs
            </Button>
          </Link>
        }
      />

      {d.pendingTotal > 0 && (
        <div role="status" className="flex flex-wrap items-center justify-between gap-3 rounded border border-warning/40 bg-warning/10 p-4 animate-fade-up">
          <p className="flex items-center gap-2 text-sm text-neutral-900">
            <Hourglass className="h-5 w-5 text-warning" aria-hidden="true" />
            <span>
              <strong>{d.pendingTotal}</strong> NGO{d.pendingTotal === 1 ? ' is' : 's are'} waiting for verification. Campaigns can only be published by verified NGOs.
            </span>
          </p>
          <Link to="/admin/ngos">
            <Button size="sm">Open review queue</Button>
          </Link>
        </div>
      )}

      <section aria-label="Platform numbers" className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <StatCard icon={Banknote} label="Total raised" value={s.totalRaised} format="inr" hint={`${formatINR(s.totalRefunded)} refunded`} />
        <StatCard icon={HeartHandshake} label="Donations (last 30 days)" value={s.donationCount30d} tone="danger" delay={60} hint={`${formatINR(s.donated30d)} in 30 days`} />
        <StatCard icon={BadgeCheck} label="Verified NGOs" value={s.ngosVerified} tone="success" delay={120} hint={`${s.ngosRejected} rejected`} />
        <StatCard icon={Megaphone} label="Active campaigns" value={s.campaignsActive} tone="info" delay={180} hint={`${s.campaignsDraft} drafts · ${s.campaignsCompleted + s.campaignsClosed} finished`} />
        <StatCard icon={Users} label="Donors" value={s.donors} tone="accent" delay={240} hint={`${s.ngoAdmins} NGO admins · ${s.activeMonthlyGifts} monthly gifts`} />
        <StatCard icon={Hourglass} label="Waiting for review" value={s.ngosPending} tone="accent" delay={300} hint="NGOs to verify" />
      </section>

      <div className="grid gap-6 lg:grid-cols-5">
        <Reveal className="lg:col-span-3">
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Donations, last 30 days</h2>
            <p className="mb-3 text-sm text-neutral-500">Successful donations per day</p>
            <DonationsLine data={d.daily} label="Donations per day" />
          </Card>
        </Reveal>
        <Reveal delay={100} className="lg:col-span-2">
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Campaigns by status</h2>
            <p className="mb-3 text-sm text-neutral-500">All campaigns on the platform</p>
            <UtilizationDonut
              money={false}
              title="Campaigns"
              segments={[
                { label: 'Active', value: s.campaignsActive },
                { label: 'Completed', value: s.campaignsCompleted },
                { label: 'Draft', value: s.campaignsDraft },
                { label: 'Closed', value: s.campaignsClosed },
              ]}
              emptyText="No campaigns yet."
            />
          </Card>
        </Reveal>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Reveal>
          <Card padding="lg" className="h-full">
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-xl">NGOs waiting for review</h2>
              <Link to="/admin/ngos" className="inline-flex items-center gap-1 text-sm font-medium">
                Open queue <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
            </div>
            {d.pendingNgos.length === 0 ? (
              <p className="mt-3 text-sm text-neutral-500">Nothing waiting. Every NGO has a decision.</p>
            ) : (
              <ul className="mt-2 divide-y divide-neutral-200">
                {d.pendingNgos.map((n) => (
                  <li key={n.id} className="flex items-center justify-between gap-3 py-3">
                    <div className="min-w-0">
                      <p className="truncate font-medium text-neutral-900">{n.name}</p>
                      <p className="truncate text-xs text-neutral-500">
                        {[n.city, n.owner?.email].filter(Boolean).join(' · ')} · {timeAgo(n.createdAt)}
                      </p>
                    </div>
                    <StatusChip entity="ngo" value="pending" />
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </Reveal>
        <Reveal delay={100}>
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Top campaigns</h2>
            <p className="mb-3 text-sm text-neutral-500">By money raised</p>
            <CampaignBar items={d.topCampaigns.map((c) => ({ ...c, href: `/campaigns/${c.id}` }))} emptyText="No campaigns have raised money yet." />
          </Card>
        </Reveal>
        <Reveal>
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Raised by category</h2>
            <p className="mb-3 text-sm text-neutral-500">Live and completed campaigns</p>
            <CampaignBar items={d.categories.filter((c) => c.amount > 0)} emptyText="No donations yet." />
          </Card>
        </Reveal>
        <Reveal delay={100}>
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Recent activity</h2>
            <p className="mb-2 text-sm text-neutral-500">From the audit trail</p>
            {d.activity.length === 0 ? (
              <p className="text-sm text-neutral-500">No activity yet.</p>
            ) : (
              <ol className="relative space-y-3 border-l border-neutral-200 pl-4">
                {d.activity.map((a) => (
                  <li key={a.id} className="relative">
                    <span className="absolute -left-[21px] top-1.5 h-2.5 w-2.5 rounded-full border-2 border-white bg-primary-600" aria-hidden="true" />
                    <p className="text-sm font-medium text-neutral-900">{activityLabel(a.action)}</p>
                    <p className="text-xs text-neutral-500">
                      {activityActor(a.actorRole)} · {timeAgo(a.createdAt)}
                    </p>
                  </li>
                ))}
              </ol>
            )}
          </Card>
        </Reveal>
      </div>

      <Reveal>
        <Card padding="lg">
          <div className="flex items-center justify-between gap-3">
            <h2 className="text-xl">Latest donations</h2>
            <Link to="/admin/donations" className="inline-flex items-center gap-1 text-sm font-medium">
              All donations <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          </div>
          {d.recentDonations.length === 0 ? (
            <p className="mt-3 text-sm text-neutral-500">No donations yet.</p>
          ) : (
            <div className="mt-2 overflow-x-auto">
              <table className="w-full min-w-[32rem] text-left text-sm">
                <caption className="sr-only">Latest donations</caption>
                <thead className="text-neutral-500">
                  <tr>
                    <th scope="col" className="py-2 pr-3 font-medium">Donor</th>
                    <th scope="col" className="py-2 pr-3 font-medium">Campaign</th>
                    <th scope="col" className="py-2 pr-3 text-right font-medium">Amount</th>
                    <th scope="col" className="py-2 font-medium">Status</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-neutral-200">
                  {d.recentDonations.map((r) => (
                    <tr key={r.id}>
                      <td className="py-2 pr-3">{r.donor?.name}</td>
                      <td className="max-w-[16rem] truncate py-2 pr-3">{r.campaign?.title}</td>
                      <td className="py-2 pr-3 text-right font-medium tabular">{formatINR(r.amount)}</td>
                      <td className="py-2">
                        <StatusChip entity="donation" value={r.status} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
      </Reveal>
    </div>
  )
}
