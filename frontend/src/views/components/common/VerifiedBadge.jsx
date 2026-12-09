import { BadgeCheck } from 'lucide-react'

/** Verified badge (FR-2.4): icon plus the word "Verified", so it never relies on color alone. */
export default function VerifiedBadge({ className }) {
  return (
    <span className={`inline-flex items-center gap-1 text-xs font-medium text-success ${className ?? ''}`}>
      <BadgeCheck className="h-4 w-4" aria-hidden="true" />
      Verified
    </span>
  )
}
