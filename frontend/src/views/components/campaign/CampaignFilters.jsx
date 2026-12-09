import { useEffect, useState } from 'react'
import { Search, X } from 'lucide-react'
import Button from '../common/Button'
import { SelectField, TextField } from '../common/Field'
import { SORT_OPTIONS } from '../../../models/campaign'

const DEBOUNCE_MS = 400

/**
 * Search box, category, sort and target range (FR-3.4). `values` come from the URL and
 * `onChange(patch)` writes back to it, so a filtered list can be shared as a link. Typing in
 * the search box waits a moment before searching so the API is not called on every keystroke.
 */
export default function CampaignFilters({ values, categories = [], onChange }) {
  const [q, setQ] = useState(values.q)
  const [minTarget, setMinTarget] = useState(values.min_target)
  const [maxTarget, setMaxTarget] = useState(values.max_target)

  // keep the boxes in sync when the URL changes (back button, "Clear filters")
  useEffect(() => setQ(values.q), [values.q])
  useEffect(() => setMinTarget(values.min_target), [values.min_target])
  useEffect(() => setMaxTarget(values.max_target), [values.max_target])

  useEffect(() => {
    if (q === values.q && minTarget === values.min_target && maxTarget === values.max_target) return undefined
    const t = setTimeout(() => onChange({ q, min_target: minTarget, max_target: maxTarget }), DEBOUNCE_MS)
    return () => clearTimeout(t)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [q, minTarget, maxTarget])

  const active = values.q || values.category || values.min_target || values.max_target || values.sort !== 'newest'

  return (
    <form
      role="search"
      aria-label="Search campaigns"
      onSubmit={(e) => {
        e.preventDefault()
        onChange({ q, min_target: minTarget, max_target: maxTarget })
      }}
      className="space-y-4"
    >
      <div className="flex gap-2">
        <div className="relative flex-1">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-500" aria-hidden="true" />
          <label htmlFor="campaign-search" className="sr-only">
            Search campaigns
          </label>
          <input
            id="campaign-search"
            type="search"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Search by title or story"
            className="block w-full rounded border border-neutral-200 bg-white py-2 pl-9 pr-3 text-base text-neutral-900 placeholder:text-neutral-500"
          />
        </div>
        <Button type="submit">Search</Button>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <SelectField
          label="Category"
          placeholder="All categories"
          value={values.category}
          onChange={(e) => onChange({ category: e.target.value })}
          options={categories.map((c) => ({ value: c.slug, label: c.name }))}
        />
        <SelectField label="Sort by" value={values.sort} onChange={(e) => onChange({ sort: e.target.value })} options={SORT_OPTIONS} />
        <TextField label="Minimum target (₹)" inputMode="numeric" placeholder="e.g. 10000" value={minTarget} onChange={(e) => setMinTarget(e.target.value)} />
        <TextField label="Maximum target (₹)" inputMode="numeric" placeholder="e.g. 500000" value={maxTarget} onChange={(e) => setMaxTarget(e.target.value)} />
      </div>

      {active && (
        <Button type="button" variant="ghost" size="sm" onClick={() => onChange({ q: '', category: '', sort: 'newest', min_target: '', max_target: '' })}>
          <X className="h-4 w-4" aria-hidden="true" />
          Clear filters
        </Button>
      )}
    </form>
  )
}
