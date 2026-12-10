import clsx from 'clsx'
import { formatINR } from '../../../utils/format'

/**
 * One selectable donation tier (style guide, section 5): label, amount and impact text.
 * It is a radio button, so keyboard and screen-reader users can pick it like any radio.
 */
export default function TierCard({ tier, name, selected, onSelect, disabled = false }) {
  const id = `${name}-${tier.id}`
  return (
    <label
      htmlFor={id}
      className={clsx(
        'flex cursor-pointer items-start gap-3 rounded border p-3',
        selected ? 'border-primary-600 bg-primary-50' : 'border-neutral-200 bg-white hover:bg-neutral-50',
        disabled && 'cursor-not-allowed opacity-60',
      )}
    >
      <input
        id={id}
        type="radio"
        name={name}
        value={tier.id}
        checked={selected}
        disabled={disabled}
        onChange={() => onSelect(tier)}
        className="mt-1 h-4 w-4 accent-primary-600"
      />
      <span className="flex-1">
        <span className="flex items-baseline justify-between gap-2">
          <span className="font-medium text-neutral-900">{tier.label}</span>
          <span className="font-semibold text-neutral-900 tabular">{formatINR(tier.amount)}</span>
        </span>
        {tier.impactText && <span className="mt-1 block text-sm text-neutral-500">{tier.impactText}</span>}
      </span>
    </label>
  )
}
