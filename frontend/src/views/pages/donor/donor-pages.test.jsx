import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import AppRoutes from '../../../routes/AppRoutes'
import { ApiError } from '../../../services/apiClient'
import { DONOR, NGO_ADMIN, makeAuth, renderWithProviders, sampleDonation, sampleSubscription } from '../../../test/render'

vi.mock('../../../services/campaignService')
vi.mock('../../../services/ngoService')
vi.mock('../../../services/donationService')
vi.mock('../../../services/paymentService')

import * as donationService from '../../../services/donationService'
import * as paymentService from '../../../services/paymentService'

const meta = (total, page = 1, totalPages = 1) => ({ total, page, limit: 10, total_pages: totalPages })
const open = (route, user = DONOR) => renderWithProviders(<AppRoutes />, { route, auth: makeAuth({ user }) })

const paid = sampleDonation({ id: 'd1', status: 'success', receiptNo: 'TN-2026-000001', paidAt: '2026-05-10T10:01:00Z', checkout: null })
const unpaid = sampleDonation({ id: 'd2', status: 'initiated', amount: '750.00', createdAt: '2026-05-11T10:00:00Z' })
const failed = sampleDonation({ id: 'd3', status: 'failed', failureReason: 'Insufficient funds', amount: '200.00' })
const refunded = sampleDonation({ id: 'd4', status: 'refunded', receiptNo: 'TN-2026-000002', paidAt: '2026-05-01T10:00:00Z', checkout: null })

beforeEach(() => {
  vi.resetAllMocks()
  globalThis.URL.createObjectURL = vi.fn(() => 'blob:r')
  globalThis.URL.revokeObjectURL = vi.fn()
  donationService.listSubscriptions.mockResolvedValue([])
})

describe('My donations page', () => {
  it('shows a loading skeleton, then the donations with status and amounts', async () => {
    donationService.listMyDonations.mockResolvedValue({ items: [paid, unpaid, failed, refunded], meta: meta(4) })
    open('/donations')
    expect(screen.getByLabelText('Loading donations')).toBeInTheDocument()

    const table = await screen.findByRole('table', { name: /your donations/i })
    const rows = within(table).getAllByRole('row').slice(1)
    expect(rows).toHaveLength(4)
    expect(within(rows[0]).getByText('₹500.00')).toBeInTheDocument()
    expect(within(rows[0]).getByText('Success')).toBeInTheDocument()
    expect(within(rows[0]).getByText('Receipt TN-2026-000001')).toBeInTheDocument()
    expect(within(rows[0]).getByRole('link', { name: 'Eye camp for 500 people' })).toHaveAttribute('href', '/campaigns/c1')
    expect(within(rows[1]).getByText('Initiated')).toBeInTheDocument()
    expect(within(rows[2]).getByText('Failed')).toBeInTheDocument()
    expect(within(rows[2]).getByText('Insufficient funds')).toBeInTheDocument()
    expect(within(rows[3]).getByText('Refunded')).toBeInTheDocument()
  })

  it('offers a receipt for paid and refunded donations, and "Complete payment" for unpaid ones', async () => {
    donationService.listMyDonations.mockResolvedValue({ items: [paid, unpaid, failed, refunded], meta: meta(4) })
    open('/donations')
    await screen.findByRole('table')
    expect(screen.getAllByRole('button', { name: /download receipt/i })).toHaveLength(2)
    const pay = screen.getAllByRole('link', { name: 'Complete payment' })
    expect(pay.map((a) => a.getAttribute('href'))).toEqual(['/pay/d2', '/pay/d3'])
  })

  it('downloads or views a receipt in a new tab', async () => {
    const openSpy = vi.spyOn(window, 'open').mockImplementation(() => ({}))
    donationService.listMyDonations.mockResolvedValue({ items: [paid], meta: meta(1) })
    donationService.downloadReceipt.mockResolvedValue(new Blob(['%PDF-1.3'], { type: 'application/pdf' }))
    open('/donations')
    await userEvent.click(await screen.findByRole('button', { name: 'Download receipt TN-2026-000001' }))
    await waitFor(() => expect(donationService.downloadReceipt).toHaveBeenCalledWith('d1'))
    // Blob URL must NOT be revoked synchronously before the browser can save it
    expect(globalThis.URL.revokeObjectURL).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'View receipt TN-2026-000001' }))
    await waitFor(() => expect(openSpy).toHaveBeenCalledWith('blob:r', '_blank', 'noopener'))
    openSpy.mockRestore()
  })

  it('tells the donor when a receipt cannot be downloaded', async () => {
    donationService.listMyDonations.mockResolvedValue({ items: [paid], meta: meta(1) })
    donationService.downloadReceipt.mockRejectedValue(new ApiError({ status: 0, code: 'NETWORK', message: 'We could not reach the server.' }))
    open('/donations')
    await userEvent.click(await screen.findByRole('button', { name: /download receipt/i }))
    expect(await screen.findByText(/could not reach the server/i)).toBeInTheDocument()
  })

  it('marks monthly and anonymous gifts', async () => {
    donationService.listMyDonations.mockResolvedValue({ items: [sampleDonation({ type: 'recurring', isAnonymous: true, status: 'success', receiptNo: 'TN-1', checkout: null })], meta: meta(1) })
    open('/donations')
    expect(await screen.findByText('Monthly gift')).toBeInTheDocument()
    expect(screen.getByText('Anonymous')).toBeInTheDocument()
  })

  it('has an empty state with a way forward', async () => {
    donationService.listMyDonations.mockResolvedValue({ items: [], meta: meta(0, 1, 0) })
    open('/donations')
    expect(await screen.findByText('You have not made a donation yet')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Browse campaigns' })).toHaveAttribute('href', '/')
  })

  it('shows an error with a retry that works', async () => {
    donationService.listMyDonations.mockRejectedValueOnce(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'Something went wrong on our side.' }))
    donationService.listMyDonations.mockResolvedValue({ items: [paid], meta: meta(1) })
    open('/donations')
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent(/something went wrong/i)
    await userEvent.click(within(alert).getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('table')).toBeInTheDocument()
  })

  it('pages through the list', async () => {
    donationService.listMyDonations.mockImplementation(async ({ page }) =>
      page === 1 ? { items: [paid], meta: meta(11, 1, 2) } : { items: [unpaid], meta: meta(11, 2, 2) },
    )
    open('/donations')
    await screen.findByText('Receipt TN-2026-000001')
    await userEvent.click(screen.getByRole('button', { name: 'Page 2' }))
    expect(await screen.findByText('₹750.00')).toBeInTheDocument()
    expect(donationService.listMyDonations).toHaveBeenLastCalledWith({ page: 2 })
  })

  it('is for donors only', () => {
    donationService.listMyDonations.mockResolvedValue({ items: [], meta: meta(0) })
    open('/donations', NGO_ADMIN)
    expect(screen.getByText(/do not have access to this page/i)).toBeInTheDocument()
  })

  it('asks signed-out visitors to log in first', () => {
    renderWithProviders(<AppRoutes />, { route: '/donations' })
    expect(screen.getByRole('heading', { name: 'Log in' })).toBeInTheDocument()
  })

  it('has a "My donations" link in the sidebar for donors', async () => {
    donationService.listMyDonations.mockResolvedValue({ items: [], meta: meta(0) })
    open('/donations')
    const nav = await screen.findByRole('navigation', { name: 'Dashboard' })
    expect(within(nav).getByRole('link', { name: 'My donations' })).toHaveAttribute('aria-current', 'page')
  })
})

describe('Monthly gifts', () => {
  beforeEach(() => {
    donationService.listMyDonations.mockResolvedValue({ items: [], meta: meta(0) })
  })

  it('explains how to start one when there are none', async () => {
    open('/donations')
    expect(await screen.findByText(/you have no monthly gifts/i)).toBeInTheDocument()
  })

  it('lists them with status and next payment date', async () => {
    donationService.listSubscriptions.mockResolvedValue([sampleSubscription(), sampleSubscription({ id: 's2', status: 'cancelled', amount: '100.00' })])
    open('/donations')
    const lines = await screen.findAllByText(/every month/i, { selector: 'p' })
    expect(lines[0]).toHaveTextContent('₹300.00 every month · next payment link on 10 Jun 2026')
    expect(lines[1]).toHaveTextContent('₹100.00 every month')
    expect(lines[1]).not.toHaveTextContent('next payment link')
    expect(screen.getByText('Active')).toBeInTheDocument()
    expect(screen.getByText('Cancelled')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: /cancel monthly gift to/i })).toHaveLength(1)
  })

  it('asks for confirmation before cancelling, then cancels', async () => {
    donationService.listSubscriptions.mockResolvedValue([sampleSubscription()])
    donationService.cancelSubscription.mockResolvedValue(sampleSubscription({ status: 'cancelled' }))
    open('/donations')
    await userEvent.click(await screen.findByRole('button', { name: /cancel monthly gift to eye camp/i }))
    const dialog = await screen.findByRole('dialog', { name: 'Cancel this monthly gift?' })
    expect(donationService.cancelSubscription).not.toHaveBeenCalled()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel monthly gift' }))
    await waitFor(() => expect(donationService.cancelSubscription).toHaveBeenCalledWith('s1'))
    expect(await screen.findByText('Your monthly gift was cancelled.')).toBeInTheDocument()
  })

  it('"Keep it" leaves the gift alone', async () => {
    donationService.listSubscriptions.mockResolvedValue([sampleSubscription()])
    open('/donations')
    await userEvent.click(await screen.findByRole('button', { name: /cancel monthly gift to/i }))
    await userEvent.click(await screen.findByRole('button', { name: 'Keep it' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(donationService.cancelSubscription).not.toHaveBeenCalled()
  })

  it('shows the server message when cancelling fails', async () => {
    donationService.listSubscriptions.mockResolvedValue([sampleSubscription()])
    donationService.cancelSubscription.mockRejectedValue(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'Cancel failed, try later.' }))
    open('/donations')
    await userEvent.click(await screen.findByRole('button', { name: /cancel monthly gift to/i }))
    await userEvent.click(await screen.findByRole('button', { name: 'Cancel monthly gift' }))
    expect(await screen.findByText('Cancel failed, try later.')).toBeInTheDocument()
  })
})

describe('Pay page (resume an unpaid donation)', () => {
  it('shows the donation and opens the payment step', async () => {
    donationService.fetchDonation.mockResolvedValue(unpaid)
    open('/pay/d2')
    expect(await screen.findByRole('heading', { name: 'Complete your donation', level: 1 })).toBeInTheDocument()
    expect(screen.getByText('₹750.00')).toBeInTheDocument()
    expect(screen.getByText('Initiated')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Pay ₹750.00' }))
    const dialog = await screen.findByRole('dialog', { name: 'Complete your donation' })
    expect(within(dialog).getByText(/test payment/i)).toBeInTheDocument()
  })

  it('finishing the payment shows the receipt and keeps the dialog open as the donation turns paid', async () => {
    donationService.fetchDonation.mockResolvedValue(unpaid)
    paymentService.mockPay.mockResolvedValue({ outcome: 'success', paymentId: 'pay_1', signature: 's' })
    paymentService.verifyPayment.mockResolvedValue(sampleDonation({ id: 'd2', status: 'success', amount: '750.00', receiptNo: 'TN-2026-000009', checkout: null }))
    open('/pay/d2')
    await userEvent.click(await screen.findByRole('button', { name: 'Pay ₹750.00' }))
    const dialog = await screen.findByRole('dialog')
    donationService.fetchDonation.mockResolvedValue(sampleDonation({ id: 'd2', status: 'success', checkout: null }))
    await userEvent.click(within(dialog).getAllByRole('button', { name: 'Pay ₹750.00' })[0])
    expect(await screen.findByText('TN-2026-000009')).toBeInTheDocument()
  })

  it('a failed donation shows the reason and can be paid again', async () => {
    donationService.fetchDonation.mockResolvedValue(failed)
    open('/pay/d3')
    expect(await screen.findByText('Insufficient funds')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Pay ₹200.00' })).toBeInTheDocument()
  })

  it('an already paid donation cannot be paid twice', async () => {
    donationService.fetchDonation.mockResolvedValue(paid)
    open('/pay/d1')
    expect(await screen.findByText(/already paid/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^pay /i })).not.toBeInTheDocument()
  })

  it('says a refunded donation was refunded', async () => {
    donationService.fetchDonation.mockResolvedValue(refunded)
    open('/pay/d4')
    expect(await screen.findByText(/was refunded/i)).toBeInTheDocument()
  })

  it('shows "not found" for somebody else\'s or a missing donation', async () => {
    donationService.fetchDonation.mockRejectedValue(new ApiError({ status: 404, code: 'NOT_FOUND', message: 'nope' }))
    open('/pay/zzz')
    expect(await screen.findByText('Donation not found')).toBeInTheDocument()
    expect(within(screen.getByRole('main')).getByRole('link', { name: 'My donations' })).toHaveAttribute('href', '/donations')
  })

  it('shows other errors with a retry', async () => {
    donationService.fetchDonation.mockRejectedValue(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'Server trouble.' }))
    open('/pay/d2')
    expect(await screen.findByRole('alert')).toHaveTextContent('Server trouble.')
  })

  it('is for donors only', () => {
    open('/pay/d2', NGO_ADMIN)
    expect(screen.getByText(/do not have access to this page/i)).toBeInTheDocument()
  })
})
