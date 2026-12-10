import clsx from 'clsx'
import CountUp from '../common/CountUp'
import Reveal from '../common/Reveal'

const TONES = {
  primary: 'bg-primary-50 text-primary-700',
  accent: 'bg-accent-500/15 text-warning',
  info: 'bg-info/10 text-info',
  success: 'bg-success/10 text-success',
  danger: 'bg-danger/10 text-danger',
}

/**
 * One headline number on a dashboard: icon, label, a counting-up value and a short hint.
 * `format` is "inr" or "int" (see CountUp).
 */
export default function StatCard({ icon: Icon, label, value, format = 'int', hint, tone = 'primary', delay = 0, className }) {
  return (
    <Reveal delay={delay} className={clsx('lift rounded border border-neutral-200 bg-white p-4 shadow-sm', className)}>
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-sm text-neutral-500">{label}</p>
          <p className="mt-1 truncate text-2xl font-semibold text-neutral-900 tabular">
            <CountUp value={value} format={format} />
          </p>
        </div>
        {Icon && (
          <span className={clsx('flex h-10 w-10 shrink-0 items-center justify-center rounded-full', TONES[tone])}>
            <Icon className="h-5 w-5" aria-hidden="true" />
          </span>
        )}
      </div>
      {hint && <p className="mt-2 text-xs text-neutral-500">{hint}</p>}
    </Reveal>
  )
}
