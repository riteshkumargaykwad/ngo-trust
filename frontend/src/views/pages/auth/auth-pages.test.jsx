import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import AppRoutes from '../../../routes/AppRoutes'
import { ApiError } from '../../../services/apiClient'
import { DONOR, NGO_ADMIN, makeAuth, renderWithLiveAuth, renderWithProviders, sampleDonorDashboard } from '../../../test/render'

vi.mock('../../../services/campaignService')
vi.mock('../../../services/ngoService')
vi.mock('../../../services/authService')
vi.mock('../../../services/dashboardService')

import * as authService from '../../../services/authService'
import * as campaignService from '../../../services/campaignService'
import * as ngoService from '../../../services/ngoService'
import * as dashboardService from '../../../services/dashboardService'

beforeEach(() => {
  vi.resetAllMocks()
  campaignService.fetchCategories.mockResolvedValue([])
  campaignService.listCampaigns.mockResolvedValue({ items: [], meta: { total: 0, total_pages: 0 } })
  ngoService.fetchMyNgo.mockResolvedValue(null)
  dashboardService.fetchDonorDashboard.mockResolvedValue(sampleDonorDashboard())
})

const type = async (label, text) => userEvent.type(await screen.findByLabelText(label), text)
const apiError = (status, message, details = [], code = 'X') => new ApiError({ status, code, message, details })

describe('Login page', () => {
  const open = (auth = makeAuth()) => renderWithProviders(<AppRoutes />, { route: '/login', auth })

  it('shows inline errors and does not call the API when the form is empty', async () => {
    const { auth } = open()
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByText('Email is required')).toBeInTheDocument()
    expect(screen.getByText('Password is required')).toBeInTheDocument()
    expect(screen.getByLabelText(/email/i)).toHaveAttribute('aria-invalid', 'true')
    expect(auth.login).not.toHaveBeenCalled()
  })

  it('rejects a badly formed email before sending', async () => {
    const { auth } = open()
    await type(/email/i, 'not-an-email')
    await type(/password/i, 'x')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByText(/valid email address/i)).toBeInTheDocument()
    expect(auth.login).not.toHaveBeenCalled()
  })

  it('shows a loading state, then goes to the role home', async () => {
    let finish
    const { login } = renderWithLiveAuth(<AppRoutes />, { route: '/login', loginAs: NGO_ADMIN })
    login.mockImplementation(() => new Promise((r) => { finish = () => r(NGO_ADMIN) }))
    await type(/email/i, ' ravi@example.org ')
    await type(/password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))

    const busy = await screen.findByRole('button', { name: /logging in/i })
    expect(busy).toBeDisabled()
    expect(busy).toHaveAttribute('aria-busy', 'true')
    expect(login).toHaveBeenCalledWith('ravi@example.org', 'Passw0rd')
    finish()
  })

  it.each([
    [apiError(401, 'Email or password is incorrect.'), /email or password is incorrect/i],
    [apiError(429, 'Too many failed attempts. Try again in 15 minute(s).', [], 'ACCOUNT_LOCKED'), /too many failed attempts/i],
    [apiError(0, 'We could not reach the server. Check your connection and try again.', [], 'NETWORK'), /could not reach the server/i],
  ])('shows the server problem in plain language', async (error, text) => {
    open(makeAuth({ login: vi.fn().mockRejectedValue(error) }))
    await type(/email/i, 'a@b.co')
    await type(/password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(text)
    expect(screen.getByRole('button', { name: 'Log in' })).toBeEnabled()
  })

  it('links to registration and password reset', () => {
    open()
    expect(screen.getByRole('link', { name: /create an account/i })).toHaveAttribute('href', '/register')
    expect(screen.getByRole('link', { name: /forgot password/i })).toHaveAttribute('href', '/forgot-password')
  })

  it('returns to the page the user wanted after logging in', async () => {
    // a signed-out visitor opens a protected page, is sent to login, logs in and lands back on it
    const { login } = renderWithLiveAuth(<AppRoutes />, { route: '/ngo', loginAs: NGO_ADMIN })
    expect(screen.getByRole('heading', { name: 'Log in' })).toBeInTheDocument()
    await type(/email/i, 'ravi@example.org')
    await type(/password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByText(/register your ngo to get started/i)).toBeInTheDocument()
    expect(login).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('heading', { name: 'Log in' })).not.toBeInTheDocument()
  })

  it('sends each role to its own home after logging in', async () => {
    renderWithLiveAuth(<AppRoutes />, { route: '/login', loginAs: DONOR })
    await type(/email/i, 'asha@example.org')
    await type(/password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByRole('heading', { name: /welcome back, asha/i })).toBeInTheDocument()
  })
  it('toggles password visibility, clears password on failed login, and supports shared-device mode', async () => {
    open(makeAuth({ login: vi.fn().mockRejectedValue(apiError(401, 'Email or password is incorrect.')) }))
    const pwInput = screen.getByLabelText(/^password \*$/i)
    expect(pwInput).toHaveAttribute('type', 'password')
    await userEvent.click(screen.getByRole('button', { name: /reveal characters/i }))
    expect(pwInput).toHaveAttribute('type', 'text')
    await userEvent.click(screen.getByRole('button', { name: /conceal characters/i }))
    expect(pwInput).toHaveAttribute('type', 'password')

    await userEvent.click(screen.getByRole('checkbox', { name: /keep me signed in/i }))
    expect(screen.getByText(/shared-device mode/i)).toBeInTheDocument()

    await type(/email/i, 'a@b.co')
    await userEvent.type(pwInput, 'WrongPass1')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/email or password is incorrect/i)
    expect(pwInput).toHaveValue('')
  })
})
describe('Register page', () => {
  const open = (auth = makeAuth()) => renderWithProviders(<AppRoutes />, { route: '/register', auth })

  it('shows what is wrong with a weak password and updates the checklist and strength bar live', async () => {
    open()
    const rules = screen.getByRole('list', { name: /password requirements/i })
    expect(rules).toHaveTextContent('At least 8 characters (not met yet)')
    await type(/^password \*$/i, 'abc')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText(/password needs: at least 8 characters, one uppercase letter, one digit/i)).toBeInTheDocument()

    await userEvent.clear(screen.getByLabelText(/^password \*$/i))
    await type(/^password \*$/i, 'Strong-Pass9')
    expect(rules).toHaveTextContent('At least 8 characters (met)')
    expect(rules).toHaveTextContent('One uppercase letter (met)')
    expect(rules).toHaveTextContent('One lowercase letter (met)')
    expect(rules).toHaveTextContent('One digit (met)')
    expect(screen.getByText('Strong')).toBeInTheDocument()
  })

  it('validates every field including confirm password and does not call the API', async () => {
    const { auth } = open()
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText('Name is required')).toBeInTheDocument()
    expect(screen.getByText('Email is required')).toBeInTheDocument()
    expect(screen.getByText('Password is required')).toBeInTheDocument()
    expect(screen.getByText('Please confirm your password')).toBeInTheDocument()
    expect(auth.register).not.toHaveBeenCalled()
  })

  it('rejects mismatched confirmation or personal-info passwords', async () => {
    const { auth } = open()
    await type(/full name/i, 'Asha Patil')
    await type(/email/i, 'asha@example.org')
    await type(/^password \*$/i, 'Asha12345')
    await type(/confirm password/i, 'Different1')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText(/must not contain your name or email/i)).toBeInTheDocument()
    expect(screen.getByText('Passwords do not match')).toBeInTheDocument()
    expect(auth.register).not.toHaveBeenCalled()
  })

  it('sends the chosen role', async () => {
    const register = vi.fn().mockResolvedValue(NGO_ADMIN)
    open(makeAuth({ register }))
    await type(/full name/i, ' Ravi ')
    await type(/email/i, 'ravi@example.org')
    await type(/^password \*$/i, 'Passw0rd')
    await type(/confirm password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('radio', { name: /i represent an ngo/i }))
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    await waitFor(() => expect(register).toHaveBeenCalledWith({ name: 'Ravi', email: 'ravi@example.org', password: 'Passw0rd', role: 'ngo_admin' }))
  })

  it('donor is the default role', async () => {
    const register = vi.fn().mockResolvedValue(DONOR)
    open(makeAuth({ register }))
    expect(screen.getByRole('radio', { name: /i want to donate/i })).toBeChecked()
    await type(/full name/i, 'Asha')
    await type(/email/i, 'r1@example.org')
    await type(/^password \*$/i, 'Passw0rd')
    await type(/confirm password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    await waitFor(() => expect(register).toHaveBeenCalledWith(expect.objectContaining({ role: 'donor' })))
  })

  it('shows server validation errors next to the fields', async () => {
    const register = vi.fn().mockRejectedValue(apiError(422, 'Please correct the highlighted fields.', [{ field: 'email', message: 'must be a valid email address' }], 'VALIDATION_FAILED'))
    open(makeAuth({ register }))
    await type(/full name/i, 'Asha')
    await type(/email/i, 'r1@example.org')
    await type(/^password \*$/i, 'Passw0rd')
    await type(/confirm password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText(/email must be a valid email address/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/email/i)).toHaveAttribute('aria-invalid', 'true')
  })

  it('tells the user when the email is already registered', async () => {
    const register = vi.fn().mockRejectedValue(apiError(409, 'An account with this email already exists.', [], 'CONFLICT'))
    open(makeAuth({ register }))
    await type(/full name/i, 'Asha')
    await type(/email/i, 'r1@example.org')
    await type(/^password \*$/i, 'Passw0rd')
    await type(/confirm password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText('An account with this email already exists.')).toBeInTheDocument()
  })

  it('shows a loading state while registering', async () => {
    let finish
    open(makeAuth({ register: vi.fn(() => new Promise((r) => { finish = r })) }))
    await type(/full name/i, 'Asha')
    await type(/email/i, 'r1@example.org')
    await type(/^password \*$/i, 'Passw0rd')
    await type(/confirm password/i, 'Passw0rd')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByRole('button', { name: /creating account/i })).toBeDisabled()
    finish(DONOR)
  })
})

describe('Forgot and reset password', () => {
  it('always answers the same way after requesting a link', async () => {
    authService.forgotPassword.mockResolvedValue()
    renderWithProviders(<AppRoutes />, { route: '/forgot-password' })
    await userEvent.click(screen.getByRole('button', { name: /send reset link/i }))
    expect(await screen.findByText('Email is required')).toBeInTheDocument()
    expect(authService.forgotPassword).not.toHaveBeenCalled()

    await type(/email/i, 'someone@example.org')
    await userEvent.click(screen.getByRole('button', { name: /send reset link/i }))
    expect(await screen.findByText(/if that email is registered/i)).toBeInTheDocument()
    expect(authService.forgotPassword).toHaveBeenCalledWith('someone@example.org')
  })

  it('the reset page needs the token from the email', () => {
    renderWithProviders(<AppRoutes />, { route: '/reset-password' })
    expect(screen.getByRole('alert')).toHaveTextContent(/needs the link from your reset email/i)
    expect(screen.getByRole('link', { name: /request a new link/i })).toHaveAttribute('href', '/forgot-password')
  })

  it('checks the new password and that both entries match', async () => {
    renderWithProviders(<AppRoutes />, { route: '/reset-password?token=abc' })
    await type(/^new password/i, 'weak')
    await type(/confirm new password/i, 'different')
    await userEvent.click(screen.getByRole('button', { name: /change password/i }))
    expect(await screen.findByText(/password needs/i)).toBeInTheDocument()
    expect(authService.resetPassword).not.toHaveBeenCalled()
  })

  it('changes the password, tells the user and goes to login', async () => {
    authService.resetPassword.mockResolvedValue()
    renderWithProviders(<AppRoutes />, { route: '/reset-password?token=abc' })
    await type(/^new password/i, 'Brand-New1pass')
    await type(/confirm new password/i, 'Brand-New1pass')
    await userEvent.click(screen.getByRole('button', { name: /change password/i }))
    await waitFor(() => expect(authService.resetPassword).toHaveBeenCalledWith('abc', 'Brand-New1pass'))
    expect(await screen.findByRole('heading', { name: 'Log in' })).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent(/password was changed/i)
  })

  it('shows an expired link problem', async () => {
    authService.resetPassword.mockRejectedValue(apiError(400, 'This reset link is invalid or has expired. Please request a new one.', [], 'BAD_REQUEST'))
    renderWithProviders(<AppRoutes />, { route: '/reset-password?token=old' })
    await type(/^new password/i, 'Brand-New1pass')
    await type(/confirm new password/i, 'Brand-New1pass')
    await userEvent.click(screen.getByRole('button', { name: /change password/i }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/invalid or has expired/i)
  })
})

describe('Profile page (FR-1.7)', () => {
  it('saves the name and phone', async () => {
    const updateProfile = vi.fn().mockResolvedValue({ ...DONOR, name: 'New Name' })
    renderWithProviders(<AppRoutes />, { route: '/account', auth: makeAuth({ user: DONOR, updateProfile }) })
    expect(screen.getByLabelText('Email')).toBeDisabled()
    expect(screen.getByLabelText('Role')).toHaveValue('Donor')

    await userEvent.clear(screen.getByLabelText(/full name/i))
    await userEvent.type(screen.getByLabelText(/full name/i), ' New Name ')
    await userEvent.type(screen.getByLabelText(/phone/i), '+91 98765 43210')
    await userEvent.click(screen.getByRole('button', { name: /save changes/i }))
    await waitFor(() => expect(updateProfile).toHaveBeenCalledWith({ name: 'New Name', phone: '+91 98765 43210' }))
    expect(await screen.findByText(/your profile was saved/i)).toBeInTheDocument()
  })

  it('validates before saving', async () => {
    const updateProfile = vi.fn()
    renderWithProviders(<AppRoutes />, { route: '/account', auth: makeAuth({ user: DONOR, updateProfile }) })
    await userEvent.clear(screen.getByLabelText(/full name/i))
    await userEvent.type(screen.getByLabelText(/phone/i), 'call me')
    await userEvent.click(screen.getByRole('button', { name: /save changes/i }))
    expect(await screen.findByText('Name is required')).toBeInTheDocument()
    expect(screen.getByText(/valid phone number/i)).toBeInTheDocument()
    expect(updateProfile).not.toHaveBeenCalled()
  })
})
