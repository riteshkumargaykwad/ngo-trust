import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import AppRoutes from '../../../routes/AppRoutes'
import { renderWithProviders } from '../../../test/render'
import { fetchHealth } from '../../../services/healthService'

vi.mock('../../../services/campaignService')
vi.mock('../../../services/ngoService')
vi.mock('../../../services/healthService', () => ({ fetchHealth: vi.fn().mockResolvedValue({ status: 'ok', database: 'ok', version: '0.3.0' }) }))

import * as campaignService from '../../../services/campaignService'

beforeEach(() => {
  vi.resetAllMocks()
  fetchHealth.mockResolvedValue({ status: 'ok', database: 'ok', version: '0.3.0' })
  campaignService.fetchCategories.mockResolvedValue([])
  campaignService.listCampaigns.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0 } })
})

const open = (route) => renderWithProviders(<AppRoutes />, { route })

describe('Design system page (UI consistency, NFR-U3)', () => {
  it('lists every token and shared component', async () => {
    open('/design')
    expect(screen.getByRole('heading', { level: 1, name: /design system/i })).toBeInTheDocument()
    for (const title of ['Colors', 'Typography', 'Buttons', 'Status chips', 'Progress', 'Feedback states', 'Verified badge', 'Form controls', 'File upload', 'Pagination', 'Modal']) {
      expect(screen.getByRole('region', { name: title })).toBeInTheDocument()
    }
    expect(screen.getByText('Transparency score')).toBeInTheDocument()
    expect(screen.getByText('In progress')).toBeInTheDocument()
    expect(await screen.findByText(/version 0\.3\.0/i)).toBeInTheDocument()
  })

  it('the modal example opens, closes with Esc and gives focus back', async () => {
    open('/design')
    const opener = screen.getByRole('button', { name: 'Open a modal' })
    await userEvent.click(opener)
    expect(screen.getByRole('dialog', { name: 'Example modal' })).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(opener).toHaveFocus()
  })

  it('shows field errors the same way everywhere', () => {
    open('/design')
    const field = screen.getByLabelText('Field with an error')
    expect(field).toHaveAttribute('aria-invalid', 'true')
    expect(field).toHaveAccessibleDescription('This is what an inline error looks like')
  })
})

describe('Shell', () => {
  it('has a skip link and labelled landmarks', () => {
    open('/design')
    expect(screen.getByRole('link', { name: /skip to content/i })).toHaveAttribute('href', '#main')
    expect(screen.getByRole('navigation', { name: 'Main' })).toBeInTheDocument()
    expect(screen.getByRole('main')).toBeInTheDocument()
    expect(screen.getByRole('contentinfo')).toBeInTheDocument()
  })
  it('an unknown route is a friendly 404 with a way home', () => {
    open('/nope/nothing')
    expect(screen.getByText(/page not found/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /back to home/i })).toHaveAttribute('href', '/')
  })
})
