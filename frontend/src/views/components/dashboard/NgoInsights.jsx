import { Link } from 'react-router-dom'
import { Banknote, HandHeart, Megaphone, Users } from 'lucide-react'
import Card from '../common/Card'
import Reveal from '../common/Reveal'
import CampaignBar from '../charts/CampaignBar'
import DonationsLine from '../charts/DonationsLine'
import StatCard from './StatCard'
import { useNgoDashboard } from '../../../controllers/useDashboards'
import { timeAgo } from '../../../utils/activity'
import { formatINR } from '../../../utils/format'

/**
 * Fundraising insights for a verified NGO: totals, the last 30 days, the best campaigns and the
 * latest supporters (anonymous donors stay anonymous). If the numbers cannot be loaded the rest of
 * the dashboard still works, so this renders nothing on error.
 */
export default function NgoInsights() {
  const query = useNgoDashboard()
  if (query.isLoading) return <div className="h-24 animate-pulse rounded bg-neutral-200" aria-label="Loading fundraising numbers" />
  if (query.isError || !query.data) return null
  const d = query.data
  const s = d.stats
  const pct = s.totalTarget > 0 ? Math.round((s.totalRaised / s.totalTarget) * 100) : 0

  return (
    <section aria-label="Fundraising insights" className="space-y-6">
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard icon={Banknote} label="Total raised" value={s.totalRaised} format="inr" hint={`${pct}% of ${formatINR(s.totalTarget)} target`} />
        <StatCard icon={Users} label="Supporters" value={s.donorCount} tone="info" delay={60} hint="Different donors" />
        <StatCard icon={HandHeart} label="Donations" value={s.donationCount} tone="danger" delay={120} hint={`${formatINR(s.raised30d)} in the last 30 days`} />
        <StatCard icon={Megaphone} label="Active campaigns" value={s.campaignsActive} tone="success" delay={180} hint={`${s.campaignsDraft} draft · ${s.campaignsCompleted + s.campaignsClosed} finished`} />
      </div>
      <div className="grid gap-6 lg:grid-cols-5">
        <Reveal className="lg:col-span-3">
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Donations, last 30 days</h2>
            <p className="mb-3 text-sm text-neutral-500">To all your campaigns</p>
            <DonationsLine data={d.daily} label="Donations per day" emptyText="No donations in the last 30 days yet." />
          </Card>
        </Reveal>
        <Reveal delay={100} className="lg:col-span-2">
          <Card padding="lg" className="h-full">
            <h2 className="text-xl">Best campaigns</h2>
            <p className="mb-3 text-sm text-neutral-500">By money raised</p>
            <CampaignBar items={d.campaigns.map((c) => ({ ...c, href: `/campaigns/${c.id}` }))} emptyText="Publish a campaign to see it here." />
          </Card>
        </Reveal>
      </div>
      <Reveal>
        <Card padding="lg">
          <h2 className="text-xl">Latest supporters</h2>
          {d.recent.length === 0 ? (
            <p className="mt-2 text-sm text-neutral-500">Donations will appear here as they arrive.</p>
          ) : (
            <ul className="mt-2 divide-y divide-neutral-200">
              {d.recent.map((r) => (
                <li key={r.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
                  <div className="min-w-0">
                    <p className="font-medium text-neutral-900">{r.donorName}</p>
                    <p className="truncate text-xs text-neutral-500">
                      to <Link to={`/campaigns/${r.campaignId}`}>{r.campaignTitle}</Link> · {timeAgo(r.paidAt)}
                    </p>
                  </div>
                  <span className="font-semibold text-success tabular">+{formatINR(r.amount)}</span>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </Reveal>
    </section>
  )
}
