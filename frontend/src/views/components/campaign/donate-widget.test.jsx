import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import DonateWidget from './DonateWidget'
import { ApiError } from '../../../services/apiClient'
import { DONOR, NGO_ADMIN, makeAuth, renderWithProviders, sampleCampaign, sampleDonation } from '../../../test/render'

vi.mock('../../../services/donationService')
vi.mock('../../../services/paymentService')

import * as donationService from '../../../services/donationService'
import * as paymentService from '../../../services/paymentService'

const campaign = sampleCampaign({
  tiers: [
    { id: 't1', label: 'Screening', amount: '500.00', impactText: 'Screens one person' },
    { id: 't2', label: 'Surgery', amount: '5000.00', impactText: '' },
  ],
})

const donorUi = (c = campaign) => renderWithProviders(<DonateWidget campaign={c} />, { auth: makeAuth({ user: DONOR }) })
const amountInput = () => screen.getByLabelText(/^amount/i)

beforeEach(() => {
  vi.resetAllMocks()
  globalThis.URL.createObjectURL = vi.fn(() => 'blob:receipt')
  globalThis.URL.revokeObjectURL = vi.fn()
})
afterEach(() => {
  delete window.Razorpay
})

describe('DonateWidget: who sees what', () => {
  it('a signed-out visitor sees the tiers and is asked to log in', () => {
    renderWithProviders(<DonateWidget campaign={campaign} />)
    expect(screen.getByRole('heading', { name: 'Make a donation' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: /screening/i })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /log in to donate/i })).toHaveAttribute('href', '/login')
    expect(screen.queryByRole('button', { name: /donate now/i })).not.toBeInTheDocument()
  })

  it('an NGO admin is told donating needs a donor account', () => {
    renderWithProviders(<DonateWidget campaign={campaign} />, { auth: makeAuth({ user: NGO_ADMIN }) })
    expect(screen.getByText(/only donor accounts can donate/i)).toHaveTextContent('NGO admin')
    expect(screen.queryByLabelText(/^amount/i)).not.toBeInTheDocument()
    expect(screen.getByText('Screening')).toBeInTheDocument()
  })

  it.each(['closed', 'completed', 'draft'])('a %s campaign is not open for donations', (status) => {
    donorUi({ ...campaign, status })
    expect(screen.getByText(new RegExp(`${status} and is not accepting donations`, 'i'))).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /donate now/i })).not.toBeInTheDocument()
  })
})

describe('DonateWidget: choosing an amount', () => {
  it('starts on the first tier with its amount filled in and locked', () => {
    donorUi()
    expect(screen.getByRole('radio', { name: /screening/i })).toBeChecked()
    expect(amountInput()).toHaveValue('500')
    expect(amountInput()).toHaveAttribute('readonly')
  })

  it('picking another tier changes the amount; "Other amount" unlocks the field', async () => {
    donorUi()
    await userEvent.click(screen.getByRole('radio', { name: /surgery/i }))
    expect(amountInput()).toHaveValue('5000')
    await userEvent.click(screen.getByRole('radio', { name: /other amount/i }))
    expect(amountInput()).toHaveValue('')
    expect(amountInput()).not.toHaveAttribute('readonly')
    await userEvent.type(amountInput(), '750')
    expect(amountInput()).toHaveValue('750')
  })

  it('works for a campaign without tiers (custom amount only)', async () => {
    donorUi({ ...campaign, tiers: [] })
    expect(amountInput()).not.toHaveAttribute('readonly')
    expect(screen.queryByRole('radio')).not.toBeInTheDocument()
  })

  it.each([
    ['', /amount is required/i],
    ['abc', /enter an amount like 500/i],
    ['12.345', /enter an amount like 500/i],
    ['-5', /enter an amount like 500/i],
    ['99', /minimum donation is ₹100\.00/i],
    ['1000001', /maximum donation is ₹10,00,000\.00/i],
  ])('rejects "%s" without calling the server', async (value, message) => {
    donorUi()
    await userEvent.click(screen.getByRole('radio', { name: /other amount/i }))
    if (value) await userEvent.type(amountInput(), value)
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    expect(await screen.findByText(message)).toBeInTheDocument()
    expect(amountInput()).toHaveAttribute('aria-invalid', 'true')
    expect(donationService.createDonation).not.toHaveBeenCalled()
  })

  it('shows the minimum as a hint', () => {
    donorUi()
    expect(screen.getByText(/minimum ₹100\.00/i)).toBeInTheDocument()
  })
})

describe('DonateWidget: creating the donation', () => {
  it('sends the chosen tier and opens the payment step', async () => {
    donationService.createDonation.mockResolvedValue(sampleDonation())
    donorUi()
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    await waitFor(() =>
      expect(donationService.createDonation).toHaveBeenCalledWith('c1', { tierId: 't1', amount: '500', isAnonymous: false }),
    )
    const dialog = await screen.findByRole('dialog', { name: 'Complete your donation' })
    expect(within(dialog).getByText(/test payment: no real money is used/i)).toBeInTheDocument()
    expect(within(dialog).getByRole('button', { name: 'Pay ₹500.00' })).toBeInTheDocument()
  })

  it('sends a custom amount without a tier, and the anonymous flag', async () => {
    donationService.createDonation.mockResolvedValue(sampleDonation({ amount: '750.00' }))
    donorUi()
    await userEvent.click(screen.getByRole('radio', { name: /other amount/i }))
    await userEvent.type(amountInput(), ' 750 ')
    await userEvent.click(screen.getByLabelText(/give anonymously/i))
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    await waitFor(() => expect(donationService.createDonation).toHaveBeenCalledWith('c1', { amount: '750', isAnonymous: true }))
  })

  it('a monthly gift starts a subscription and pays its first month', async () => {
    donationService.subscribe.mockResolvedValue({ subscription: { id: 's1' }, donation: sampleDonation({ type: 'recurring' }) })
    donorUi()
    await userEvent.click(screen.getByLabelText(/make this a monthly gift/i))
    expect(screen.getByText(/each month we email you a link to pay/i)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Give monthly' }))
    await waitFor(() => expect(donationService.subscribe).toHaveBeenCalledWith('c1', { tierId: 't1', amount: '500', isAnonymous: false }))
    expect(donationService.createDonation).not.toHaveBeenCalled()
    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).getByText('Monthly gift')).toBeInTheDocument()
  })

  it('shows a server field error under the amount', async () => {
    donationService.createDonation.mockRejectedValue(
      new ApiError({ status: 422, code: 'VALIDATION_FAILED', message: 'Please correct the highlighted fields.', details: [{ field: 'amount', message: 'must be at least ₹100.00' }] }),
    )
    donorUi()
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    expect(await screen.findByText('Amount must be at least ₹100.00')).toBeInTheDocument()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('shows a closed-campaign conflict as an alert and does not open the payment step', async () => {
    donationService.createDonation.mockRejectedValue(new ApiError({ status: 409, code: 'CONFLICT', message: 'This campaign is not accepting donations.' }))
    donorUi()
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    const alerts = await screen.findAllByRole('alert')
    expect(alerts.some((a) => /not accepting donations/i.test(a.textContent))).toBe(true)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('disables the button while the request is running (no double submit)', async () => {
    let resolve
    donationService.createDonation.mockReturnValue(new Promise((r) => (resolve = r)))
    donorUi()
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    const busy = await screen.findByRole('button', { name: 'Donate now' })
    expect(busy).toBeDisabled()
    expect(busy).toHaveAttribute('aria-busy', 'true')
    await userEvent.click(busy)
    expect(donationService.createDonation).toHaveBeenCalledTimes(1)
    resolve(sampleDonation())
    await screen.findByRole('dialog')
  })
})

describe('Checkout: mock gateway', () => {
  async function openCheckout(donation = sampleDonation()) {
    donationService.createDonation.mockResolvedValue(donation)
    const view = donorUi()
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    const dialog = await screen.findByRole('dialog', { name: 'Complete your donation' })
    return { ...view, dialog }
  }

  it('pays, verifies the signature with the server and shows the receipt (AC4.11)', async () => {
    paymentService.mockPay.mockResolvedValue({ outcome: 'success', paymentId: 'pay_1', signature: 'sig_1' })
    paymentService.verifyPayment.mockResolvedValue(
      sampleDonation({ status: 'success', receiptNo: 'TN-2026-000042', paidAt: '2026-05-10T10:01:00Z', checkout: null }),
    )
    const { dialog, queryClient } = await openCheckout()
    const spy = vi.spyOn(queryClient, 'invalidateQueries')

    await userEvent.click(within(dialog).getByRole('button', { name: 'Pay ₹500.00' }))

    expect(await screen.findByRole('dialog', { name: 'Thank you for your donation!' })).toBeInTheDocument()
    expect(paymentService.mockPay).toHaveBeenCalledWith('d1', 'success')
    expect(paymentService.verifyPayment).toHaveBeenCalledWith({ donationId: 'd1', orderId: 'order_mock_1', paymentId: 'pay_1', signature: 'sig_1' })
    expect(screen.getByText('TN-2026-000042')).toBeInTheDocument()
    expect(screen.getByText(/your payment of ₹500\.00 was received/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /view my donations/i })).toHaveAttribute('href', '/donations')
    // the campaign page numbers are refetched
    const keys = spy.mock.calls.map((c) => JSON.stringify(c[0].queryKey))
    expect(keys).toContain('["campaign","c1"]')
    expect(keys).toContain('["campaigns"]')
    expect(keys).toContain('["my-donations"]')
  })

  it('downloads the receipt as a PDF file', async () => {
    paymentService.mockPay.mockResolvedValue({ outcome: 'success', paymentId: 'pay_1', signature: 'sig_1' })
    paymentService.verifyPayment.mockResolvedValue(sampleDonation({ status: 'success', receiptNo: 'TN-2026-000042', checkout: null }))
    donationService.downloadReceipt.mockResolvedValue(new Blob(['%PDF-'], { type: 'application/pdf' }))
    const { dialog } = await openCheckout()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Pay ₹500.00' }))
    await userEvent.click(await screen.findByRole('button', { name: 'Download receipt' }))
    await waitFor(() => expect(donationService.downloadReceipt).toHaveBeenCalledWith('d1'))
    expect(URL.createObjectURL).toHaveBeenCalled()
  })

  it('a failed test payment keeps the donation unpaid and can be retried', async () => {
    paymentService.mockPay.mockResolvedValue({ outcome: 'failed', paymentId: '', signature: '' })
    const { dialog } = await openCheckout()
    await userEvent.click(within(dialog).getByRole('button', { name: /simulate a failed payment/i }))

    expect(await screen.findByRole('dialog', { name: 'Payment not completed' })).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent(/nothing was charged/i)
    expect(paymentService.mockPay).toHaveBeenCalledWith('d1', 'failed')
    expect(paymentService.verifyPayment).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('button', { name: 'Pay ₹500.00' })).toBeInTheDocument()
  })

  it('shows the server message when the signature check fails (AC4.2)', async () => {
    paymentService.mockPay.mockResolvedValue({ outcome: 'success', paymentId: 'pay_1', signature: 'bad' })
    paymentService.verifyPayment.mockRejectedValue(new ApiError({ status: 400, code: 'BAD_REQUEST', message: 'We could not verify this payment, so the donation was not recorded.' }))
    const { dialog } = await openCheckout()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Pay ₹500.00' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/could not verify this payment/i)
    expect(screen.queryByText(/thank you for your donation/i)).not.toBeInTheDocument()
  })

  it('cannot be dismissed while the payment is being confirmed', async () => {
    let resolve
    paymentService.mockPay.mockReturnValue(new Promise((r) => (resolve = r)))
    const { dialog } = await openCheckout()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Pay ₹500.00' }))
    expect(await screen.findByText(/confirming your payment/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Close dialog' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeDisabled()
    resolve({ outcome: 'failed' })
  })

  it('Cancel closes the dialog and the donation stays unpaid', async () => {
    const { dialog } = await openCheckout()
    expect(within(dialog).getByText(/finish this donation later from my donations/i)).toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(paymentService.verifyPayment).not.toHaveBeenCalled()
  })
})

describe('Checkout: Razorpay', () => {
  const rzpDonation = () => sampleDonation({ checkout: { provider: 'razorpay', orderId: 'order_R1', keyId: 'rzp_test_abc', currency: 'INR', amountPaise: 50000 } })
  let opened

  beforeEach(() => {
    opened = null
    window.Razorpay = vi.fn(function Razorpay(options) {
      this.on = vi.fn()
      this.open = () => {
        opened = options
      }
    })
  })

  async function start() {
    donationService.createDonation.mockResolvedValue(rzpDonation())
    donorUi()
    await userEvent.click(screen.getByRole('button', { name: 'Donate now' }))
    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).queryByText(/test payment/i)).not.toBeInTheDocument()
    await userEvent.click(within(dialog).getByRole('button', { name: /pay ₹500\.00 securely/i }))
    await waitFor(() => expect(opened).not.toBeNull())
  }

  it('opens the checkout with the order, then verifies what it returns', async () => {
    paymentService.verifyPayment.mockResolvedValue(sampleDonation({ status: 'success', receiptNo: 'TN-2026-000007', checkout: null }))
    await start()
    expect(opened).toMatchObject({ key: 'rzp_test_abc', order_id: 'order_R1', amount: 50000, currency: 'INR', name: 'Trust-NGO' })
    expect(opened.prefill).toMatchObject({ email: DONOR.email })

    opened.handler({ razorpay_payment_id: 'pay_R', razorpay_order_id: 'order_R1', razorpay_signature: 'sigR' })
    expect(await screen.findByText('TN-2026-000007')).toBeInTheDocument()
    expect(paymentService.verifyPayment).toHaveBeenCalledWith({ donationId: 'd1', orderId: 'order_R1', paymentId: 'pay_R', signature: 'sigR' })
    expect(paymentService.mockPay).not.toHaveBeenCalled()
  })

  it('closing the Razorpay window says nothing was taken', async () => {
    await start()
    opened.modal.ondismiss()
    expect(await screen.findByRole('alert')).toHaveTextContent(/closed the payment window/i)
    expect(paymentService.verifyPayment).not.toHaveBeenCalled()
  })

  it('shows the gateway reason when the payment fails', async () => {
    await start()
    const onFailed = window.Razorpay.mock.instances[0].on.mock.calls.find((c) => c[0] === 'payment.failed')[1]
    onFailed({ error: { description: 'Card declined by bank' } })
    expect(await screen.findByRole('alert')).toHaveTextContent(/card declined by bank/i)
  })
})
