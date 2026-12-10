import { Link } from 'react-router-dom'
import { formatINR } from '../../../utils/format'

/**
 * Horizontal bars with a value each (top campaigns, money per category). `items` is
 * [{ id, name, amount, count?, href? }]. Bars grow when they appear.
 */
export default function CampaignBar({ items, emptyText = 'Nothing to show yet.', valueLabel = (i) => formatINR(i.amount) }) {
  if (!items || items.length === 0) return <p className="py-6 text-center text-sm text-neutral-500">{emptyText}</p>
  const max = Math.max(...items.map((i) => i.amount)) || 1
  return (
    <ul className="space-y-3">
      {items.map((it, idx) => {
        const pct = Math.max(2, (it.amount / max) * 100)
        const name = it.href ? <Link to={it.href}>{it.name}</Link> : it.name
        return (
          <li key={it.id ?? it.name}>
            <div className="flex items-baseline justify-between gap-3 text-sm">
              <span className="min-w-0 truncate font-medium text-neutral-900">{name}</span>
              <span className="shrink-0 text-neutral-700 tabular">{valueLabel(it)}</span>
            </div>
            <div className="mt-1 h-2 overflow-hidden rounded-full bg-neutral-200" aria-hidden="true">
              <div className="h-full origin-left animate-grow-x rounded-full bg-gradient-to-r from-primary-600 to-primary-700" style={{ width: `${pct}%`, animationDelay: `${idx * 80}ms` }} />
            </div>
          </li>
        )
      })}
    </ul>
  )
}
