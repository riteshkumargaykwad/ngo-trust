import client from './apiClient'
import { toDonation, toSubscription } from '../models/donation'

/** Opens a payment order for a donation. `amount` and `tierId` are both optional but one is needed. */
export async function createDonation(campaignId, { tierId, amount, isAnonymous }) {
  const body = { is_anonymous: Boolean(isAnonymous) }
  if (tierId) body.tier_id = tierId
  if (amount) body.amount = amount
  const { data } = await client.post(`/campaigns/${campaignId}/donate`, body)
  return toDonation(data.data)
}

export async function fetchDonation(id) {
  const { data } = await client.get(`/donations/${id}`)
  return toDonation(data.data)
}

export async function listMyDonations({ page = 1, limit = 10 } = {}) {
  const { data } = await client.get('/me/donations', { params: { page, limit } })
  return { items: data.data.map(toDonation), meta: data.meta }
}

/** Downloads the PDF receipt as a Blob. */
export async function downloadReceipt(id) {
  const { data } = await client.get(`/donations/${id}/receipt`, { responseType: 'blob' })
  return data
}

/** Starts a monthly gift; the first month is paid through the normal checkout. */
export async function subscribe(campaignId, { tierId, amount, isAnonymous }) {
  const body = { campaign_id: campaignId, is_anonymous: Boolean(isAnonymous) }
  if (tierId) body.tier_id = tierId
  if (amount) body.amount = amount
  const { data } = await client.post('/subscriptions', body)
  return { subscription: toSubscription(data.data.subscription), donation: toDonation(data.data.donation) }
}

export async function listSubscriptions() {
  const { data } = await client.get('/subscriptions')
  return data.data.map(toSubscription)
}

export async function cancelSubscription(id) {
  const { data } = await client.post(`/subscriptions/${id}/cancel`)
  return toSubscription(data.data)
}
