import clsx from 'clsx'
import { Inbox } from 'lucide-react'

/** EmptyState: every list and chart needs one (style guide, section 7). */
export default function EmptyState({ title, description, action, icon: Icon = Inbox, className }) {
  return (
    <div className={clsx('flex flex-col items-center gap-2 py-10 text-center', className)}>
      <Icon className="h-8 w-8 text-neutral-500" aria-hidden="true" />
      <p className="font-semibold text-neutral-900">{title}</p>
      {description && <p className="max-w-md text-sm text-neutral-500">{description}</p>}
      {action}
    </div>
  )
}
