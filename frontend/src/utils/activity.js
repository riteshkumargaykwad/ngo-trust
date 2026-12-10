const LABELS = {
  'donation.success': 'Donation received',
  'donation.failed': 'Payment failed',
  'donation.refund': 'Donation refunded',
  'subscription.cancel': 'Monthly gift cancelled',
  'subscription.pause': 'Monthly gift paused',
  'ngo.create': 'NGO registered',
  'ngo.update': 'NGO details updated',
  'ngo.approve': 'NGO approved',
  'ngo.reject': 'NGO rejected',
  'ngo.document_upload': 'NGO document uploaded',
  'campaign.create': 'Campaign created',
  'campaign.update': 'Campaign updated',
  'campaign.publish': 'Campaign published',
  'campaign.cover_upload': 'Campaign photo updated',
  'user.register': 'Account created',
  'user.login': 'User signed in',
  'user.account_locked': 'Account temporarily locked',
  'user.password_reset': 'Password reset completed',
  'category.create': 'Category added',
}

/** Plain-language label for an audit action such as "ngo.approve". Unknown actions are tidied up. */
export function activityLabel(action) {
  if (LABELS[action]) return LABELS[action]
  const text = String(action ?? '').replace(/[._]/g, ' ').trim()
  return text.charAt(0).toUpperCase() + text.slice(1)
}

const ROLE_WORDS = { donor: 'a donor', ngo_admin: 'an NGO admin', platform_admin: 'an administrator' }

/** "by a donor", or "by the system" when there is no human actor. */
export function activityActor(role) {
  return `by ${ROLE_WORDS[role] ?? 'the system'}`
}

/** "5 min ago", "3 h ago", "2 days ago" (falls back to the date after 30 days). */
export function timeAgo(iso, now = Date.now()) {
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return ''
  const s = Math.max(0, Math.round((now - t) / 1000))
  if (s < 60) return 'just now'
  const m = Math.round(s / 60)
  if (m < 60) return `${m} min ago`
  const h = Math.round(m / 60)
  if (h < 24) return `${h} h ago`
  const d = Math.round(h / 24)
  if (d <= 30) return d === 1 ? '1 day ago' : `${d} days ago`
  return new Date(iso).toLocaleDateString('en-IN', { day: '2-digit', month: 'short', year: 'numeric' })
}
