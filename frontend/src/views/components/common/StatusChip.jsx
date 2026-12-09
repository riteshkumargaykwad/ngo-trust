import clsx from 'clsx'
import { statusLabel, statusTone } from '../../../models/constants'

const TONE_CLASSES = {
  success: 'bg-success/10 text-success border-success/30',
  info: 'bg-info/10 text-info border-info/30',
  warning: 'bg-warning/10 text-warning border-warning/30',
  danger: 'bg-danger/10 text-danger border-danger/30',
  neutral: 'bg-neutral-50 text-neutral-700 border-neutral-200',
}

/**
 * StatusChip: the only way to show a status. Color comes from models/constants.js
 * (the style guide's status table). The text label is always shown, so color never
 * carries meaning alone (accessibility).
 *   <StatusChip entity="milestone" value="in_progress" />
 */
export default function StatusChip({ entity, value, className }) {
  const tone = statusTone(entity, value)
  return (
    <span
      data-tone={tone}
      className={clsx(
        'inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium',
        TONE_CLASSES[tone],
        className,
      )}
    >
      {statusLabel(value)}
    </span>
  )
}
