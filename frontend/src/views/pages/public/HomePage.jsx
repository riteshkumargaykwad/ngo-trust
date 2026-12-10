import { useCallback } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { ArrowRight, BadgeCheck, FileCheck2, Landmark, Receipt, ScanSearch, SearchX, ShieldCheck, Target, WalletCards } from 'lucide-react'
import Card from '../../components/common/Card'
import Button from '../../components/common/Button'
import CountUp from '../../components/common/CountUp'
import { compactINR } from '../../components/charts/DonationsLine'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import Pagination from '../../components/common/Pagination'
import Reveal from '../../components/common/Reveal'
import Skeleton from '../../components/common/Skeleton'
import CampaignCard from '../../components/campaign/CampaignCard'
import CampaignFilters from '../../components/campaign/CampaignFilters'
import CategoryChips from '../../components/campaign/CategoryChips'
import { useCampaignSearch, useCategories } from '../../../controllers/useCampaigns'
import { usePublicStats } from '../../../controllers/useDashboards'
import { useAuth } from '../../../controllers/useAuth'

const PAGE_SIZE = 12
const FILTER_KEYS = ['q', 'category', 'sort', 'min_target', 'max_target']

// The donation journey, with what each step means for the donor.
const STEPS = [
  { title: 'Donation', text: 'You give, and get a receipt at once.', icon: WalletCards },
  { title: 'Allocation', text: 'Your gift is split over the campaign’s milestones.', icon: Target },
  { title: 'Milestone', text: 'The NGO works through planned stages.', icon: Landmark },
  { title: 'Expense', text: 'Every rupee spent is recorded with a vendor.', icon: Receipt },
  { title: 'Evidence', text: 'Bills and photos are attached as proof.', icon: FileCheck2 },
  { title: 'Verification', text: 'An independent administrator checks the proof.', icon: BadgeCheck },
  { title: 'Audit trail', text: 'Every action is logged and cannot be changed.', icon: ScanSearch },
]

function readFilters(params) {
  return {
    q: params.get('q') ?? '',
    category: params.get('category') ?? '',
    sort: params.get('sort') ?? 'newest',
    min_target: params.get('min_target') ?? '',
    max_target: params.get('max_target') ?? '',
    page: Math.max(1, Number(params.get('page')) || 1),
  }
}

function ResultsSkeleton() {
  return (
    <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3" aria-label="Loading campaigns">
      {Array.from({ length: 6 }).map((_, i) => (
        <Card key={i} className="space-y-3">
          <Skeleton className="h-32 w-full" />
          <Skeleton className="h-5 w-3/4" />
          <Skeleton className="h-4 w-1/2" />
          <Skeleton className="h-2 w-full" />
        </Card>
      ))}
    </div>
  )
}

function StatsStrip() {
  const stats = usePublicStats()
  if (!stats.data) return null
  const s = stats.data
  const items = [
    { label: 'Raised so far', value: s.totalRaised, format: compactINR },
    { label: 'Live campaigns', value: s.activeCampaigns },
    { label: 'Verified NGOs', value: s.verifiedNgos },
    { label: 'Donations made', value: s.donations },
  ]
  return (
    <Reveal as="section" aria-label="Trust-NGO in numbers" className="relative z-10 -mt-10 px-3 md:px-8">
      <dl className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-neutral-200 bg-neutral-200 shadow-lg md:grid-cols-4">
        {items.map((i) => (
          <div key={i.label} className="bg-white p-4 text-center md:p-5">
            <dd className="text-2xl font-semibold text-primary-700 tabular whitespace-nowrap md:text-3xl">
              <CountUp value={i.value} format={i.format} />
            </dd>
            <dt className="mt-1 text-sm text-neutral-500">{i.label}</dt>
          </div>
        ))}
      </dl>
    </Reveal>
  )
}

export default function HomePage() {
  const [params, setParams] = useSearchParams()
  const filters = readFilters(params)
  const { isAuthenticated } = useAuth()
  const categories = useCategories()
  const search = useCampaignSearch({ ...filters, limit: PAGE_SIZE })

  // any filter change goes back to page 1; unchanged defaults are kept out of the URL
  const update = useCallback(
    (patch) => {
      setParams(
        (prev) => {
          const next = new URLSearchParams(prev)
          Object.entries(patch).forEach(([k, v]) => {
            if (v === '' || v == null || (k === 'sort' && v === 'newest')) next.delete(k)
            else next.set(k, v)
          })
          if (FILTER_KEYS.some((k) => k in patch)) next.delete('page')
          return next
        },
        { replace: true },
      )
    },
    [setParams],
  )

  const hasFilters = Boolean(filters.q || filters.category || filters.min_target || filters.max_target || filters.sort !== 'newest')
  const items = search.data?.items ?? []
  const meta = search.data?.meta

  return (
    <div className="space-y-16">
      <div>
        <section className="relative isolate overflow-hidden rounded-lg bg-primary-900" aria-labelledby="hero-title">
          <img src="/images/hero-volunteers.jpg" alt="" className="absolute inset-0 -z-20 h-full w-full object-cover" />
          <div className="hero-overlay absolute inset-0 -z-10" aria-hidden="true" />
          <div className="max-w-2xl px-6 pb-20 pt-14 md:px-12 md:pb-28 md:pt-20">
            <p className="inline-flex animate-fade-up items-center gap-2 rounded-full bg-white/15 px-3 py-1 text-sm font-medium text-primary-100 backdrop-blur">
              <ShieldCheck className="h-4 w-4" aria-hidden="true" />
              Donate &amp; Track
            </p>
            <h1 id="hero-title" className="mt-4 animate-fade-up text-4xl font-semibold leading-tight text-white [animation-delay:80ms] md:text-5xl">
              See what happens <span className="text-gradient">after you donate.</span>
            </h1>
            <p className="mt-4 max-w-xl animate-fade-up text-lg text-primary-100 [animation-delay:160ms]">
              Trust-NGO follows every donation from payment to proof, so you can check how, when and where your money was used.
            </p>
            <div className="mt-8 flex animate-fade-up flex-wrap gap-3 [animation-delay:240ms]">
              <a href="#campaigns">
                <Button variant="light">
                  Explore campaigns
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </Button>
              </a>
              {!isAuthenticated && (
                <>
                  <Link to="/register">
                    <Button variant="glass">
                      Create an account
                    </Button>
                  </Link>
                  <Link to="/register">
                    <Button variant="glass">
                      Register your NGO
                    </Button>
                  </Link>
                </>
              )}
            </div>
          </div>
        </section>
        <StatsStrip />
      </div>

      <section aria-labelledby="journey-title" className="space-y-6">
        <Reveal className="mx-auto max-w-2xl text-center">
          <h2 id="journey-title">One journey, fully visible</h2>
          <p className="mt-2 text-neutral-700">Most platforms stop at the receipt. We keep going until the money has done its work.</p>
        </Reveal>
        <ol className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4" aria-label="The donation journey">
          {STEPS.map((s, i) => (
            <Reveal as="li" key={s.title} delay={i * 70}>
              <div className="lift relative h-full rounded border border-neutral-200 bg-white p-5 shadow-sm">
                <span className="absolute right-4 top-3 text-4xl font-semibold text-neutral-200 tabular" aria-hidden="true">
                  {i + 1}
                </span>
                <span className="flex h-11 w-11 items-center justify-center rounded-full bg-primary-50 text-primary-700">
                  <s.icon className="h-5 w-5" aria-hidden="true" />
                </span>
                <h3 className="mt-3 text-lg">{s.title}</h3>
                <p className="mt-1 text-sm text-neutral-700">{s.text}</p>
              </div>
            </Reveal>
          ))}
          <Reveal as="li" delay={STEPS.length * 70}>
            <a href="#campaigns" className="lift group flex h-full flex-col justify-between rounded bg-gradient-to-br from-primary-700 to-primary-900 p-5 text-white shadow-md hover:text-white">
              <span className="text-lg font-semibold">See it for yourself</span>
              <span className="mt-2 text-sm text-primary-100">Pick a campaign below and follow its money from the first rupee.</span>
              <span className="mt-4 inline-flex items-center gap-1 text-sm font-medium">
                Browse campaigns <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-1" aria-hidden="true" />
              </span>
            </a>
          </Reveal>
        </ol>
      </section>

      <section id="campaigns" aria-labelledby="campaigns-title" className="scroll-mt-24 space-y-6">
        <Reveal>
          <h2 id="campaigns-title">Campaigns</h2>
          <p className="mt-1 text-neutral-700">Every campaign is run by a verified NGO. Pick a cause and see where it stands.</p>
        </Reveal>
        <CategoryChips categories={categories.data ?? []} value={filters.category} onChange={(slug) => update({ category: slug })} />
        <CampaignFilters values={filters} categories={categories.data ?? []} onChange={update} />

        <p className="text-sm text-neutral-500" aria-live="polite">
          {meta ? `${meta.total} campaign${meta.total === 1 ? '' : 's'} found` : ''}
        </p>

        {search.isLoading && <ResultsSkeleton />}
        {search.isError && <ErrorMessage message={search.error?.message} onRetry={search.refetch} />}
        {search.isSuccess && items.length === 0 && (
          <Card>
            <EmptyState
              icon={SearchX}
              title={hasFilters ? 'No campaigns match your search' : 'No campaigns yet'}
              description={hasFilters ? 'Try different words, or remove some filters.' : 'Campaigns will appear here once an NGO publishes one.'}
              action={
                hasFilters ? (
                  <Button variant="secondary" onClick={() => update({ q: '', category: '', sort: 'newest', min_target: '', max_target: '' })}>
                    Clear filters
                  </Button>
                ) : null
              }
            />
          </Card>
        )}
        {items.length > 0 && (
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((c, i) => (
              <CampaignCard key={c.id} campaign={c} index={i} />
            ))}
          </div>
        )}
        <Pagination page={filters.page} totalPages={meta?.total_pages} onPageChange={(p) => update({ page: String(p) })} />
      </section>

      <section aria-labelledby="trust-title" className="grid items-center gap-8 md:grid-cols-2">
        <Reveal>
          <img src="/images/about-transparency.jpg" alt="Hands exchanging a receipt beside a tablet showing a dashboard" loading="lazy" className="aspect-[16/10] w-full rounded-lg object-cover shadow-lg" />
        </Reveal>
        <Reveal delay={120} className="space-y-4">
          <h2 id="trust-title">Trust you can check, not just read about</h2>
          <ul className="space-y-3 text-neutral-700">
            {[
              ['Verified NGOs only', 'Registration documents are reviewed by an administrator before an NGO can raise a single rupee.'],
              ['Exact money, always', 'Amounts are kept to the paisa. Totals update in the same moment a payment is confirmed.'],
              ['An audit trail nobody can edit', 'Every payment, approval and refund is written to a log that the database refuses to change.'],
            ].map(([title, text]) => (
              <li key={title} className="flex gap-3">
                <BadgeCheck className="mt-0.5 h-5 w-5 shrink-0 text-primary-600" aria-hidden="true" />
                <span>
                  <strong className="text-neutral-900">{title}.</strong> {text}
                </span>
              </li>
            ))}
          </ul>
        </Reveal>
      </section>

      {!isAuthenticated && (
        <Reveal as="section" aria-labelledby="cta-title" className="relative isolate overflow-hidden rounded-lg bg-primary-800">
          <img src="/images/donor-thanks.jpg" alt="" loading="lazy" className="absolute inset-0 -z-20 h-full w-full object-cover" />
          <div className="hero-overlay absolute inset-0 -z-10" aria-hidden="true" />
          <div className="max-w-xl p-8 md:p-12">
            <h2 id="cta-title" className="text-white">
              Give once, or every month.
            </h2>
            <p className="mt-2 text-primary-100">Create a free donor account to get receipts, a personal dashboard and monthly gifts you can cancel any time.</p>
            <div className="mt-6 flex flex-wrap gap-3">
              <Link to="/register">
                <Button variant="light">Create your account</Button>
              </Link>
            </div>
          </div>
        </Reveal>
      )}
    </div>
  )
}
