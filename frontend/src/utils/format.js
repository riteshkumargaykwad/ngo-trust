// Display helpers. Money is always shown in Indian format with the rupee sign (style guide, section 7).

const inr = new Intl.NumberFormat('en-IN', {
  style: 'currency',
  currency: 'INR',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

/**
 * Formats a money value. The API sends money as a string like "125000.00"
 * so no precision is lost; we format it only for display.
 */
export function formatINR(value) {
  const n = typeof value === 'string' ? Number(value) : value
  if (n === null || n === undefined || Number.isNaN(n)) return '—'
  return inr.format(n)
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

/** "DD MMM YYYY" in UTC, e.g. 05 Mar 2026. Returns an em dash for empty/invalid input. */
export function formatDate(value) {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '—'
  const day = String(d.getUTCDate()).padStart(2, '0')
  return `${day} ${MONTHS[d.getUTCMonth()]} ${d.getUTCFullYear()}`
}

/** Percentage 0..100, clamped, for progress bars. */
export function percent(part, whole) {
  const p = Number(part)
  const w = Number(whole)
  if (!Number.isFinite(p) || !Number.isFinite(w) || w <= 0) return 0
  return Math.max(0, Math.min(100, Math.round((p / w) * 100)))
}

/** "12 days left", "1 day left", "Ends today" or "Ended". */
export function daysLeftLabel(days, status = 'active') {
  if (status !== 'active') return 'Ended'
  if (days <= 0) return 'Ends today'
  return days === 1 ? '1 day left' : `${days} days left`
}

/** 1536 -> "1.5 KB". */
export function formatBytes(n) {
  if (!Number.isFinite(n) || n < 0) return '—'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / (1024 * 1024)).toFixed(1)} MB`
}
