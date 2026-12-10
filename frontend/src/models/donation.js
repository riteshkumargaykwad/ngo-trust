// Shapes of donation data as returned by the API (docs/api/openapi.yaml).
// Money values stay strings ("1250.00") and are formatted only for display.

export const MAX_DONATION = 1000000 // INR 10,00,000, the same limit the server enforces

export function toCheckout(raw) {
  if (!raw) return null
  return {
    provider: raw.provider,
    orderId: raw.order_id,
    keyId: raw.key_id ?? '',
    currency: raw.currency,
    amountPaise: Number(raw.amount_paise),
  }
}

export function toAllocation(raw) {
  return { id: String(raw.id), milestoneId: raw.milestone_id ?? null, amount: raw.amount, status: raw.status }
}

export function toDonation(raw) {
  return {
    id: String(raw.id),
    campaign: raw.campaign ? { id: String(raw.campaign.id), title: raw.campaign.title, ngoName: raw.campaign.ngo_name ?? '' } : null,
    amount: raw.amount,
    currency: raw.currency,
    type: raw.type,
    status: raw.status,
    isAnonymous: Boolean(raw.is_anonymous),
    receiptNo: raw.receipt_no ?? null,
    failureReason: raw.failure_reason ?? '',
    subscriptionId: raw.subscription_id ?? null,
    paidAt: raw.paid_at ?? null,
    refundedAt: raw.refunded_at ?? null,
    createdAt: raw.created_at,
    allocations: (raw.allocations ?? []).map(toAllocation),
    checkout: toCheckout(raw.checkout),
  }
}

export function toSubscription(raw) {
  return {
    id: String(raw.id),
    campaign: raw.campaign ? { id: String(raw.campaign.id), title: raw.campaign.title } : null,
    amount: raw.amount,
    frequency: raw.frequency,
    status: raw.status,
    nextChargeAt: raw.next_charge_at,
    createdAt: raw.created_at,
  }
}

/** A donation that can still be paid (the donor never finished, or the payment failed). */
export function isPayable(donation) {
  return (donation.status === 'initiated' || donation.status === 'failed') && Boolean(donation.checkout)
}

/** True for donations that have a receipt to download. */
export function hasReceipt(donation) {
  return donation.status === 'success' || donation.status === 'refunded'
}
