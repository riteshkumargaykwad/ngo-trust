import clsx from 'clsx'
import { Loader2 } from 'lucide-react'

const VARIANTS = {
  primary: 'bg-primary-600 text-white hover:bg-primary-700 disabled:hover:bg-primary-600',
  secondary: 'bg-white text-neutral-900 border border-neutral-200 hover:bg-neutral-50',
  danger: 'bg-danger text-white hover:opacity-90',
  ghost: 'bg-transparent text-primary-600 hover:bg-primary-50',
  // for use on dark photo or gradient backgrounds (hero, dashboard banners)
  light: 'bg-white text-primary-700 hover:bg-primary-50',
  glass: 'border border-white/40 bg-white/10 text-white backdrop-blur hover:bg-white/20',
}
const SIZES = { sm: 'px-3 py-1.5 text-sm', md: 'px-4 py-2 text-base' }

/**
 * Button (style guide, section 5): variants primary, secondary, danger, ghost, light and glass (the last two only on dark backgrounds); sizes sm, md.
 * While `loading` it shows a spinner and is disabled, so actions can't be sent twice.
 */
export default function Button({
  variant = 'primary',
  size = 'md',
  loading = false,
  disabled = false,
  type = 'button',
  className,
  children,
  ...rest
}) {
  return (
    <button
      type={type}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={clsx(
        'inline-flex items-center justify-center gap-2 rounded font-medium transition-colors',
        'disabled:cursor-not-allowed disabled:opacity-60',
        VARIANTS[variant],
        SIZES[size],
        className,
      )}
      {...rest}
    >
      {loading && <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />}
      {children}
    </button>
  )
}
