import { percent } from '../../../utils/format'

/** ProgressBar: primary color with a percent label (style guide, section 5). */
export default function ProgressBar({ value, max = 100, label }) {
  const pct = percent(value, max)
  return (
    <div>
      <div
        role="progressbar"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={pct}
        aria-label={label || 'Progress'}
        className="h-2.5 w-full overflow-hidden rounded-full bg-neutral-200"
      >
        <div className="h-full origin-left animate-grow-x rounded-full bg-gradient-to-r from-primary-600 to-primary-700" style={{ width: `${pct}%` }} />
      </div>
      <p className="mt-1 text-xs text-neutral-500 tabular">{pct}%</p>
    </div>
  )
}
