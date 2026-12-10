import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import AppRoutes from './AppRoutes'
import { DONOR, NGO_ADMIN, PLATFORM_ADMIN, makeAuth, renderWithProviders, sampleAdminDashboard, sampleDonorDashboard } from '../test/render'

vi.mock('../services/campaignService')
vi.mock('../services/ngoService')
vi.mock('../services/dashboardService')
vi.mock('../services/healthService', () => ({ fetchHealth: vi.fn().mockResolvedValue({ status: 'ok', database: 'ok', version: 't' }) }))

import * as campaignService from '../services/campaignService'
import * as ngoService from '../services/ngoService'
import * as dashboardService from '../services/dashboardService'

beforeEach(() => {
  vi.resetAllMocks()
  campaignService.fetchCategories.mockResolvedValue([])
  campaignService.listCampaigns.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0, page: 1, limit: 12 } })
  campaignService.listMyCampaigns.mockResolvedValue({ items: [], meta: { total: 0 } })
  ngoService.fetchMyNgo.mockResolvedValue(null)
  ngoService.fetchAdminNgos.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0 } })
  dashboardService.fetchDonorDashboard.mockResolvedValue(sampleDonorDashboard())
  dashboardService.fetchAdminDashboard.mockResolvedValue(sampleAdminDashboard())
  dashboardService.fetchPublicStats.mockResolvedValue({ verifiedNgos: 8, activeCampaigns: 16, donors: 12, donations: 240, totalRaised: 1250000 })
})

const go = (route, user, extra = {}) => renderWithProviders(<AppRoutes />, { route, auth: makeAuth({ user, ...extra }) })

describe('protected pages (AC3.12)', () => {
  it.each(['/account', '/ngo', '/ngo/register', '/ngo/campaigns/new', '/admin/ngos'])('%s redirects to login when signed out', (route) => {
    go(route, null)
    expect(screen.getByRole('heading', { name: 'Log in' })).toBeInTheDocument()
  })

  it('shows a loader, not the login page, while the stored session is being restored', () => {
    go('/ngo', null, { status: 'loading' })
    expect(screen.getByText(/checking your session/i)).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Log in' })).not.toBeInTheDocument()
  })

  it.each([
    ['/ngo', DONOR], ['/ngo/register', DONOR], ['/ngo/campaigns/new', PLATFORM_ADMIN], ['/admin/ngos', DONOR], ['/admin/ngos', NGO_ADMIN],
  ])('%s shows the 403 page for the wrong role', (route, user) => {
    go(route, user)
    expect(screen.getByText(/do not have access to this page/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /back to home/i })).toHaveAttribute('href', '/')
  })

  it('lets the right role in', async () => {
    go('/ngo', NGO_ADMIN)
    expect(await screen.findByText(/register your ngo to get started/i)).toBeInTheDocument()
    expect(screen.queryByText(/do not have access/i)).not.toBeInTheDocument()
  })

  it('lets the platform admin into the review queue', async () => {
    go('/admin/ngos', PLATFORM_ADMIN)
    expect(await screen.findByRole('heading', { name: 'NGO review' })).toBeInTheDocument()
  })

  it('any signed-in user can open their profile', () => {
    go('/account', DONOR)
    expect(screen.getByRole('heading', { name: 'My profile' })).toBeInTheDocument()
  })

  it('/admin is the platform overview, with the review queue one click away', async () => {
    go('/admin', PLATFORM_ADMIN)
    expect(await screen.findByRole('heading', { name: 'Platform overview' })).toBeInTheDocument()
  })
})

describe('guest-only pages', () => {
  it.each([
    ['/login', DONOR, () => screen.findByRole('heading', { name: /welcome back, asha/i })],
    ['/register', NGO_ADMIN, () => screen.findByText(/register your ngo to get started/i)],
  ])('%s sends signed-in users to their own home', async (route, user, landed) => {
    go(route, user)
    expect(await landed()).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: /log in|create your account/i })).not.toBeInTheDocument()
  })

  it('signed-out users see login and register', () => {
    go('/register', null)
    expect(screen.getByRole('heading', { name: 'Create your account' })).toBeInTheDocument()
  })
})

describe('public pages stay public', () => {
  it('Home and the design page need no login', () => {
    go('/', null)
    expect(screen.getByRole('heading', { level: 1, name: /see what happens after you donate/i })).toBeInTheDocument()
  })
  it('an unknown path is the not found page', () => {
    go('/nothing/here', DONOR)
    expect(screen.getByText(/page not found/i)).toBeInTheDocument()
  })
})

describe('navigation', () => {
  it('signed-out visitors see Log in and Register', () => {
    go('/', null)
    const nav = screen.getByRole('banner')
    expect(nav).toHaveTextContent('Log in')
    expect(nav).toHaveTextContent('Register')
    expect(nav).not.toHaveTextContent('Log out')
  })
  it('signed-in users see their name, role and Log out', () => {
    go('/', NGO_ADMIN)
    const nav = screen.getByRole('banner')
    expect(nav).toHaveTextContent('Ravi NGO')
    expect(nav).toHaveTextContent('NGO admin')
    expect(nav).toHaveTextContent('Log out')
    expect(nav).toHaveTextContent('Dashboard')
  })
  it('the mobile menu button toggles the menu', async () => {
    const { default: userEvent } = await import('@testing-library/user-event')
    go('/', null)
    const btn = screen.getByRole('button', { name: /open menu/i })
    expect(btn).toHaveAttribute('aria-expanded', 'false')
    await userEvent.click(btn)
    expect(screen.getByRole('button', { name: /close menu/i })).toHaveAttribute('aria-expanded', 'true')
  })
})
