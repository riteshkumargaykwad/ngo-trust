import clsx from 'clsx'

/** Dashboard banner: gradient, a short greeting and optional actions (style guide, section 9). */
export default function DashboardHeader({ eyebrow, title, subtitle, actions, className }) {
  return (
    <header className={clsx('relative overflow-hidden rounded bg-gradient-to-br from-primary-800 via-primary-700 to-primary-600 p-6 text-white shadow-md md:p-8', className)}>
      <div className="pointer-events-none absolute -right-10 -top-16 h-56 w-56 rounded-full bg-white/10 blur-2xl" aria-hidden="true" />
      <div className="pointer-events-none absolute -bottom-20 right-24 h-48 w-48 rounded-full bg-accent-500/20 blur-3xl" aria-hidden="true" />
      <div className="relative flex flex-wrap items-end justify-between gap-4">
        <div className="animate-fade-up">
          {eyebrow && <p className="text-sm font-medium text-primary-100">{eyebrow}</p>}
          <h1 className="mt-1 text-2xl font-semibold text-white md:text-3xl">{title}</h1>
          {subtitle && <p className="mt-2 max-w-xl text-primary-100">{subtitle}</p>}
        </div>
        {actions && <div className="flex flex-wrap gap-3">{actions}</div>}
      </div>
    </header>
  )
}
