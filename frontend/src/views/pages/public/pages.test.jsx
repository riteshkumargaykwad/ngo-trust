import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import AppRoutes from '../../../routes/AppRoutes'
import { ApiError } from '../../../services/apiClient'

vi.mock('../../../services/campaignService', () => ({ fetchCategories: vi.fn() }))
vi.mock('../../../services/healthService', () => ({ fetchHealth: vi.fn() }))

import { fetchCategories } from '../../../services/campaignService'
import { fetchHealth } from '../../../services/healthService'

function renderAt(path) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={[path]}>
        <AppRoutes />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  vi.resetAllMocks()
})

describe('HomePage (React -> API slice)', () => {
  it('shows the journey, categories and system status from the API', async () => {
    fetchCategories.mockResolvedValue([
      { id: '1', name: 'Eye-care', slug: 'eye-care' },
      { id: '2', name: 'Education', slug: 'education' },
    ])
    fetchHealth.mockResolvedValue({ status: 'ok', database: 'ok', version: '0.2.0' })
    renderAt('/')

    expect(screen.getByRole('heading', { level: 1, name: /see what happens after you donate/i })).toBeInTheDocument()
    expect(screen.getByRole('list', { name: /the donation journey/i })).toHaveTextContent('Evidence')
    expect(await screen.findByText('Eye-care')).toBeInTheDocument()
    expect(screen.getByText('Education')).toBeInTheDocument()
    expect(await screen.findByText(/version 0\.2\.0/i)).toBeInTheDocument()
    expect(screen.getAllByText('Running')).toHaveLength(2)
  })

  it('shows loading placeholders first', () => {
    fetchCategories.mockReturnValue(new Promise(() => {}))
    fetchHealth.mockReturnValue(new Promise(() => {}))
    renderAt('/')
    expect(screen.getByLabelText(/loading categories/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/checking system status/i)).toBeInTheDocument()
  })

  it('shows plain-language errors with retry when the API is down', async () => {
    const err = new ApiError({ status: 0, code: 'NETWORK', message: 'We could not reach the server. Check your connection and try again.' })
    fetchCategories.mockRejectedValue(err)
    fetchHealth.mockRejectedValue(err)
    renderAt('/')
    await waitFor(() => expect(screen.getAllByRole('alert')).toHaveLength(2))
    const alerts = screen.getAllByRole('alert')
    expect(alerts[0]).toHaveTextContent(/could not reach the server/i)
    expect(alerts[1]).toHaveTextContent(/could not reach the server/i)
    expect(screen.getAllByRole('button', { name: /try again/i })).toHaveLength(2)
  })

  it('shows an empty state when there are no categories', async () => {
    fetchCategories.mockResolvedValue([])
    fetchHealth.mockResolvedValue({ status: 'ok', database: 'ok', version: 'x' })
    renderAt('/')
    expect(await screen.findByText(/no categories yet/i)).toBeInTheDocument()
  })

  it('marks the database as unavailable when health reports it down', async () => {
    fetchCategories.mockResolvedValue([])
    fetchHealth.mockResolvedValue({ status: 'degraded', database: 'down', version: 'x' })
    renderAt('/')
    await waitFor(() => expect(screen.getByText('Unavailable')).toBeInTheDocument())
  })
})

describe('Routing', () => {
  it('renders the design system page at /design', () => {
    renderAt('/design')
    expect(screen.getByRole('heading', { level: 1, name: /design system/i })).toBeInTheDocument()
    // every status entity from the style guide is listed
    expect(screen.getByText('Transparency score')).toBeInTheDocument()
    expect(screen.getByText('In progress')).toBeInTheDocument()
  })

  it('renders a not-found page for unknown routes', () => {
    renderAt('/nope/nothing')
    expect(screen.getByText(/page not found/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /back to home/i })).toHaveAttribute('href', '/')
  })

  it('has a skip link and a labelled main navigation (accessibility)', () => {
    renderAt('/design')
    expect(screen.getByRole('link', { name: /skip to content/i })).toHaveAttribute('href', '#main')
    expect(screen.getByRole('navigation', { name: 'Main' })).toBeInTheDocument()
    expect(screen.getByRole('main')).toBeInTheDocument()
  })
})
