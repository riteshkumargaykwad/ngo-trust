import { formatINR } from '../../../utils/format'

// Segment colors come from the style guide tokens (Tailwind stroke/bg classes).
const TONES = [
  { stroke: 'stroke-primary-600', bg: 'bg-primary-600' },
  { stroke: 'stroke-accent-500', bg: 'bg-accent-500' },
  { stroke: 'stroke-info', bg: 'bg-info' },
  { stroke: 'stroke-success', bg: 'bg-success' },
  { stroke: 'stroke-warning', bg: 'bg-warning' },
  { stroke: 'stroke-neutral-500', bg: 'bg-neutral-500' },
]

/**
 * Donut chart with a legend. `segments` is [{ label, value }]; `money` formats values as rupees.
 * The center shows the total (or `centerLabel`).
 */
export default function UtilizationDonut({ segments, title = 'Total', money = true, emptyText = 'No data yet.' }) {
  const items = (segments ?? []).filter((s) => s.value > 0)
  const total = items.reduce((s, i) => s + i.value, 0)
  if (total === 0) return <p className="py-6 text-center text-sm text-neutral-500">{emptyText}</p>

  const R = 52
  const C = 2 * Math.PI * R
  const fmt = (v) => (money ? formatINR(v) : String(v))
  let offset = 0
  return (
    <div className="flex flex-wrap items-center gap-6">
      <svg viewBox="0 0 140 140" className="h-36 w-36 shrink-0 -rotate-90" role="img" aria-label={`${title}: ${fmt(total)} across ${items.length} groups`}>
        <circle cx="70" cy="70" r={R} fill="none" className="stroke-neutral-200" strokeWidth="16" />
        {items.map((s, i) => {
          const len = (s.value / total) * C
          const el = (
            <circle
              key={s.label}
              cx="70"
              cy="70"
              r={R}
              fill="none"
              className={`${TONES[i % TONES.length].stroke} transition-[stroke-dasharray] duration-1000 ease-out`}
              strokeWidth="16"
              strokeDasharray={`${Math.max(0, len - 1.5)} ${C}`}
              strokeDashoffset={-offset}
            />
          )
          offset += len
          return el
        })}
        <g className="rotate-90" style={{ transformOrigin: '70px 70px' }}>
          <text x="70" y="66" textAnchor="middle" className="fill-neutral-500 text-[9px]">
            {title}
          </text>
          <text x="70" y="82" textAnchor="middle" className="fill-neutral-900 text-[12px] font-semibold">
            {money ? compact(total) : total}
          </text>
        </g>
      </svg>
      <ul className="min-w-0 flex-1 space-y-1.5 text-sm">
        {items.map((s, i) => (
          <li key={s.label} className="flex items-center gap-2">
            <span className={`h-2.5 w-2.5 shrink-0 rounded-full ${TONES[i % TONES.length].bg}`} aria-hidden="true" />
            <span className="min-w-0 flex-1 truncate text-neutral-700">{s.label}</span>
            <span className="shrink-0 font-medium text-neutral-900 tabular">{fmt(s.value)}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

function compact(n) {
  if (n >= 1e7) return `₹${(n / 1e7).toFixed(1)} Cr`
  if (n >= 1e5) return `₹${(n / 1e5).toFixed(1)} L`
  if (n >= 1e3) return `₹${(n / 1e3).toFixed(1)} K`
  return `₹${Math.round(n)}`
}
