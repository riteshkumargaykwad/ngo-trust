import clsx from 'clsx'
import { ChevronLeft, ChevronRight } from 'lucide-react'

/** The page numbers to show: always first and last, and a window around the current page. */
export function pageWindow(page, total, span = 1) {
  const pages = new Set([1, total])
  for (let p = page - span; p <= page + span; p++) if (p >= 1 && p <= total) pages.add(p)
  const sorted = [...pages].sort((a, b) => a - b)
  const out = []
  sorted.forEach((p, i) => {
    if (i > 0 && p - sorted[i - 1] > 1) out.push('gap')
    out.push(p)
  })
  return out
}

/** Pagination: previous / numbers / next. Renders nothing when there is only one page. */
export default function Pagination({ page, totalPages, onPageChange }) {
  if (!totalPages || totalPages <= 1) return null
  const btn = 'inline-flex h-9 min-w-9 items-center justify-center rounded border px-2 text-sm font-medium'
  return (
    <nav aria-label="Pagination" className="flex flex-wrap items-center justify-center gap-1">
      <button
        type="button"
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
        aria-label="Previous page"
        className={clsx(btn, 'border-neutral-200 bg-white text-neutral-900 hover:bg-neutral-50 disabled:opacity-50')}
      >
        <ChevronLeft className="h-4 w-4" aria-hidden="true" />
      </button>
      {pageWindow(page, totalPages).map((p, i) =>
        p === 'gap' ? (
          <span key={`gap-${i}`} className="px-1 text-neutral-500" aria-hidden="true">
            …
          </span>
        ) : (
          <button
            key={p}
            type="button"
            onClick={() => onPageChange(p)}
            aria-label={`Page ${p}`}
            aria-current={p === page ? 'page' : undefined}
            className={clsx(btn, p === page ? 'border-primary-600 bg-primary-600 text-white' : 'border-neutral-200 bg-white text-neutral-900 hover:bg-neutral-50')}
          >
            {p}
          </button>
        ),
      )}
      <button
        type="button"
        disabled={page >= totalPages}
        onClick={() => onPageChange(page + 1)}
        aria-label="Next page"
        className={clsx(btn, 'border-neutral-200 bg-white text-neutral-900 hover:bg-neutral-50 disabled:opacity-50')}
      >
        <ChevronRight className="h-4 w-4" aria-hidden="true" />
      </button>
    </nav>
  )
}
