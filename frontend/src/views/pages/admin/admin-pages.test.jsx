import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import AppRoutes from '../../../routes/AppRoutes'
import { ApiError } from '../../../services/apiClient'
import { PLATFORM_ADMIN, makeAuth, renderWithProviders, sampleNgo } from '../../../test/render'

vi.mock('../../../services/ngoService')
vi.mock('../../../services/campaignService')

import * as ngoService from '../../../services/ngoService'

const queue = (items, meta = {}) => ({ items, meta: { total: items.length, total_pages: 1, page: 1, limit: 20, ...meta } })
const doc = { id: 'd1', docType: 'registration_certificate', fileName: 'cert.pdf', mime: 'application/pdf', sizeBytes: 2048, downloadUrl: '/api/v1/documents/d1/file' }

const open = () => renderWithProviders(<AppRoutes />, { route: '/admin/ngos', auth: makeAuth({ user: PLATFORM_ADMIN }) })
const card = async (name) => (await screen.findByRole('article', { name })).closest('article')

beforeEach(() => {
  vi.resetAllMocks()
  ngoService.fetchAdminNgos.mockResolvedValue(queue([sampleNgo({ documents: [doc] }), sampleNgo({ id: 'n2', name: 'Second NGO', documents: [] })]))
})

describe('NGO review queue (AC3.6, AC3.7 on the screen)', () => {
  it('loads the pending queue with details and documents', async () => {
    open()
    const first = await card('Helping Hands')
    expect(within(first).getByText('Pending')).toBeInTheDocument()
    expect(within(first).getByText('REG-1')).toBeInTheDocument()
    expect(within(first).getByText('Ravi NGO (ravi@example.org)')).toBeInTheDocument()
    expect(within(first).getByText('Pune, Maharashtra')).toBeInTheDocument()
    expect(within(first).getByText('Registration certificate')).toBeInTheDocument()
    expect(within(first).getByRole('button', { name: 'Approve' })).toBeInTheDocument()
    expect(within(await card('Second NGO')).getByText('No documents uploaded.')).toBeInTheDocument()
    expect(ngoService.fetchAdminNgos).toHaveBeenCalledWith({ status: 'pending', page: 1 })
  })

  it('opens a document in a new tab using the admin token', async () => {
    ngoService.fetchDocumentObjectUrl.mockResolvedValue('blob:abc')
    const openTab = vi.spyOn(window, 'open').mockImplementation(() => null)
    open()
    await userEvent.click(await screen.findByRole('button', { name: /view registration certificate document/i }))
    await waitFor(() => expect(ngoService.fetchDocumentObjectUrl).toHaveBeenCalledWith('/api/v1/documents/d1/file'))
    expect(openTab).toHaveBeenCalledWith('blob:abc', '_blank', 'noopener')
    openTab.mockRestore()
  })

  it('tells the admin when a document cannot be opened', async () => {
    ngoService.fetchDocumentObjectUrl.mockRejectedValue(new ApiError({ status: 404, code: 'NOT_FOUND', message: 'That file does not exist.' }))
    open()
    await userEvent.click(await screen.findByRole('button', { name: /view registration certificate document/i }))
    expect((await screen.findAllByRole('alert'))[0]).toHaveTextContent(/that file does not exist/i)
  })

  it('approves after a confirmation step', async () => {
    ngoService.approveNgo.mockResolvedValue(sampleNgo({ status: 'verified' }))
    open()
    await userEvent.click(within(await card('Helping Hands')).getByRole('button', { name: 'Approve' }))
    const dialog = await screen.findByRole('dialog', { name: 'Approve this NGO?' })
    expect(ngoService.approveNgo).not.toHaveBeenCalled() // nothing happens before confirming
    await userEvent.click(within(dialog).getByRole('button', { name: 'Approve NGO' }))
    await waitFor(() => expect(ngoService.approveNgo).toHaveBeenCalledWith('n1'))
    expect(await screen.findByText(/helping hands is now verified/i)).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  })

  it('cancel closes the approval dialog without approving', async () => {
    open()
    await userEvent.click(within(await card('Helping Hands')).getByRole('button', { name: 'Approve' }))
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(ngoService.approveNgo).not.toHaveBeenCalled()
  })

  it('rejecting needs a reason (AC3.7)', async () => {
    open()
    await userEvent.click(within(await card('Helping Hands')).getByRole('button', { name: 'Reject' }))
    const dialog = await screen.findByRole('dialog', { name: 'Reject this NGO?' })

    await userEvent.click(within(dialog).getByRole('button', { name: 'Reject NGO' }))
    expect(await within(dialog).findByText(/a reason is required/i)).toBeInTheDocument()
    expect(within(dialog).getByLabelText(/reason/i)).toHaveAttribute('aria-invalid', 'true')

    await userEvent.type(within(dialog).getByLabelText(/reason/i), 'ab')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Reject NGO' }))
    expect(await within(dialog).findByText(/at least 3 characters/i)).toBeInTheDocument()
    expect(ngoService.rejectNgo).not.toHaveBeenCalled()
  })

  it('sends the reason when rejecting', async () => {
    ngoService.rejectNgo.mockResolvedValue(sampleNgo({ status: 'rejected' }))
    open()
    await userEvent.click(within(await card('Helping Hands')).getByRole('button', { name: 'Reject' }))
    const dialog = await screen.findByRole('dialog')
    await userEvent.type(within(dialog).getByLabelText(/reason/i), '  Certificate does not match the name  ')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Reject NGO' }))
    await waitFor(() => expect(ngoService.rejectNgo).toHaveBeenCalledWith('n1', 'Certificate does not match the name'))
    expect(await screen.findByText(/was rejected/i)).toBeInTheDocument()
  })

  it('shows a server problem when approving fails', async () => {
    ngoService.approveNgo.mockRejectedValue(new ApiError({ status: 409, code: 'CONFLICT', message: 'Only pending NGOs can be reviewed. This NGO is verified.' }))
    open()
    await userEvent.click(within(await card('Helping Hands')).getByRole('button', { name: 'Approve' }))
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Approve NGO' }))
    expect((await screen.findAllByRole('alert'))[0]).toHaveTextContent(/only pending ngos can be reviewed/i)
  })

  it('switches between pending, verified and rejected', async () => {
    open()
    await screen.findByRole('article', { name: 'Helping Hands' })
    ngoService.fetchAdminNgos.mockResolvedValue(queue([sampleNgo({ id: 'r1', name: 'Turned Down', status: 'rejected', reviewNote: 'Wrong number' })]))
    await userEvent.click(screen.getByRole('button', { name: 'Rejected' }))
    const rejected = await card('Turned Down')
    expect(within(rejected).getByText('Wrong number')).toBeInTheDocument()
    expect(within(rejected).queryByRole('button', { name: 'Approve' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Rejected' })).toHaveAttribute('aria-pressed', 'true')
    expect(ngoService.fetchAdminNgos).toHaveBeenLastCalledWith({ status: 'rejected', page: 1 })
  })

  it('shows an empty state and an error state', async () => {
    ngoService.fetchAdminNgos.mockResolvedValueOnce(queue([]))
    const { unmount } = open()
    expect(await screen.findByText('No NGOs are waiting for review')).toBeInTheDocument()
    unmount()

    ngoService.fetchAdminNgos.mockRejectedValueOnce(new ApiError({ status: 500, code: 'INTERNAL_ERROR', message: 'Something went wrong on our side. Please try again.' }))
    open()
    expect(await screen.findByRole('alert')).toHaveTextContent(/something went wrong/i)
  })

  it('paginates a long queue', async () => {
    ngoService.fetchAdminNgos.mockResolvedValue(queue([sampleNgo()], { total: 45, total_pages: 3 }))
    open()
    await screen.findByRole('article', { name: 'Helping Hands' })
    await userEvent.click(screen.getByRole('button', { name: 'Page 2' }))
    await waitFor(() => expect(ngoService.fetchAdminNgos).toHaveBeenLastCalledWith({ status: 'pending', page: 2 }))
  })
})
