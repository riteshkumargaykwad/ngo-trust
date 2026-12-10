import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Megaphone, Search } from 'lucide-react'
import Card from '../../components/common/Card'
import EmptyState from '../../components/common/EmptyState'
import ErrorMessage from '../../components/common/ErrorMessage'
import { SelectField } from '../../components/common/Field'
import Pagination from '../../components/common/Pagination'
import Skeleton from '../../components/common/Skeleton'
import StatusChip from '../../components/common/StatusChip'
import { useAdminCampaigns } from '../../../controllers/useDashboards'
import { formatDate, formatINR } from '../../../utils/format'

const STATUS_OPTIONS = [
  { value: 'active', label: 'Active' },
  { value: 'draft', label: 'Draft' },
  { value: 'completed', label: 'Completed' },
  { value: 'closed', label: 'Closed' },
]

/** Oversight list of every campaign, drafts included. */
export default function AdminCampaignsPage() {
  const [status, setStatus] = useState('')
  const [text, setText] = useState('')
  const [q, setQ] = useState('')
  const [page, setPage] = useState(1)
  const query = useAdminCampaigns({ status, q, page })

  // wait a moment after typing before searching
  useEffect(() => {
    const t = setTimeout(() => {
      setQ(text.trim())
      setPage(1)
    }, 350)
    return () => clearTimeout(t)
  }, [text])

  return (
    <div className="space-y-6">
      <header>
        <h1>Campaigns</h1>
        <p className="mt-1 text-neutral-700">Every campaign on the platform, with how much each has raised.</p>
      </header>

      <Card padding="lg" className="space-y-4">
        <div className="grid gap-4 sm:grid-cols-3">
          <div className="sm:col-span-2">
            <label htmlFor="admin-campaign-search" className="mb-1 block text-sm font-medium text-neutral-900">
              Search by title or story
            </label>
            <div className="relative">
              <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-500" aria-hidden="true" />
              <input
                id="admin-campaign-search"
                type="search"
                value={text}
                onChange={(e) => setText(e.target.value)}
                className="block w-full rounded border border-neutral-200 bg-white py-2 pl-9 pr-3 text-base text-neutral-900"
              />
            </div>
          </div>
          <SelectField
            label="Status"
            placeholder="All statuses"
            value={status}
            onChange={(e) => {
              setStatus(e.target.value)
              setPage(1)
            }}
            options={STATUS_OPTIONS}
          />
        </div>

        {query.isLoading && (
          <div className="space-y-2" aria-label="Loading campaigns">
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-14 w-full" />
            ))}
          </div>
        )}
        {query.isError && <ErrorMessage message={query.error?.message} onRetry={query.refetch} />}
        {query.isSuccess && query.data.items.length === 0 && <EmptyState icon={Megaphone} title="No campaigns match" description="Try a different search or status." />}
        {query.isSuccess && query.data.items.length > 0 && (
          <>
            <p className="text-sm text-neutral-500" aria-live="polite">
              {query.data.meta.total} campaign{query.data.meta.total === 1 ? '' : 's'}
            </p>
            <div className="overflow-x-auto">
              <table className="w-full min-w-[34rem] text-left text-sm">
                <caption className="sr-only">Campaigns</caption>
                <thead className="text-neutral-500">
                  <tr>
                    <th scope="col" className="py-2 pr-3 font-medium">Campaign</th>
                    <th scope="col" className="py-2 pr-3 font-medium">Status</th>
                    <th scope="col" className="py-2 pr-3 font-medium">Progress</th>
                    <th scope="col" className="py-2 font-medium">Ends</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-neutral-200">
                  {query.data.items.map((c) => (
                    <tr key={c.id} className="align-top">
                      <td className="max-w-[15rem] py-3 pr-3">
                        <Link to={`/campaigns/${c.id}`} className="block truncate font-medium">
                          {c.title}
                        </Link>
                        <span className="block text-xs text-neutral-500">
                          {c.ngo?.name} · {c.category?.name}
                        </span>
                      </td>
                      <td className="py-3 pr-3">
                        <StatusChip entity="campaign" value={c.status} />
                      </td>
                      <td className="min-w-[9rem] py-3 pr-3">
                        <span className="text-neutral-900 tabular">{formatINR(c.raisedAmount)}</span>
                        <span className="text-neutral-500 tabular"> / {formatINR(c.targetAmount)}</span>
                        <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-neutral-200" aria-hidden="true">
                          <div className="h-full rounded-full bg-primary-600" style={{ width: `${Math.min(100, c.progressPercent)}%` }} />
                        </div>
                      </td>
                      <td className="whitespace-nowrap py-3">{formatDate(c.endDate)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Pagination page={query.data.meta.page} totalPages={query.data.meta.total_pages} onPageChange={setPage} />
          </>
        )}
      </Card>
    </div>
  )
}
