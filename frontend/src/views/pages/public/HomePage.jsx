import { useCallback } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import Card from '../../components/common/Card'
import Button from '../../components/common/Button'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import Pagination from '../../components/common/Pagination'
import Skeleton from '../../components/common/Skeleton'
import CampaignCard from '../../components/campaign/CampaignCard'
import CampaignFilters from '../../components/campaign/CampaignFilters'
import { useCampaignSearch, useCategories } from '../../../controllers/useCampaigns'
import { useAuth } from '../../../controllers/useAuth'
import { JOURNEY } from '../../../models/constants'
import { ArrowRight, SearchX } from 'lucide-react'

const PAGE_SIZE = 12
const FILTER_KEYS = ['q', 'category', 'sort', 'min_target', 'max_target']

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
    <div className="space-y-10">
      <section className="rounded bg-primary-50 p-6 md:p-10" aria-labelledby="hero-title">
        <p className="text-sm font-medium text-primary-700">Donate &amp; Track</p>
        <h1 id="hero-title" className="mt-2 max-w-2xl">
          See what happens after you donate.
        </h1>
        <p className="mt-3 max-w-2xl text-neutral-700">
          Trust-NGO follows every donation from payment to proof, so you can check how, when and where your money was used.
        </p>
        <ol className="mt-6 flex flex-wrap items-center gap-2" aria-label="The donation journey">
          {JOURNEY.map((step, i) => (
            <li key={step} className="flex items-center gap-2">
              <span className="rounded-full bg-white px-3 py-1 text-sm font-medium text-neutral-900 shadow-sm">{step}</span>
              {i < JOURNEY.length - 1 && <ArrowRight className="h-4 w-4 text-neutral-500" aria-hidden="true" />}
            </li>
          ))}
        </ol>
        {!isAuthenticated && (
          <div className="mt-6 flex flex-wrap gap-3">
            <Link to="/register">
              <Button>Create an account</Button>
            </Link>
            <Link to="/register">
              <Button variant="secondary">Register your NGO</Button>
            </Link>
          </div>
        )}
      </section>

      <section aria-labelledby="campaigns-title" className="space-y-6">
        <h2 id="campaigns-title">Campaigns</h2>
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
            {items.map((c) => (
              <CampaignCard key={c.id} campaign={c} />
            ))}
          </div>
        )}
        <Pagination page={filters.page} totalPages={meta?.total_pages} onPageChange={(p) => update({ page: String(p) })} />
      </section>
    </div>
  )
}
