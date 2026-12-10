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

async function firstFourBytes(data) {
  if (data instanceof ArrayBuffer) return new Uint8Array(data.slice(0, 4))
  if (data instanceof Uint8Array) return data.subarray(0, 4)
  if (typeof Blob !== 'undefined' && data instanceof Blob) {
    const slice = data.slice(0, 4)
    if (typeof slice.arrayBuffer === 'function') return new Uint8Array(await slice.arrayBuffer())
    return new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(new Uint8Array(reader.result))
      reader.onerror = () => reject(new Error('Could not read receipt data.'))
      reader.readAsArrayBuffer(slice)
    })
  }
  return new Uint8Array(0)
}

/** Downloads the PDF receipt as a verified application/pdf Blob. */
export async function downloadReceipt(id) {
  const { data } = await client.get(`/donations/${id}/receipt`, {
    responseType: 'arraybuffer',
    headers: { Accept: 'application/pdf' },
  })
  const head = await firstFourBytes(data)
  // %PDF magic bytes: 0x25 0x50 0x44 0x46
  if (head.length < 4 || head[0] !== 0x25 || head[1] !== 0x50 || head[2] !== 0x44 || head[3] !== 0x46) {
    throw new Error('The receipt PDF could not be generated properly. Please try again.')
  }
  return new Blob([data], { type: 'application/pdf' })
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
