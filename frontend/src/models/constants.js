// Single source of truth for status chip colors (docs/design/ui-style-guide.md, section 2).
// Components must read colors from here, never hard-code them.

export const CHIP_TONES = ['success', 'info', 'warning', 'danger', 'neutral']

export const STATUS_TONES = {
  ngo: { pending: 'warning', verified: 'success', rejected: 'danger', suspended: 'neutral' },
  campaign: { draft: 'neutral', active: 'info', completed: 'success', closed: 'neutral' },
  donation: { initiated: 'warning', success: 'success', failed: 'danger', refunded: 'neutral' },
  milestone: {
    planned: 'neutral',
    in_progress: 'info',
    submitted: 'warning',
    verified: 'success',
    rejected: 'danger',
  },
  allocation: { reserved: 'warning', released: 'success', reversed: 'neutral' },
  subscription: { active: 'success', paused: 'warning', cancelled: 'neutral' },
  score: {
    Excellent: 'success',
    Good: 'info',
    'Needs improvement': 'warning',
    Poor: 'danger',
    'New NGO': 'neutral',
  },
}

export const STATUS_LABELS = {
  in_progress: 'In progress',
}

/** Human label for a raw status value, e.g. "in_progress" -> "In progress". */
export function statusLabel(value) {
  if (STATUS_LABELS[value]) return STATUS_LABELS[value]
  if (!value) return ''
  const text = String(value).replace(/_/g, ' ')
  return text.charAt(0).toUpperCase() + text.slice(1)
}

/** Tone for an entity/status pair; unknown values fall back to neutral. */
export function statusTone(entity, value) {
  return STATUS_TONES[entity]?.[value] ?? 'neutral'
}

// Fixed vocabulary (style guide, section 7): use these words everywhere.
export const TERMS = {
  donation: 'Donation',
  allocation: 'Allocation',
  milestone: 'Milestone',
  expense: 'Expense',
  evidence: 'Evidence',
  verified: 'Verified',
  released: 'Released',
  auditTrail: 'Audit trail',
}

// The unified donation journey (shown in the app's hero and trace pages).
export const JOURNEY = ['Donation', 'Allocation', 'Milestone', 'Expense', 'Evidence', 'Verification', 'Audit trail']
