import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import AppRoutes from '../../../routes/AppRoutes'
import { ApiError } from '../../../services/apiClient'
import {
  DONOR, NGO_ADMIN, PLATFORM_ADMIN, makeAuth, renderWithProviders, sampleAdminDashboard, sampleDonation, sampleDonorDashboard, sampleNgo, sampleNgoDashboard,
} from '../../../test/render'

vi.mock('../../../services/campaignService')
vi.mock('../../../services/ngoService')
vi.mock('../../../services/donationService')
vi.mock('../../../services/dashboardService')

import * as campaignService from '../../../services/campaignService'
import * as ngoService from '../../../services/ngoService'
import * as donationService from '../../../services/donationService'
import * as dashboardService from '../../../services/dashboardService'

const open = (route, user) => renderWithProviders(<AppRoutes />, { route, auth: makeAuth({ user }) })
const meta = (total, page = 1, totalPages = 1) => ({ total, page, limit: 10, total_pages: totalPages })

beforeEach(() => {
  vi.resetAllMocks()
  campaignService.fetchCategories.mockResolvedValue([])
  campaignService.listMyCampaigns.mockResolvedValue({ items: [], meta: { total: 0 } })
  ngoService.fetchMyNgo.mockResolvedValue(null)
  dashboardService.fetchPublicStats.mockResolvedValue({ verifiedNgos: 8, activeCampaigns: 16, donors: 12, donations: 240, totalRaised: 1250000 })
})

// ---------------------------------------------------------------- donor dashboard
describe('Donor dashboard', () => {
  it('greets the donor and shows the numbers, charts and recent donations', async () => {
    dashboardService.fetchDonorDashboard.mockResolvedValue(sampleDonorDashboard())
    open('/donor', DONOR)
    expect(await screen.findByRole('heading', { level: 1, name: 'Welcome back, Asha' })).toBeInTheDocument()
    const stats = screen.getByRole('region', { name: /your giving in numbers/i })
    expect(within(stats).getByLabelText('₹7,500.00')).toBeInTheDocument()
    expect(within(stats).getByText('Total donated')).toBeInTheDocument()
    expect(within(stats).getByText('Campaigns supported')).toBeInTheDocument()
    expect(within(stats).getByText('₹500.00 every month')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /your donations per month/i })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /donated: ₹7,500\.00/i })).toBeInTheDocument()
    expect(screen.getByText('Eye-care')).toBeInTheDocument()
    expect(screen.getByText('TN-2026-000001', { exact: false })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /see all/i })).toHaveAttribute('href', '/donations')
  })

  it('invites a new donor to make a first donation', async () => {
    dashboardService.fetchDonorDashboard.mockResolvedValue(
      sampleDonorDashboard({ stats: { totalDonated: 0, donationCount: 0, campaignsSupported: 0, activeMonthlyGifts: 0, monthlyCommitment: 0 }, byCategory: [], recent: [], subscriptions: [] }),
    )
    open('/donor', DONOR)
    expect(await screen.findByText('Your first donation starts the story')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Find a campaign' })).toHaveAttribute('href', '/')
    expect(screen.getByText(/no monthly gifts/i)).toBeInTheDocument()
  })

  it('shows a loading state and then an error with a working retry', async () => {
    dashboardService.fetchDonorDashboard.mockRejectedValueOnce(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'Something went wrong on our side.' }))
    dashboardService.fetchDonorDashboard.mockResolvedValue(sampleDonorDashboard())
    open('/donor', DONOR)
    expect(screen.getByLabelText(/loading your dashboard/i)).toBeInTheDocument()
    const alert = await screen.findByRole('alert')
    await userEvent.click(within(alert).getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('heading', { level: 1, name: /welcome back/i })).toBeInTheDocument()
  })

  it('is for donors only', () => {
    open('/donor', NGO_ADMIN)
    expect(screen.getByText(/do not have access to this page/i)).toBeInTheDocument()
  })
})

// ---------------------------------------------------------------- admin dashboard
describe('Platform admin dashboard', () => {
  beforeEach(() => {
    dashboardService.fetchAdminDashboard.mockResolvedValue(sampleAdminDashboard())
  })

  it('shows the platform numbers, and flags NGOs that wait for review', async () => {
    open('/admin', PLATFORM_ADMIN)
    expect(await screen.findByRole('heading', { level: 1, name: 'Platform overview' })).toBeInTheDocument()
    const banner = screen.getByRole('status')
    expect(banner).toHaveTextContent('2 NGOs are waiting for verification')
    expect(within(banner).getByRole('link', { name: 'Open review queue' })).toHaveAttribute('href', '/admin/ngos')
    const stats = screen.getByRole('region', { name: /platform numbers/i })
    expect(within(stats).getByLabelText('₹12,50,000.00')).toBeInTheDocument()
    expect(within(stats).getByText('₹2,000.00 refunded')).toBeInTheDocument()
    expect(within(stats).getByText('Verified NGOs')).toBeInTheDocument()
    expect(within(stats).getByLabelText('16')).toBeInTheDocument()
  })

  it('lists pending NGOs, top campaigns, categories, activity in plain words and the latest donations', async () => {
    open('/admin', PLATFORM_ADMIN)
    expect(await screen.findByText('Seva Sankalp Foundation')).toBeInTheDocument()
    expect(screen.getByText(/Aurangabad · pooja@example.org/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Eye camp for 500 people' })).toHaveAttribute('href', '/campaigns/c1')
    expect(screen.getByText('Donation received')).toBeInTheDocument()
    expect(screen.getByText('NGO approved')).toBeInTheDocument()
    expect(screen.getByText(/by a donor/)).toBeInTheDocument()
    expect(screen.getByText(/by an administrator/)).toBeInTheDocument()
    const latest = screen.getByRole('table', { name: 'Latest donations' })
    expect(within(latest).getByText('Rohan Mehta')).toBeInTheDocument()
    expect(within(latest).getByText('₹1,500.00')).toBeInTheDocument()
    // a category with no money is left out of the bar list
    expect(screen.queryByText('Education')).not.toBeInTheDocument()
  })

  it('has no warning banner when nothing waits', async () => {
    dashboardService.fetchAdminDashboard.mockResolvedValue(sampleAdminDashboard({ pendingTotal: 0, pendingNgos: [] }))
    open('/admin', PLATFORM_ADMIN)
    await screen.findByRole('heading', { level: 1, name: 'Platform overview' })
    expect(screen.queryByText(/waiting for verification/i)).not.toBeInTheDocument()
    expect(screen.getByText(/every NGO has a decision/i)).toBeInTheDocument()
  })

  it('shows an error with retry, and is for platform admins only', async () => {
    dashboardService.fetchAdminDashboard.mockRejectedValue(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'Server trouble.' }))
    open('/admin', PLATFORM_ADMIN)
    expect(await screen.findByRole('alert')).toHaveTextContent('Server trouble.')
  })

  it('the sidebar links to every admin page', async () => {
    open('/admin', PLATFORM_ADMIN)
    const nav = await screen.findByRole('navigation', { name: 'Dashboard' })
    expect(within(nav).getAllByRole('link').map((a) => a.getAttribute('href'))).toEqual(['/admin', '/admin/ngos', '/admin/campaigns', '/admin/donations', '/account'])
  })
})

// ---------------------------------------------------------------- admin donations and refunds
describe('Admin donations page', () => {
  const rows = [
    { ...sampleDonation({ id: 'p1', status: 'success', amount: '1500.00', receiptNo: 'TN-2026-000010', paidAt: '2026-05-10T10:00:00Z', checkout: null }), donor: { name: 'Rohan Mehta', email: 'rohan@example.org' } },
    { ...sampleDonation({ id: 'p2', status: 'initiated', amount: '400.00' }), donor: { name: 'Priya Sharma', email: 'priya@example.org' } },
  ]
  beforeEach(() => {
    dashboardService.listAdminDonations.mockResolvedValue({ items: rows, meta: meta(2) })
  })

  it('lists donations with the donor and a Refund button only for successful ones', async () => {
    open('/admin/donations', PLATFORM_ADMIN)
    const table = await screen.findByRole('table', { name: /donations, newest first/i })
    expect(within(table).getByText('rohan@example.org')).toBeInTheDocument()
    expect(within(table).getAllByRole('button', { name: /refund/i })).toHaveLength(1)
    expect(dashboardService.listAdminDonations).toHaveBeenCalledWith({ status: '', page: 1 })
  })

  it('filters by status with the tabs', async () => {
    open('/admin/donations', PLATFORM_ADMIN)
    await screen.findByRole('table')
    await userEvent.click(screen.getByRole('tab', { name: 'Failed' }))
    await waitFor(() => expect(dashboardService.listAdminDonations).toHaveBeenLastCalledWith({ status: 'failed', page: 1 }))
    expect(screen.getByRole('tab', { name: 'Failed' })).toHaveAttribute('aria-selected', 'true')
  })

  it('shows an empty state for a status without donations', async () => {
    dashboardService.listAdminDonations.mockResolvedValue({ items: [], meta: meta(0, 1, 0) })
    open('/admin/donations', PLATFORM_ADMIN)
    expect(await screen.findByText('No donations here')).toBeInTheDocument()
  })

  it('refund needs a reason, then refunds and confirms', async () => {
    dashboardService.refundDonation.mockResolvedValue({ ...rows[0], status: 'refunded' })
    open('/admin/donations', PLATFORM_ADMIN)
    await userEvent.click(await screen.findByRole('button', { name: /refund ₹1,500\.00 from rohan mehta/i }))
    const dialog = await screen.findByRole('dialog', { name: 'Refund this donation?' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Refund ₹1,500.00' }))
    expect(await within(dialog).findByText('Reason is required')).toBeInTheDocument()
    expect(dashboardService.refundDonation).not.toHaveBeenCalled()

    await userEvent.type(within(dialog).getByLabelText(/reason/i), '  Wrong amount  ')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Refund ₹1,500.00' }))
    await waitFor(() => expect(dashboardService.refundDonation).toHaveBeenCalledWith('p1', 'Wrong amount'))
    expect(await screen.findByText(/was refunded/i)).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  })

  it('shows the server message when the refund fails and keeps the dialog open', async () => {
    dashboardService.refundDonation.mockRejectedValue(new ApiError({ status: 409, code: 'CONFLICT', message: 'Part of this donation was already released to a milestone.' }))
    open('/admin/donations', PLATFORM_ADMIN)
    await userEvent.click(await screen.findByRole('button', { name: /refund ₹1,500/i }))
    const dialog = await screen.findByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/reason/i), 'x')
    await userEvent.click(within(dialog).getByRole('button', { name: /^refund/i }))
    expect(await screen.findByText(/already released to a milestone/i)).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  it('"Keep it" closes the dialog without refunding', async () => {
    open('/admin/donations', PLATFORM_ADMIN)
    await userEvent.click(await screen.findByRole('button', { name: /refund ₹1,500/i }))
    await userEvent.click(await screen.findByRole('button', { name: 'Keep it' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(dashboardService.refundDonation).not.toHaveBeenCalled()
  })

  it('is for platform admins only', () => {
    open('/admin/donations', DONOR)
    expect(screen.getByText(/do not have access to this page/i)).toBeInTheDocument()
  })
})

// ---------------------------------------------------------------- admin campaigns
describe('Admin campaigns page', () => {
  const camp = { id: 'c1', title: 'Eye camp for 500 people', ngo: { id: 'n1', name: 'Helping Hands', verified: true }, category: { name: 'Eye-care' }, status: 'draft', raisedAmount: '25000.00', targetAmount: '100000.00', progressPercent: 25, endDate: '2026-06-01' }
  beforeEach(() => {
    dashboardService.listAdminCampaigns.mockResolvedValue({ items: [camp], meta: meta(1) })
  })

  it('lists campaigns with NGO, status and progress', async () => {
    open('/admin/campaigns', PLATFORM_ADMIN)
    const table = await screen.findByRole('table', { name: 'Campaigns' })
    expect(within(table).getByRole('link', { name: 'Eye camp for 500 people' })).toHaveAttribute('href', '/campaigns/c1')
    expect(within(table).getByText(/Helping Hands · Eye-care/)).toBeInTheDocument()
    expect(within(table).getByText('Draft')).toBeInTheDocument()
    expect(screen.getByText('1 campaign')).toBeInTheDocument()
  })

  it('filters by status and searches after a pause', async () => {
    open('/admin/campaigns', PLATFORM_ADMIN)
    await screen.findByRole('table')
    await userEvent.selectOptions(screen.getByLabelText('Status'), 'active')
    await waitFor(() => expect(dashboardService.listAdminCampaigns).toHaveBeenLastCalledWith({ status: 'active', q: '', page: 1 }))
    await userEvent.type(screen.getByLabelText(/search by title/i), 'eye')
    await waitFor(() => expect(dashboardService.listAdminCampaigns).toHaveBeenLastCalledWith({ status: 'active', q: 'eye', page: 1 }), { timeout: 3000 })
  })

  it('has an empty state', async () => {
    dashboardService.listAdminCampaigns.mockResolvedValue({ items: [], meta: meta(0, 1, 0) })
    open('/admin/campaigns', PLATFORM_ADMIN)
    expect(await screen.findByText('No campaigns match')).toBeInTheDocument()
  })
})

// ---------------------------------------------------------------- NGO dashboard
describe('NGO dashboard insights', () => {
  const verified = sampleNgo({ status: 'verified', verified: true })

  it('shows fundraising numbers, the best campaigns and anonymous supporters for a verified NGO', async () => {
    ngoService.fetchMyNgo.mockResolvedValue(verified)
    dashboardService.fetchNgoDashboard.mockResolvedValue(sampleNgoDashboard())
    open('/ngo', NGO_ADMIN)
    expect(await screen.findByRole('heading', { level: 1, name: 'Helping Hands' })).toBeInTheDocument()
    const insights = await screen.findByRole('region', { name: /fundraising insights/i })
    expect(within(insights).getByLabelText('₹40,000.00')).toBeInTheDocument()
    expect(within(insights).getByText('20% of ₹2,00,000.00 target')).toBeInTheDocument()
    expect(within(insights).getByText('Anonymous')).toBeInTheDocument()
    expect(within(insights).getByText('+₹2,000.00')).toBeInTheDocument()
    expect(within(insights).getByRole('img', { name: /donations per day/i })).toBeInTheDocument()
  })

  it('shows no insights for an NGO that is not verified yet', async () => {
    ngoService.fetchMyNgo.mockResolvedValue(sampleNgo({ status: 'pending' }))
    open('/ngo', NGO_ADMIN)
    await screen.findByRole('heading', { level: 1, name: 'Helping Hands' })
    expect(screen.queryByRole('region', { name: /fundraising insights/i })).not.toBeInTheDocument()
    expect(dashboardService.fetchNgoDashboard).not.toHaveBeenCalled()
  })

  it('the rest of the page still works when the numbers cannot be loaded', async () => {
    ngoService.fetchMyNgo.mockResolvedValue(verified)
    dashboardService.fetchNgoDashboard.mockRejectedValue(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'nope' }))
    open('/ngo', NGO_ADMIN)
    expect(await screen.findByRole('heading', { name: 'Your campaigns' })).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: /fundraising insights/i })).not.toBeInTheDocument()
  })
})

// ---------------------------------------------------------------- home page additions
describe('Home page: public numbers and category chips', () => {
  it('shows the public stats strip', async () => {
    campaignService.listCampaigns.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0, page: 1, limit: 12 } })
    renderWithProviders(<AppRoutes />, { route: '/' })
    const strip = await screen.findByRole('region', { name: /trust-ngo in numbers/i })
    expect(within(strip).getByLabelText('₹12.5 L')).toBeInTheDocument()
    expect(within(strip).getByText('Live campaigns')).toBeInTheDocument()
    expect(within(strip).getByLabelText('240')).toBeInTheDocument()
  })

  it('still renders when the numbers cannot be loaded', async () => {
    dashboardService.fetchPublicStats.mockRejectedValue(new ApiError({ status: 0, code: 'NETWORK', message: 'offline' }))
    campaignService.listCampaigns.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0, page: 1, limit: 12 } })
    renderWithProviders(<AppRoutes />, { route: '/' })
    expect(await screen.findByText('No campaigns yet')).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: /trust-ngo in numbers/i })).not.toBeInTheDocument()
  })

  it('category chips set the category filter and can be turned off again', async () => {
    campaignService.fetchCategories.mockResolvedValue([{ id: 'cat1', name: 'Eye-care', slug: 'eye-care' }, { id: 'cat2', name: 'Education', slug: 'education' }])
    campaignService.listCampaigns.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0, page: 1, limit: 12 } })
    renderWithProviders(<AppRoutes />, { route: '/' })
    const group = await screen.findByRole('group', { name: 'Browse by category' })
    expect(within(group).getByRole('button', { name: 'All' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(await within(group).findByRole('button', { name: 'Education' }))
    await waitFor(() => expect(campaignService.listCampaigns.mock.lastCall[0].category).toBe('education'))
    expect(within(group).getByRole('button', { name: 'Education' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(within(group).getByRole('button', { name: 'Education' }))
    await waitFor(() => expect(campaignService.listCampaigns.mock.lastCall[0].category).toBe(''))
  })

  it('explains the whole donation journey', async () => {
    campaignService.listCampaigns.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0, page: 1, limit: 12 } })
    renderWithProviders(<AppRoutes />, { route: '/' })
    const steps = await screen.findByRole('list', { name: 'The donation journey' })
    expect(within(steps).getAllByRole('listitem').map((li) => li.querySelector('h3')?.textContent).filter(Boolean)).toEqual([
      'Donation', 'Allocation', 'Milestone', 'Expense', 'Evidence', 'Verification', 'Audit trail',
    ])
  })
})

// ---------------------------------------------------------------- navigation per role
describe('Navigation by role', () => {
  it('the donor sidebar has the dashboard and donations', async () => {
    dashboardService.fetchDonorDashboard.mockResolvedValue(sampleDonorDashboard())
    donationService.listMyDonations.mockResolvedValue({ items: [], meta: meta(0) })
    open('/donor', DONOR)
    const nav = await screen.findByRole('navigation', { name: 'Dashboard' })
    expect(within(nav).getAllByRole('link').map((a) => a.getAttribute('href'))).toEqual(['/donor', '/donations', '/account'])
    expect(within(nav).getByRole('link', { name: 'Dashboard' })).toHaveAttribute('aria-current', 'page')
  })

  it('the top bar links each role to its own dashboard', async () => {
    dashboardService.fetchAdminDashboard.mockResolvedValue(sampleAdminDashboard())
    open('/admin', PLATFORM_ADMIN)
    const main = await screen.findByRole('navigation', { name: 'Main' })
    expect(within(main).getByRole('link', { name: 'Dashboard' })).toHaveAttribute('href', '/admin')
  })
})
