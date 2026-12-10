import { useId, useState } from 'react'
import { formatDate, formatINR } from '../../../utils/format'

const W = 600
const H = 190
const PAD = { top: 12, right: 8, bottom: 22, left: 8 }

/** "₹1.2 L", "₹3.4 Cr": short money for axis labels. */
export function compactINR(n) {
  if (n >= 1e7) return `₹${(n / 1e7).toFixed(1).replace(/\.0$/, '')} Cr`
  if (n >= 1e5) return `₹${(n / 1e5).toFixed(1).replace(/\.0$/, '')} L`
  if (n >= 1e3) return `₹${(n / 1e3).toFixed(1).replace(/\.0$/, '')} K`
  return `₹${Math.round(n)}`
}

/**
 * Area chart of money over time (daily or monthly points), drawn in SVG so it needs no library.
 * Hover or touch shows the exact value. The whole chart has a text summary for screen readers.
 * data: [{ day: '2026-12-01', amount: 1200, count: 3 }]
 */
export default function DonationsLine({ data, label = 'Donations', unit = 'day', emptyText = 'No donations in this period yet.' }) {
  const gid = useId().replace(/:/g, '')
  const [hover, setHover] = useState(null)
  const total = data.reduce((s, p) => s + p.amount, 0)
  if (data.length === 0 || total === 0) {
    return (
      <div className="flex h-[190px] items-center justify-center rounded bg-neutral-50 text-sm text-neutral-500" role="img" aria-label={`${label}: ${emptyText}`}>
        {emptyText}
      </div>
    )
  }

  const max = Math.max(...data.map((p) => p.amount)) || 1
  const innerW = W - PAD.left - PAD.right
  const innerH = H - PAD.top - PAD.bottom
  const x = (i) => PAD.left + (data.length === 1 ? innerW / 2 : (i / (data.length - 1)) * innerW)
  const y = (v) => PAD.top + innerH - (v / max) * innerH
  const line = data.map((p, i) => `${i === 0 ? 'M' : 'L'}${x(i).toFixed(1)},${y(p.amount).toFixed(1)}`).join(' ')
  const area = `${line} L${x(data.length - 1).toFixed(1)},${PAD.top + innerH} L${x(0).toFixed(1)},${PAD.top + innerH} Z`
  const fmtDay = (d) => (unit === 'month' ? new Date(d).toLocaleDateString('en-IN', { month: 'short', year: '2-digit', timeZone: 'UTC' }) : formatDate(d).slice(0, 6))

  function onMove(e) {
    const rect = e.currentTarget.getBoundingClientRect()
    const px = ((e.clientX - rect.left) / rect.width) * W
    const i = Math.round(((px - PAD.left) / innerW) * (data.length - 1))
    setHover(Math.max(0, Math.min(data.length - 1, i)))
  }

  const ticks = [...new Set([0, Math.floor((data.length - 1) / 2), data.length - 1])]
  const hp = hover != null ? data[hover] : null

  return (
    <div className="relative">
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="h-auto w-full"
        role="img"
        aria-label={`${label}: ${formatINR(total)} in total over ${data.length} ${unit}s, highest ${formatINR(max)}`}
        onMouseMove={onMove}
        onMouseLeave={() => setHover(null)}
        onTouchMove={(e) => onMove(e.touches[0] && { currentTarget: e.currentTarget, clientX: e.touches[0].clientX })}
      >
        <defs>
          <linearGradient id={`g${gid}`} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#0F766E" stopOpacity="0.28" />
            <stop offset="100%" stopColor="#0F766E" stopOpacity="0" />
          </linearGradient>
        </defs>
        {[0.25, 0.5, 0.75].map((f) => (
          <line key={f} x1={PAD.left} x2={W - PAD.right} y1={PAD.top + innerH * f} y2={PAD.top + innerH * f} className="stroke-neutral-200" strokeDasharray="3 4" />
        ))}
        <line x1={PAD.left} x2={W - PAD.right} y1={PAD.top + innerH} y2={PAD.top + innerH} className="stroke-neutral-200" />
        <path d={area} fill={`url(#g${gid})`} className="animate-fade-in" />
        <path d={line} fill="none" className="stroke-primary-600" strokeWidth="2.5" strokeLinejoin="round" strokeLinecap="round" pathLength="1" strokeDasharray="1" style={{ animation: 'draw-line 1.2s ease-out both' }} />
        {ticks.map((i) => (
          <text key={i} x={x(i)} y={H - 6} textAnchor={i === 0 ? 'start' : i === data.length - 1 ? 'end' : 'middle'} className="fill-neutral-500 text-[11px]">
            {fmtDay(data[i].day)}
          </text>
        ))}
        {hp && (
          <g>
            <line x1={x(hover)} x2={x(hover)} y1={PAD.top} y2={PAD.top + innerH} className="stroke-primary-600/40" />
            <circle cx={x(hover)} cy={y(hp.amount)} r="5" className="fill-white stroke-primary-600" strokeWidth="2.5" />
          </g>
        )}
      </svg>
      <p className="sr-only">{`Highest point ${formatINR(max)}`}</p>
      {hp && (
        <div
          className="pointer-events-none absolute -top-1 z-10 -translate-x-1/2 rounded bg-neutral-900 px-2.5 py-1.5 text-xs text-white shadow-md"
          style={{ left: `${(x(hover) / W) * 100}%` }}
          role="status"
        >
          <p className="font-semibold tabular">{formatINR(hp.amount)}</p>
          <p className="text-neutral-200">
            {formatDate(hp.day)} · {hp.count} donation{hp.count === 1 ? '' : 's'}
          </p>
        </div>
      )}
      <p className="mt-1 text-right text-xs text-neutral-500 tabular">Peak {compactINR(max)}</p>
    </div>
  )
}
