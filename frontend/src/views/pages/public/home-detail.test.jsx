import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import AppRoutes from '../../../routes/AppRoutes'
import { ApiError } from '../../../services/apiClient'
import { CATEGORIES, DONOR, NGO_ADMIN, makeAuth, renderWithProviders, sampleCampaign } from '../../../test/render'

vi.mock('../../../services/campaignService')
vi.mock('../../../services/ngoService')
vi.mock('../../../services/healthService', () => ({ fetchHealth: vi.fn().mockResolvedValue({ status: 'ok', database: 'ok', version: '0.3.0' }) }))

import * as campaignService from '../../../services/campaignService'
import * as ngoService from '../../../services/ngoService'

const page = (items, meta = {}) => ({ items, meta: { total: items.length, total_pages: 1, page: 1, limit: 12, ...meta } })
const lastParams = () => campaignService.listCampaigns.mock.lastCall[0]

beforeEach(() => {
  vi.resetAllMocks()
  campaignService.fetchCategories.mockResolvedValue(CATEGORIES)
  campaignService.listCampaigns.mockResolvedValue(page([sampleCampaign(), sampleCampaign({ id: 'c2', title: 'School books drive', category: CATEGORIES[1], ngo: { id: 'n2', name: 'Learn Trust', verified: false }, progressPercent: 80, daysLeft: 0 })]))
  ngoService.fetchMyNgo.mockResolvedValue(null)
})

const open = (route = '/', auth) => renderWithProviders(<AppRoutes />, { route, auth })

describe('Home: campaign list (AC3.10)', () => {
  it('shows the campaign cards with progress, NGO badge and days left', async () => {
    open()
    const card = (await screen.findByRole('heading', { name: 'Eye camp for 500 people' })).closest('article')
    expect(within(card).getByText('Helping Hands')).toBeInTheDocument()
    expect(within(card).getByText('Verified')).toBeInTheDocument()
    expect(within(card).getByText('Eye-care')).toBeInTheDocument()
    expect(within(card).getByText('₹25,000.00')).toBeInTheDocument()
    expect(within(card).getByText(/of ₹1,00,000\.00/)).toBeInTheDocument()
    expect(within(card).getByRole('progressbar')).toHaveAttribute('aria-valuenow', '25')
    expect(within(card).getByText('12 days left')).toBeInTheDocument()
    expect(within(card).getAllByRole('link')[0]).toHaveAttribute('href', '/campaigns/c1')

    const second = screen.getByRole('heading', { name: 'School books drive' }).closest('article')
    expect(within(second).queryByText('Verified')).not.toBeInTheDocument()
    expect(within(second).getByText('Ends today')).toBeInTheDocument()
    expect(screen.getByText('2 campaigns found')).toBeInTheDocument()
  })

  it('asks the API for page 1 of 12 newest campaigns by default', async () => {
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    expect(lastParams()).toMatchObject({ sort: 'newest', page: 1, limit: 12, q: '', category: '' })
  })

  it('shows loading placeholders first', () => {
    campaignService.listCampaigns.mockReturnValue(new Promise(() => {}))
    open()
    expect(screen.getByLabelText(/loading campaigns/i)).toBeInTheDocument()
  })

  it('shows a friendly error with a retry button', async () => {
    campaignService.listCampaigns.mockRejectedValueOnce(new ApiError({ status: 0, code: 'NETWORK', message: 'We could not reach the server. Check your connection and try again.' }))
    open()
    expect(await screen.findByRole('alert')).toHaveTextContent(/could not reach the server/i)
    await userEvent.click(screen.getByRole('button', { name: /try again/i }))
    expect(await screen.findByRole('heading', { name: 'Eye camp for 500 people' })).toBeInTheDocument()
  })

  it('shows an empty state when nothing exists yet', async () => {
    campaignService.listCampaigns.mockResolvedValue(page([]))
    open()
    expect(await screen.findByText('No campaigns yet')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /clear filters/i })).not.toBeInTheDocument()
  })

  it('shows a different empty state, with a way out, when a search finds nothing', async () => {
    campaignService.listCampaigns.mockResolvedValue(page([]))
    open('/?q=zzz')
    expect(await screen.findByText('No campaigns match your search')).toBeInTheDocument()
    campaignService.listCampaigns.mockResolvedValue(page([sampleCampaign()]))
    await userEvent.click(screen.getAllByRole('button', { name: /clear filters/i })[0])
    expect(await screen.findByRole('heading', { name: 'Eye camp for 500 people' })).toBeInTheDocument()
    expect(lastParams().q).toBe('')
  })
})

describe('Home: search, filter, sort, paginate (AC3.10)', () => {
  it('searches by text after a short pause', async () => {
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    await userEvent.type(screen.getByRole('searchbox', { name: /search campaigns/i }), 'eye')
    await waitFor(() => expect(lastParams().q).toBe('eye'), { timeout: 3000 })
    expect(campaignService.listCampaigns.mock.calls.filter(([p]) => p.q === 'e' || p.q === 'ey')).toHaveLength(0) // not one call per keystroke
  })

  it('searches immediately when the form is submitted', async () => {
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    await userEvent.type(screen.getByRole('searchbox'), 'books{enter}')
    await waitFor(() => expect(lastParams().q).toBe('books'))
  })

  it('filters by category using the slug', async () => {
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    await userEvent.selectOptions(screen.getByLabelText('Category'), 'education')
    await waitFor(() => expect(lastParams().category).toBe('education'))
    expect(lastParams().page).toBe(1)
  })

  it.each([['ending_soon', 'Ending soon'], ['most_funded', 'Most funded']])('sorts by %s', async (value, label) => {
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    await userEvent.selectOptions(screen.getByLabelText('Sort by'), label)
    await waitFor(() => expect(lastParams().sort).toBe(value))
  })

  it('filters by target range', async () => {
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    await userEvent.type(screen.getByLabelText(/minimum target/i), '10000')
    await userEvent.type(screen.getByLabelText(/maximum target/i), '500000')
    await waitFor(() => expect(lastParams()).toMatchObject({ min_target: '10000', max_target: '500000' }), { timeout: 3000 })
  })

  it('reads the filters from the URL, so a filtered list can be shared', async () => {
    open('/?q=eye&category=eye-care&sort=most_funded&page=2')
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    expect(lastParams()).toMatchObject({ q: 'eye', category: 'eye-care', sort: 'most_funded', page: 2 })
    expect(screen.getByRole('searchbox')).toHaveValue('eye')
    expect(screen.getByLabelText('Sort by')).toHaveValue('most_funded')
  })

  it('"Clear filters" resets everything', async () => {
    open('/?q=eye&category=eye-care&sort=ending_soon')
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    await userEvent.click(screen.getAllByRole('button', { name: /clear filters/i })[0])
    await waitFor(() => expect(lastParams()).toMatchObject({ q: '', category: '', sort: 'newest' }))
    expect(screen.getByRole('searchbox')).toHaveValue('')
  })

  it('paginates and goes back to page 1 when a filter changes', async () => {
    campaignService.listCampaigns.mockResolvedValue(page([sampleCampaign()], { total: 30, total_pages: 3 }))
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    const nav = screen.getByRole('navigation', { name: 'Pagination' })
    expect(within(nav).getByRole('button', { name: 'Page 1' })).toHaveAttribute('aria-current', 'page')
    expect(within(nav).getByRole('button', { name: 'Previous page' })).toBeDisabled()

    await userEvent.click(within(nav).getByRole('button', { name: 'Page 2' }))
    await waitFor(() => expect(lastParams().page).toBe(2))

    await userEvent.selectOptions(screen.getByLabelText('Category'), 'education')
    await waitFor(() => expect(lastParams()).toMatchObject({ category: 'education', page: 1 }))
  })

  it('has no pagination for a single page', async () => {
    open()
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    expect(screen.queryByRole('navigation', { name: 'Pagination' })).not.toBeInTheDocument()
  })
})

describe('Home: hero', () => {
  it('invites visitors to register, but not signed-in users', async () => {
    open('/', makeAuth())
    expect(await screen.findByRole('button', { name: /register your ngo/i })).toBeInTheDocument()
  })
  it('hides the sign-up buttons for a signed-in user', async () => {
    open('/', makeAuth({ user: DONOR }))
    await screen.findByRole('heading', { name: 'Eye camp for 500 people' })
    expect(screen.queryByRole('button', { name: /register your ngo/i })).not.toBeInTheDocument()
  })
})

describe('Campaign detail page', () => {
  it('shows the story, progress and tiers', async () => {
    campaignService.fetchCampaign.mockResolvedValue(sampleCampaign())
    open('/campaigns/c1')
    expect(await screen.findByRole('heading', { level: 1, name: 'Eye camp for 500 people' })).toBeInTheDocument()
    expect(screen.getByText('Free eye screening in rural Maharashtra.')).toBeInTheDocument()
    expect(screen.getByText('by Helping Hands')).toBeInTheDocument()
    expect(screen.getByText('Verified')).toBeInTheDocument()
    expect(screen.getByText('₹25,000.00')).toBeInTheDocument()
    expect(screen.getByRole('progressbar', { name: 'Funding progress' })).toHaveAttribute('aria-valuenow', '25')
    expect(screen.getByText('12 days left')).toBeInTheDocument()
    expect(screen.getByText('Screening')).toBeInTheDocument()
    expect(screen.getByText('Screens one person')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Make a donation' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /log in to donate/i })).toHaveAttribute('href', '/login')
    expect(screen.queryByRole('link', { name: /edit campaign/i })).not.toBeInTheDocument()
  })

  it('shows "not found" for a missing or unpublished campaign', async () => {
    campaignService.fetchCampaign.mockRejectedValue(new ApiError({ status: 404, code: 'NOT_FOUND', message: 'nope' }))
    open('/campaigns/missing')
    expect(await screen.findByText('Campaign not found')).toBeInTheDocument()
  })

  it('shows other errors with a retry', async () => {
    campaignService.fetchCampaign.mockRejectedValue(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'Something went wrong on our side. Please try again.' }))
    open('/campaigns/c1')
    expect(await screen.findByRole('alert')).toHaveTextContent(/something went wrong/i)
  })

  it('lets the owning NGO edit and publish a draft', async () => {
    campaignService.fetchCampaign.mockResolvedValue(sampleCampaign({ status: 'draft' }))
    campaignService.publishCampaign.mockResolvedValue(sampleCampaign({ status: 'active' }))
    ngoService.fetchMyNgo.mockResolvedValue({ id: 'n1', name: 'Helping Hands', status: 'verified', documents: [] })
    open('/campaigns/c1', makeAuth({ user: NGO_ADMIN }))
    expect(await screen.findByRole('link', { name: /edit campaign/i })).toHaveAttribute('href', '/ngo/campaigns/c1/edit')
    expect(screen.getByText('Draft')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Publish' }))
    await waitFor(() => expect(campaignService.publishCampaign).toHaveBeenCalledWith('c1'))
    expect(await screen.findByText(/your campaign is now live/i)).toBeInTheDocument()
  })

  it('does not show owner actions to another NGO', async () => {
    campaignService.fetchCampaign.mockResolvedValue(sampleCampaign())
    ngoService.fetchMyNgo.mockResolvedValue({ id: 'someone-else', name: 'Other', status: 'verified', documents: [] })
    open('/campaigns/c1', makeAuth({ user: NGO_ADMIN }))
    await screen.findByRole('heading', { level: 1, name: 'Eye camp for 500 people' })
    await waitFor(() => expect(ngoService.fetchMyNgo).toHaveBeenCalled())
    expect(screen.queryByRole('link', { name: /edit campaign/i })).not.toBeInTheDocument()
  })
})
