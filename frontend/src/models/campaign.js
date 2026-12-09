// Shapes of campaign data as returned by the API (docs/api/openapi.yaml).
// Money values stay strings ("100000.00") so no precision is lost; they are formatted only for display.

export const SORT_OPTIONS = [
  { value: 'newest', label: 'Newest' },
  { value: 'ending_soon', label: 'Ending soon' },
  { value: 'most_funded', label: 'Most funded' },
]

/** Normalizes an API category so views never depend on raw response details. */
export function toCategory(raw) {
  return { id: String(raw.id), name: String(raw.name), slug: String(raw.slug) }
}

export function toTier(raw) {
  return { id: String(raw.id), label: raw.label, amount: raw.amount, impactText: raw.impact_text ?? '' }
}

export function toCampaign(raw) {
  return {
    id: String(raw.id),
    title: raw.title,
    description: raw.description,
    coverUrl: raw.cover_url ?? null,
    category: raw.category ? toCategory(raw.category) : null,
    ngo: raw.ngo ? { id: String(raw.ngo.id), name: raw.ngo.name, verified: Boolean(raw.ngo.verified) } : null,
    targetAmount: raw.target_amount,
    raisedAmount: raw.raised_amount,
    minDonation: raw.min_donation,
    progressPercent: Number(raw.progress_percent) || 0,
    daysLeft: Number(raw.days_left) || 0,
    startDate: raw.start_date,
    endDate: raw.end_date,
    status: raw.status,
    publishedAt: raw.published_at ?? null,
    tiers: (raw.tiers ?? []).map(toTier),
  }
}
