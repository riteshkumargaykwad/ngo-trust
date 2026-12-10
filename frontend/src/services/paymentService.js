import client from './apiClient'
import { toDonation } from '../models/donation'

/** Sends what the checkout returned to the server, which checks the signature (FR-4.3). */
export async function verifyPayment({ donationId, orderId, paymentId, signature }) {
  const { data } = await client.post('/payments/verify', {
    donation_id: donationId,
    order_id: orderId,
    payment_id: paymentId,
    signature,
  })
  return toDonation(data.data)
}

/** Test checkout of the mock gateway: outcome is "success" or "failed". */
export async function mockPay(donationId, outcome) {
  const { data } = await client.post('/payments/mock/pay', { donation_id: donationId, outcome })
  return { outcome: data.data.outcome, paymentId: data.data.payment_id ?? '', signature: data.data.signature ?? '' }
}
