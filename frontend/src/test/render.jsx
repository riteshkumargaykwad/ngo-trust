import { useState } from 'react'
import { render } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { vi } from 'vitest'
import { AuthContext } from '../context/AuthContext'
import { ToastProvider } from '../context/ToastContext'

export const DONOR = { id: 'u1', name: 'Asha Donor', email: 'asha@example.org', phone: '', role: 'donor' }
export const NGO_ADMIN = { id: 'u2', name: 'Ravi NGO', email: 'ravi@example.org', phone: '', role: 'ngo_admin' }
export const PLATFORM_ADMIN = { id: 'u3', name: 'Priya Admin', email: 'priya@example.org', phone: '', role: 'platform_admin' }

/** Builds an AuthContext value for tests. Pass a user to be signed in; omit for anonymous. */
export function makeAuth({ user = null, status, ...overrides } = {}) {
  const resolved = status ?? (user ? 'authenticated' : 'anonymous')
  return {
    status: resolved,
    user,
    isAuthenticated: resolved === 'authenticated',
    hasRole: (...roles) => resolved === 'authenticated' && roles.includes(user?.role),
    login: vi.fn(),
    register: vi.fn(),
    logout: vi.fn().mockResolvedValue(undefined),
    updateProfile: vi.fn(),
    ...overrides,
  }
}

/**
 * Renders a component inside everything the app provides: query client, router at `route`,
 * toasts and an auth context. Returns the RTL result plus the auth value (to assert on its spies).
 */
export function renderWithProviders(ui, { route = '/', auth = makeAuth() } = {}) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  const result = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[route]}>
        <ToastProvider>
          <AuthContext.Provider value={auth}>{ui}</AuthContext.Provider>
        </ToastProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return { ...result, auth, queryClient }
}

/** A campaign as the service layer returns it (already normalized by models/campaign.js). */
export function sampleCampaign(overrides = {}) {
  return {
    id: 'c1', title: 'Eye camp for 500 people', description: 'Free eye screening in rural Maharashtra.',
    coverUrl: null, category: { id: 'cat1', name: 'Eye-care', slug: 'eye-care' },
    ngo: { id: 'n1', name: 'Helping Hands', verified: true },
    targetAmount: '100000.00', raisedAmount: '25000.00', minDonation: '100.00',
    progressPercent: 25, daysLeft: 12, startDate: '2026-05-01', endDate: '2026-06-01',
    status: 'active', publishedAt: '2026-05-01T00:00:00Z',
    tiers: [{ id: 't1', label: 'Screening', amount: '500.00', impactText: 'Screens one person' }],
    ...overrides,
  }
}

export function sampleNgo(overrides = {}) {
  return {
    id: 'n1', name: 'Helping Hands', description: 'We run eye camps.', city: 'Pune', state: 'Maharashtra', website: '',
    status: 'pending', verified: false, verifiedAt: null, registrationNo: 'REG-1', tax80gNo: '', address: '', reviewNote: '',
    createdAt: '2026-05-01T10:00:00Z', owner: { name: 'Ravi NGO', email: 'ravi@example.org' }, documents: [], ...overrides,
  }
}

export const CATEGORIES = [
  { id: 'cat1', name: 'Eye-care', slug: 'eye-care' },
  { id: 'cat2', name: 'Education', slug: 'education' },
]

/** A File with the given type and size, without allocating the bytes. */
export function fakeFile(name, type, size = 1024) {
  const f = new File(['x'], name, { type })
  Object.defineProperty(f, 'size', { value: size })
  return f
}

/**
 * Like renderWithProviders, but the auth state is live: calling login() signs loginAs in and
 * the UI reacts. Use it to test flows that cross the login page (redirects back to where the
 * user wanted to go).
 */
export function renderWithLiveAuth(ui, { route = '/', loginAs, initialUser = null } = {}) {
  let setUser
  const login = vi.fn(async () => {
    setUser(loginAs)
    return loginAs
  })
  function LiveAuth({ children }) {
    const [user, set] = useState(initialUser)
    setUser = set
    return <AuthContext.Provider value={makeAuth({ user, login })}>{children}</AuthContext.Provider>
  }
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  const result = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[route]}>
        <ToastProvider>
          <LiveAuth>{ui}</LiveAuth>
        </ToastProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return { ...result, login }
}
/** A donation as the service layer returns it (already normalized by models/donation.js). */
export function sampleDonation(overrides = {}) {
  return {
    id: 'd1', campaign: { id: 'c1', title: 'Eye camp for 500 people', ngoName: 'Helping Hands' }, amount: '500.00', currency: 'INR',
    type: 'one_time', status: 'initiated', isAnonymous: false, receiptNo: null, failureReason: '', subscriptionId: null,
    paidAt: null, refundedAt: null, createdAt: '2026-05-10T10:00:00Z', allocations: [],
    checkout: { provider: 'mock', orderId: 'order_mock_1', keyId: '', currency: 'INR', amountPaise: 50000 },
    ...overrides,
  }
}

export function sampleSubscription(overrides = {}) {
  return {
    id: 's1', campaign: { id: 'c1', title: 'Eye camp for 500 people' }, amount: '300.00', frequency: 'monthly',
    status: 'active', nextChargeAt: '2026-06-10T10:00:00Z', createdAt: '2026-05-10T10:00:00Z', ...overrides,
  }
}