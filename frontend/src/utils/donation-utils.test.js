import { afterEach, describe, expect, it, vi } from 'vitest'
import { PaymentCancelledError, PaymentFailedError, loadRazorpay, openRazorpay } from './razorpay'
import { validateDonationAmount } from './validators'
import { hasReceipt, isPayable, toDonation, toSubscription } from '../models/donation'

afterEach(() => {
  delete window.Razorpay
  document.head.querySelectorAll('script[src*="razorpay"]').forEach((s) => s.remove())
})

describe('loadRazorpay', () => {
  it('reuses the script when it is already loaded', async () => {
    window.Razorpay = function Razorpay() {}
    expect(await loadRazorpay()).toBe(window.Razorpay)
    expect(document.head.querySelector('script[src*="razorpay"]')).toBeNull()
  })

  it('adds the script tag once and resolves when it loads', async () => {
    const promise = loadRazorpay()
    const script = document.head.querySelector('script[src="https://checkout.razorpay.com/v1/checkout.js"]')
    expect(script).not.toBeNull()
    window.Razorpay = function Razorpay() {}
    script.onload()
    await expect(promise).resolves.toBe(window.Razorpay)
  })

  it('reports a script that cannot be loaded', async () => {
    const promise = loadRazorpay()
    document.head.querySelector('script[src*="razorpay"]').onerror()
    await expect(promise).rejects.toThrow(/could not load the payment window/i)
  })

  it('reports a script that loaded without defining Razorpay', async () => {
    const promise = loadRazorpay()
    document.head.querySelector('script[src*="razorpay"]').onload()
    await expect(promise).rejects.toThrow(/did not load/i)
  })
})

describe('openRazorpay', () => {
  const checkout = { keyId: 'k', orderId: 'o', amountPaise: 100, currency: 'INR' }

  it('resolves with the identifiers the server needs', async () => {
    window.Razorpay = vi.fn(function R(opts) {
      this.on = vi.fn()
      this.open = () => opts.handler({ razorpay_payment_id: 'p', razorpay_order_id: 'o', razorpay_signature: 's' })
    })
    await expect(openRazorpay({ checkout, name: 'Trust-NGO' })).resolves.toEqual({ paymentId: 'p', orderId: 'o', signature: 's' })
  })

  it('rejects when the window is closed', async () => {
    window.Razorpay = vi.fn(function R(opts) {
      this.on = vi.fn()
      this.open = () => opts.modal.ondismiss()
    })
    await expect(openRazorpay({ checkout })).rejects.toBeInstanceOf(PaymentCancelledError)
  })

  it('rejects with the gateway message on a failed payment, and tolerates a missing description', async () => {
    window.Razorpay = vi.fn(function R() {
      this.on = (event, cb) => {
        this.cb = cb
      }
      this.open = () => this.cb({ error: { description: 'Declined' } })
    })
    await expect(openRazorpay({ checkout })).rejects.toThrow('Declined')
    window.Razorpay = vi.fn(function R() {
      this.on = (event, cb) => {
        this.cb = cb
      }
      this.open = () => this.cb({})
    })
    await expect(openRazorpay({ checkout })).rejects.toBeInstanceOf(PaymentFailedError)
  })
})

describe('validateDonationAmount', () => {
  it.each([
    ['500', ''],
    ['500.5', ''],
    ['100', ''],
    ['1000000', ''],
    [' 250 ', ''],
  ])('accepts %s', (v, out) => expect(validateDonationAmount(v, '100.00')).toBe(out))

  it.each(['', '  ', 'abc', '1e3', '1,000', '-1', '0', '0.00', '99.99', '10000001', '1000000.01', '5.123'])('rejects "%s"', (v) =>
    expect(validateDonationAmount(v, '100.00')).not.toBe(''),
  )
})

describe('donation model', () => {
  const raw = {
    id: 'd1', campaign: { id: 'c1', title: 'T', ngo_name: 'N' }, amount: '500.00', currency: 'INR', type: 'one_time', status: 'initiated',
    is_anonymous: true, receipt_no: null, failure_reason: null, subscription_id: null, paid_at: null, refunded_at: null,
    created_at: '2026-01-01T00:00:00Z', allocations: [{ id: 'a1', milestone_id: null, amount: '500.00', status: 'reserved' }],
    checkout: { provider: 'mock', order_id: 'o1', currency: 'INR', amount_paise: 50000 },
  }

  it('normalizes the API shape', () => {
    const d = toDonation(raw)
    expect(d).toMatchObject({ id: 'd1', amount: '500.00', isAnonymous: true, receiptNo: null, failureReason: '' })
    expect(d.campaign).toEqual({ id: 'c1', title: 'T', ngoName: 'N' })
    expect(d.checkout).toEqual({ provider: 'mock', orderId: 'o1', keyId: '', currency: 'INR', amountPaise: 50000 })
    expect(d.allocations).toEqual([{ id: 'a1', milestoneId: null, amount: '500.00', status: 'reserved' }])
  })

  it('copes with missing optional parts', () => {
    const d = toDonation({ ...raw, campaign: null, checkout: undefined, allocations: undefined })
    expect(d.campaign).toBeNull()
    expect(d.checkout).toBeNull()
    expect(d.allocations).toEqual([])
  })

  it('knows which donations can be paid and which have receipts', () => {
    const d = (status, checkout = raw.checkout) => toDonation({ ...raw, status, checkout })
    expect(isPayable(d('initiated'))).toBe(true)
    expect(isPayable(d('failed'))).toBe(true)
    expect(isPayable(d('success', null))).toBe(false)
    expect(isPayable(d('initiated', null))).toBe(false)
    expect(hasReceipt(d('success'))).toBe(true)
    expect(hasReceipt(d('refunded'))).toBe(true)
    expect(hasReceipt(d('initiated'))).toBe(false)
    expect(hasReceipt(d('failed'))).toBe(false)
  })

  it('normalizes a subscription', () => {
    expect(toSubscription({ id: 's', campaign: { id: 'c', title: 'T' }, amount: '300.00', frequency: 'monthly', status: 'active', next_charge_at: 'x', created_at: 'y' })).toEqual({
      id: 's', campaign: { id: 'c', title: 'T' }, amount: '300.00', frequency: 'monthly', status: 'active', nextChargeAt: 'x', createdAt: 'y',
    })
  })
})
