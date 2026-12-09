import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import AppRoutes from '../../../routes/AppRoutes'
import { ApiError } from '../../../services/apiClient'
import { CATEGORIES, NGO_ADMIN, fakeFile, makeAuth, renderWithProviders, sampleCampaign, sampleNgo } from '../../../test/render'

vi.mock('../../../services/campaignService')
vi.mock('../../../services/ngoService')

import * as campaignService from '../../../services/campaignService'
import * as ngoService from '../../../services/ngoService'

const open = (route, ngo) => {
  ngoService.fetchMyNgo.mockResolvedValue(ngo)
  return renderWithProviders(<AppRoutes />, { route, auth: makeAuth({ user: NGO_ADMIN }) })
}
const type = async (label, text) => userEvent.type(await screen.findByLabelText(label), text)

beforeEach(() => {
  vi.resetAllMocks()
  campaignService.fetchCategories.mockResolvedValue(CATEGORIES)
  campaignService.listMyCampaigns.mockResolvedValue({ items: [], meta: { total: 0 } })
})

// ------------------------------------------------------------------ NGO registration
describe('NGO registration page', () => {
  it('validates the required fields without calling the API', async () => {
    open('/ngo/register', null)
    await userEvent.click(await screen.findByRole('button', { name: 'Register NGO' }))
    expect(await screen.findByText('NGO name is required')).toBeInTheDocument()
    expect(screen.getByText('Registration number is required')).toBeInTheDocument()
    expect(ngoService.createNgo).not.toHaveBeenCalled()
  })

  it('checks the website address', async () => {
    open('/ngo/register', null)
    await type(/^ngo name/i, 'Helping Hands')
    await type(/registration number/i, 'REG-1')
    await type(/website/i, 'not a web address')
    await userEvent.click(await screen.findByRole('button', { name: 'Register NGO' }))
    expect(await screen.findByText(/full web address/i)).toBeInTheDocument()
    expect(ngoService.createNgo).not.toHaveBeenCalled()
  })

  it('registers the NGO and goes to the overview', async () => {
    ngoService.createNgo.mockResolvedValue(sampleNgo())
    open('/ngo/register', null)
    await type(/^ngo name/i, '  Helping Hands ')
    await type(/registration number/i, 'REG-1')
    await type(/^city/i, 'Pune')
    await userEvent.click(await screen.findByRole('button', { name: 'Register NGO' }))
    await waitFor(() => expect(ngoService.createNgo).toHaveBeenCalledWith(expect.objectContaining({ name: 'Helping Hands', registration_no: 'REG-1', city: 'Pune' })))
    expect(await screen.findByText(/your ngo is registered/i)).toBeInTheDocument()
  })

  it('shows a duplicate registration number next to the field', async () => {
    ngoService.createNgo.mockRejectedValue(new ApiError({ status: 409, code: 'CONFLICT', message: 'An NGO with this registration number is already registered.' }))
    open('/ngo/register', null)
    await type(/^ngo name/i, 'Helping Hands')
    await type(/registration number/i, 'REG-1')
    await userEvent.click(await screen.findByRole('button', { name: 'Register NGO' }))
    expect(await screen.findByText(/registration number is already registered/i)).toBeInTheDocument()
  })

  it('shows a loading state while saving', async () => {
    let finish
    ngoService.createNgo.mockReturnValue(new Promise((r) => { finish = r }))
    open('/ngo/register', null)
    await type(/^ngo name/i, 'Helping Hands')
    await type(/registration number/i, 'REG-1')
    await userEvent.click(await screen.findByRole('button', { name: 'Register NGO' }))
    expect(await screen.findByRole('button', { name: /saving/i })).toBeDisabled()
    finish(sampleNgo())
  })

  it('a rejected NGO is edited and resubmitted', async () => {
    ngoService.updateNgo.mockResolvedValue(sampleNgo({ status: 'pending' }))
    open('/ngo/register', sampleNgo({ status: 'rejected', reviewNote: 'Wrong number' }))
    expect(await screen.findByDisplayValue('Helping Hands')).toBeInTheDocument()
    expect(screen.getByText(/sends the ngo back for another review/i)).toBeInTheDocument()
    await userEvent.clear(screen.getByLabelText(/registration number/i))
    await userEvent.type(screen.getByLabelText(/registration number/i), 'REG-2')
    await userEvent.click(screen.getByRole('button', { name: 'Save and resubmit' }))
    await waitFor(() => expect(ngoService.updateNgo).toHaveBeenCalledWith('n1', expect.objectContaining({ registration_no: 'REG-2' })))
    expect(await screen.findByText(/resubmitted for review/i)).toBeInTheDocument()
  })

  it('a verified NGO cannot change its registration details', async () => {
    open('/ngo/register', sampleNgo({ status: 'verified' }))
    expect(await screen.findByText(/cannot be changed once an ngo is verified/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /save/i })).not.toBeInTheDocument()
  })
})

// ------------------------------------------------------------------ NGO overview
describe('NGO overview', () => {
  it('asks a new NGO admin to register', async () => {
    open('/ngo', null)
    expect(await screen.findByText(/register your ngo to get started/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /register your ngo/i })).toHaveAttribute('href', '/ngo/register')
  })

  it('pending: explains the wait and blocks campaign creation', async () => {
    open('/ngo', sampleNgo({ status: 'pending' }))
    expect(await screen.findByText(/waiting for review/i)).toBeInTheDocument()
    expect(screen.getByText('Pending')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /new campaign/i })).toBeDisabled()
    expect(screen.getByText(/once your ngo is verified/i)).toBeInTheDocument()
  })

  it('rejected: shows the reviewer reason and a way to fix it', async () => {
    open('/ngo', sampleNgo({ status: 'rejected', reviewNote: 'The certificate is unreadable' }))
    expect(await screen.findByRole('note')).toHaveTextContent('The certificate is unreadable')
    expect(screen.getByText('Rejected')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /edit details and resubmit/i })).toHaveAttribute('href', '/ngo/register')
  })

  it('verified: campaign creation is available', async () => {
    open('/ngo', sampleNgo({ status: 'verified', verified: true }))
    expect(await screen.findByText(/your ngo is verified/i)).toBeInTheDocument()
    expect(within(screen.getByRole('main')).getByRole('link', { name: /new campaign/i })).toHaveAttribute('href', '/ngo/campaigns/new')
    expect(screen.getByText(/registration documents/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /upload document/i })).not.toBeInTheDocument()
  })

  it('lists the NGO campaigns with their status and actions', async () => {
    campaignService.listMyCampaigns.mockResolvedValue({
      items: [sampleCampaign({ id: 'a', title: 'Live one' }), sampleCampaign({ id: 'b', title: 'Draft one', status: 'draft' }), sampleCampaign({ id: 'c', title: 'Closed one', status: 'closed' })],
      meta: { total: 3 },
    })
    campaignService.publishCampaign.mockResolvedValue(sampleCampaign({ id: 'b', status: 'active' }))
    open('/ngo', sampleNgo({ status: 'verified' }))
    const table = await screen.findByRole('table', { name: 'Your campaigns' })
    expect(within(table).getByText('Live one')).toBeInTheDocument()
    expect(within(table).getByText('Draft')).toBeInTheDocument()
    expect(within(table).getByRole('button', { name: 'Publish Draft one' })).toBeInTheDocument()
    expect(within(table).queryByRole('link', { name: 'Edit Closed one' })).not.toBeInTheDocument()
    expect(within(table).getByRole('link', { name: 'Edit Live one' })).toHaveAttribute('href', '/ngo/campaigns/a/edit')

    await userEvent.click(within(table).getByRole('button', { name: 'Publish Draft one' }))
    await waitFor(() => expect(campaignService.publishCampaign).toHaveBeenCalledWith('b'))
    expect(await screen.findByText(/campaign published/i)).toBeInTheDocument()
  })

  it('shows an empty state when there are no campaigns', async () => {
    open('/ngo', sampleNgo({ status: 'verified' }))
    expect(await screen.findByText('No campaigns yet')).toBeInTheDocument()
  })
})

describe('NGO documents (AC3.8 on the screen)', () => {
  const pending = (docs = []) => sampleNgo({ status: 'pending', documents: docs })

  it('lists uploaded documents', async () => {
    open('/ngo', pending([{ id: 'd1', docType: 'pan_card', fileName: 'pan.pdf', sizeBytes: 2048, uploadedAt: '2026-05-02T00:00:00Z' }]))
    const item = (await screen.findByText(/pan\.pdf/)).closest('li')
    expect(item).toHaveTextContent('PAN card')
    expect(screen.getByText(/2\.0 KB/)).toBeInTheDocument()
  })

  it('refuses a wrong file type or an oversized file before uploading', async () => {
    const { container } = open('/ngo', pending())
    await screen.findByRole('button', { name: /upload document/i })
    const input = container.querySelector('input[type="file"]')

    await userEvent.upload(input, fakeFile('virus.exe', 'application/x-msdownload'), { applyAccept: false })
    expect(await screen.findByRole('alert')).toHaveTextContent(/only pdf, jpg and png/i)

    await userEvent.upload(input, fakeFile('huge.pdf', 'application/pdf', 11 * 1024 * 1024))
    expect(await screen.findByText(/larger than 10 MB/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /upload document/i })).toBeDisabled()
    expect(ngoService.uploadNgoDocument).not.toHaveBeenCalled()
  })

  it('uploads a valid file with the chosen document type', async () => {
    ngoService.uploadNgoDocument.mockResolvedValue({ id: 'd2' })
    const { container } = open('/ngo', pending())
    await screen.findByRole('button', { name: /upload document/i })
    await userEvent.selectOptions(screen.getByLabelText('Document type'), 'pan_card')
    const file = fakeFile('pan.pdf', 'application/pdf', 5000)
    await userEvent.upload(container.querySelector('input[type="file"]'), file)
    expect(await screen.findByText('pan.pdf')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /upload document/i }))
    await waitFor(() => expect(ngoService.uploadNgoDocument).toHaveBeenCalledWith('n1', file, 'pan_card'))
    expect(await screen.findByText(/document uploaded/i)).toBeInTheDocument()
  })

  it('shows a server refusal (wrong real type) as an error toast', async () => {
    ngoService.uploadNgoDocument.mockRejectedValue(new ApiError({ status: 415, code: 'UNSUPPORTED_MEDIA_TYPE', message: 'Only PDF, JPG and PNG files are accepted.' }))
    const { container } = open('/ngo', pending())
    await screen.findByRole('button', { name: /upload document/i })
    await userEvent.upload(container.querySelector('input[type="file"]'), fakeFile('renamed.pdf', 'application/pdf'))
    await userEvent.click(screen.getByRole('button', { name: /upload document/i }))
    expect((await screen.findAllByRole('alert'))[0]).toHaveTextContent(/only pdf, jpg and png/i)
  })
})

// ------------------------------------------------------------------ campaign wizard
describe('Campaign wizard (FR-3.1)', () => {
  const verified = sampleNgo({ status: 'verified' })

  async function fillBasics() {
    await type(/campaign title/i, 'Eye camp')
    await userEvent.selectOptions(screen.getByLabelText(/category/i), 'cat1')
    await type(/the story/i, 'Free eye screening for 500 people.')
  }

  it('is closed to NGOs that are not verified yet', async () => {
    open('/ngo/campaigns/new', sampleNgo({ status: 'pending' }))
    expect(await screen.findByText(/your ngo must be verified first/i)).toBeInTheDocument()
    expect(screen.queryByLabelText(/campaign title/i)).not.toBeInTheDocument()
  })

  it('step 1 needs a title, a category and a story', async () => {
    open('/ngo/campaigns/new', verified)
    await userEvent.click(await screen.findByRole('button', { name: 'Next' }))
    expect(await screen.findByText('Title is required')).toBeInTheDocument()
    expect(screen.getByText('Choose a category', { selector: 'p' })).toBeInTheDocument()
    expect(screen.getByText(/at least 10 characters/i)).toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'Progress' })).toHaveTextContent('Basics')
  })

  it('step 2 checks the money, the date and every tier', async () => {
    open('/ngo/campaigns/new', verified)
    await screen.findByLabelText(/campaign title/i)
    await fillBasics()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    await userEvent.click(await screen.findByRole('button', { name: /save draft and continue/i }))
    expect(await screen.findByText('Target is required')).toBeInTheDocument()
    expect(screen.getByText('End date is required')).toBeInTheDocument()
    expect(screen.getByText('Add at least one donation tier')).toBeInTheDocument()
    expect(campaignService.createCampaign).not.toHaveBeenCalled()

    // a half-filled tier is reported field by field
    await userEvent.type(screen.getByLabelText(/tier 1 label/i), 'Screening')
    await type(/target amount/i, '10.123')
    await userEvent.click(screen.getByRole('button', { name: /save draft and continue/i }))
    expect(await screen.findByText(/amount like/i)).toBeInTheDocument()
    expect(screen.getByText('Amount is required')).toBeInTheDocument()
    expect(screen.queryByText('Add at least one donation tier')).not.toBeInTheDocument()
    expect(campaignService.createCampaign).not.toHaveBeenCalled()
  })

  it('adds and removes tiers (at most 10)', async () => {
    open('/ngo/campaigns/new', verified)
    await screen.findByLabelText(/campaign title/i)
    await fillBasics()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    await screen.findByRole('button', { name: /add tier/i })
    expect(screen.queryByRole('button', { name: /remove tier/i })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /add tier/i }))
    expect(screen.getAllByLabelText(/tier \d+ label/i)).toHaveLength(2)
    await userEvent.click(screen.getByRole('button', { name: 'Remove tier 1' }))
    expect(screen.getAllByLabelText(/tier \d+ label/i)).toHaveLength(1)
    for (let i = 0; i < 9; i++) await userEvent.click(screen.getByRole('button', { name: /add tier/i }))
    expect(screen.getAllByLabelText(/tier \d+ label/i)).toHaveLength(10)
    expect(screen.getByRole('button', { name: /add tier/i })).toBeDisabled()
  })

  it('creates the draft, then offers a cover image, then a review and publish', async () => {
    campaignService.createCampaign.mockResolvedValue(sampleCampaign({ id: 'new1', status: 'draft' }))
    campaignService.uploadCover.mockResolvedValue(sampleCampaign({ id: 'new1', status: 'draft', coverUrl: '/api/v1/files/covers/x.png' }))
    campaignService.publishCampaign.mockResolvedValue(sampleCampaign({ id: 'new1', status: 'active' }))
    campaignService.fetchCampaign.mockResolvedValue(sampleCampaign({ id: 'new1' }))
    const { container } = open('/ngo/campaigns/new', verified)

    await screen.findByLabelText(/campaign title/i)
    await fillBasics()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))

    await type(/target amount/i, '100000')
    await userEvent.type(screen.getByLabelText(/end date/i), '2030-01-31')
    await userEvent.type(screen.getByLabelText(/tier 1 label/i), 'Screening')
    await userEvent.type(screen.getAllByLabelText(/amount \(₹\)/i)[1], '500')
    await userEvent.click(screen.getByRole('button', { name: /save draft and continue/i }))

    await waitFor(() => expect(campaignService.createCampaign).toHaveBeenCalledTimes(1))
    expect(campaignService.createCampaign).toHaveBeenCalledWith({
      title: 'Eye camp', description: 'Free eye screening for 500 people.', category_id: 'cat1', target_amount: '100000',
      min_donation: '', end_date: '2030-01-31', tiers: [{ label: 'Screening', amount: '500', impact_text: '' }],
    })
    expect(await screen.findByRole('heading', { name: 'Cover image' })).toBeInTheDocument()

    // an image is accepted, a PDF is not
    const input = container.querySelector('input[type="file"]')
    await userEvent.upload(input, fakeFile('cover.pdf', 'application/pdf'), { applyAccept: false })
    expect(await screen.findByRole('alert')).toHaveTextContent(/only jpg and png images/i)
    const image = fakeFile('cover.png', 'image/png', 4000)
    await userEvent.upload(input, image)
    await userEvent.click(screen.getByRole('button', { name: 'Upload cover' }))
    await waitFor(() => expect(campaignService.uploadCover).toHaveBeenCalledWith('new1', image))
    expect(await screen.findByText(/cover image uploaded/i)).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByRole('heading', { name: 'Review' })).toBeInTheDocument()
    expect(screen.getByText('How it will look in the list')).toBeInTheDocument()
    expect(screen.getByText('₹1,00,000.00')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Publish campaign' }))
    await waitFor(() => expect(campaignService.publishCampaign).toHaveBeenCalledWith('new1'))
    expect(await screen.findByText(/your campaign is now live/i)).toBeInTheDocument()
  })

  it('goes back to the right step when the server rejects a basic field', async () => {
    campaignService.createCampaign.mockRejectedValue(new ApiError({ status: 422, code: 'VALIDATION_FAILED', message: 'Please correct the highlighted fields.', details: [{ field: 'category_id', message: 'that category does not exist' }] }))
    open('/ngo/campaigns/new', verified)
    await screen.findByLabelText(/campaign title/i)
    await fillBasics()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    await type(/target amount/i, '100000')
    await userEvent.type(screen.getByLabelText(/end date/i), '2030-01-31')
    await userEvent.type(screen.getByLabelText(/tier 1 label/i), 'Screening')
    await userEvent.type(screen.getAllByLabelText(/amount \(₹\)/i)[1], '500')
    await userEvent.click(screen.getByRole('button', { name: /save draft and continue/i }))
    expect(await screen.findByText(/category does not exist/i)).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Basics' })).toBeInTheDocument()
  })

  it('editing an active campaign locks the tiers and keeps the data', async () => {
    campaignService.fetchCampaign.mockResolvedValue(sampleCampaign({ id: 'live1', status: 'active' }))
    campaignService.updateCampaign.mockResolvedValue(sampleCampaign({ id: 'live1', status: 'active', title: 'Eye camp v2' }))
    open('/ngo/campaigns/live1/edit', verified)
    expect(await screen.findByDisplayValue('Eye camp for 500 people')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    expect(await screen.findByText(/tiers can only be changed while the campaign is a draft/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/tier 1 label/i)).toBeDisabled()
    expect(screen.queryByRole('button', { name: /add tier/i })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /save and continue/i }))
    await waitFor(() => expect(campaignService.updateCampaign).toHaveBeenCalledWith('live1', expect.objectContaining({ target_amount: '100000.00' })))
  })

  it('shows a server error from saving', async () => {
    campaignService.createCampaign.mockRejectedValue(new ApiError({ status: 403, code: 'FORBIDDEN', message: 'Your NGO must be verified before you can create campaigns.' }))
    open('/ngo/campaigns/new', verified)
    await screen.findByLabelText(/campaign title/i)
    await fillBasics()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    await type(/target amount/i, '100000')
    await userEvent.type(screen.getByLabelText(/end date/i), '2030-01-31')
    await userEvent.type(screen.getByLabelText(/tier 1 label/i), 'Screening')
    await userEvent.type(screen.getAllByLabelText(/amount \(₹\)/i)[1], '500')
    await userEvent.click(screen.getByRole('button', { name: /save draft and continue/i }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/must be verified/i)
  })
})
