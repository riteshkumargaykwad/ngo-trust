// Loads Razorpay's checkout script on demand and wraps it in a promise.
// Only used when the backend reports provider "razorpay"; the mock gateway has its own test panel.

const SCRIPT_URL = 'https://checkout.razorpay.com/v1/checkout.js'

export class PaymentCancelledError extends Error {
  constructor() {
    super('You closed the payment window. No money was taken.')
    this.name = 'PaymentCancelledError'
  }
}

export class PaymentFailedError extends Error {
  constructor(message) {
    super(message || 'The payment did not go through.')
    this.name = 'PaymentFailedError'
  }
}

/** Resolves with window.Razorpay, adding the script tag the first time. */
export function loadRazorpay() {
  if (typeof window !== 'undefined' && window.Razorpay) return Promise.resolve(window.Razorpay)
  return new Promise((resolve, reject) => {
    const script = document.createElement('script')
    script.src = SCRIPT_URL
    script.async = true
    script.onload = () => (window.Razorpay ? resolve(window.Razorpay) : reject(new Error('Razorpay did not load.')))
    script.onerror = () => reject(new Error('We could not load the payment window. Check your connection and try again.'))
    document.head.appendChild(script)
  })
}

/**
 * Opens the checkout for a prepared order. Resolves with what the server must verify
 * ({ paymentId, orderId, signature }); rejects with PaymentCancelledError when the donor closes
 * the window and with PaymentFailedError when the gateway reports a failed attempt.
 */
export async function openRazorpay({ checkout, name, description, prefill }) {
  const Razorpay = await loadRazorpay()
  return new Promise((resolve, reject) => {
    const instance = new Razorpay({
      key: checkout.keyId,
      order_id: checkout.orderId,
      amount: checkout.amountPaise,
      currency: checkout.currency,
      name,
      description,
      prefill,
      theme: { color: '#0F766E' },
      handler: (r) => resolve({ paymentId: r.razorpay_payment_id, orderId: r.razorpay_order_id, signature: r.razorpay_signature }),
      modal: { ondismiss: () => reject(new PaymentCancelledError()) },
    })
    if (typeof instance.on === 'function') {
      instance.on('payment.failed', (r) => reject(new PaymentFailedError(r?.error?.description)))
    }
    instance.open()
  })
}
