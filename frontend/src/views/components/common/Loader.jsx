import clsx from 'clsx'
import { Loader2 } from 'lucide-react'

/** Loader: spinner with an accessible label. Use inline or centered in a section. */
export default function Loader({ label = 'Loading…', className }) {
  return (
    <div role="status" className={clsx('flex items-center gap-2 text-neutral-500', className)}>
      <Loader2 className="h-5 w-5 animate-spin" aria-hidden="true" />
      <span className="text-sm">{label}</span>
    </div>
  )
}
