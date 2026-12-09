import { AlertCircle } from 'lucide-react'
import Button from './Button'

/** ErrorMessage: plain-language error with an optional retry (never show raw server errors). */
export default function ErrorMessage({ message, onRetry }) {
  return (
    <div role="alert" className="flex items-start gap-3 rounded border border-danger/30 bg-danger/10 p-4 text-neutral-900">
      <AlertCircle className="mt-0.5 h-5 w-5 shrink-0 text-danger" aria-hidden="true" />
      <div className="flex-1">
        <p className="text-sm">{message || 'Something went wrong. Please try again.'}</p>
        {onRetry && (
          <Button variant="secondary" size="sm" className="mt-3" onClick={onRetry}>
            Try again
          </Button>
        )}
      </div>
    </div>
  )
}
