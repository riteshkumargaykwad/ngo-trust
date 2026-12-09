import { Link } from 'react-router-dom'
import { ArrowRight } from 'lucide-react'
import Card from '../../components/common/Card'
import Button from '../../components/common/Button'
import Skeleton from '../../components/common/Skeleton'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import SystemStatus from '../../components/layout/SystemStatus'
import { useCategories } from '../../../controllers/useCampaigns'
import { JOURNEY } from '../../../models/constants'

function CategoryList() {
  const { data, isLoading, isError, error, refetch } = useCategories()

  if (isLoading) {
    return (
      <div className="flex flex-wrap gap-2" aria-label="Loading categories">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton key={i} className="h-8 w-28 rounded-full" />
        ))}
      </div>
    )
  }
  if (isError) return <ErrorMessage message={error?.message} onRetry={refetch} />
  if (!data?.length) {
    return <EmptyState title="No categories yet" description="Categories will appear here once an administrator adds them." />
  }
  return (
    <ul className="flex flex-wrap gap-2">
      {data.map((c) => (
        <li key={c.id} className="rounded-full border border-neutral-200 bg-white px-3 py-1.5 text-sm text-neutral-700">
          {c.name}
        </li>
      ))}
    </ul>
  )
}

export default function HomePage() {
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
        <div className="mt-6">
          <Link to="/design">
            <Button variant="primary">View the design system</Button>
          </Link>
        </div>
      </section>

      <div className="grid gap-6 md:grid-cols-3">
        <Card as="section" padding="lg" className="md:col-span-2" aria-labelledby="cat-title">
          <h2 id="cat-title" className="text-xl">Causes you can support</h2>
          <p className="mt-1 text-sm text-neutral-500">Campaigns are grouped by cause. Browsing and donating arrive in the next phases.</p>
          <div className="mt-4">
            <CategoryList />
          </div>
        </Card>
        <SystemStatus />
      </div>
    </div>
  )
}
