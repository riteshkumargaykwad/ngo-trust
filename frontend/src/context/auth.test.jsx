import { beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { AuthProvider } from './AuthContext'
import { useAuth } from '../controllers/useAuth'
import { tokenStore } from '../services/tokenStore'
import * as authService from '../services/authService'

vi.mock('../services/authService')

const user = { id: 'u1', name: 'Asha', email: 'a@b.co', phone: '', role: 'donor' }

function Probe() {
  const a = useAuth()
  return (
    <div>
      <p data-testid="status">{a.status}</p>
      <p data-testid="name">{a.user?.name ?? 'nobody'}</p>
      <p data-testid="isdonor">{String(a.hasRole('donor'))}</p>
      <p data-testid="isadmin">{String(a.hasRole('platform_admin'))}</p>
      <button onClick={() => a.login('a@b.co', 'Passw0rd')}>login</button>
      <button onClick={() => a.register({ name: 'N', email: 'n@b.co', password: 'Passw0rd', role: 'ngo_admin' })}>register</button>
      <button onClick={a.logout}>logout</button>
      <button onClick={() => a.updateProfile({ name: 'Renamed', phone: '' })}>save</button>
    </div>
  )
}

const mount = () => render(<AuthProvider><Probe /></AuthProvider>)

beforeEach(() => {
  vi.resetAllMocks()
  tokenStore.onAuthLost(null)
})

describe('AuthProvider', () => {
  it('is "loading" while a stored session is restored, then authenticated', async () => {
    let resolve
    authService.restoreSession.mockReturnValue(new Promise((r) => { resolve = r }))
    mount()
    expect(screen.getByTestId('status')).toHaveTextContent('loading')
    await act(async () => resolve(user))
    expect(screen.getByTestId('status')).toHaveTextContent('authenticated')
    expect(screen.getByTestId('name')).toHaveTextContent('Asha')
    expect(screen.getByTestId('isdonor')).toHaveTextContent('true')
    expect(screen.getByTestId('isadmin')).toHaveTextContent('false')
  })

  it('is anonymous when there is no stored session', async () => {
    authService.restoreSession.mockResolvedValue(null)
    mount()
    await waitFor(() => expect(screen.getByTestId('status')).toHaveTextContent('anonymous'))
    expect(screen.getByTestId('name')).toHaveTextContent('nobody')
    expect(screen.getByTestId('isdonor')).toHaveTextContent('false')
  })

  it('login, register and profile updates replace the user', async () => {
    authService.restoreSession.mockResolvedValue(null)
    authService.login.mockResolvedValue(user)
    authService.register.mockResolvedValue({ ...user, name: 'New NGO', role: 'ngo_admin' })
    authService.updateMe.mockResolvedValue({ ...user, name: 'Renamed' })
    mount()
    await waitFor(() => expect(screen.getByTestId('status')).toHaveTextContent('anonymous'))

    await userEvent.click(screen.getByText('login'))
    await waitFor(() => expect(screen.getByTestId('name')).toHaveTextContent('Asha'))
    expect(authService.login).toHaveBeenCalledWith('a@b.co', 'Passw0rd')

    await userEvent.click(screen.getByText('save'))
    await waitFor(() => expect(screen.getByTestId('name')).toHaveTextContent('Renamed'))

    await userEvent.click(screen.getByText('register'))
    await waitFor(() => expect(screen.getByTestId('name')).toHaveTextContent('New NGO'))
    expect(screen.getByTestId('isdonor')).toHaveTextContent('false')
  })

  it('logout signs the user out', async () => {
    authService.restoreSession.mockResolvedValue(user)
    authService.logout.mockResolvedValue(undefined)
    mount()
    await waitFor(() => expect(screen.getByTestId('status')).toHaveTextContent('authenticated'))
    await userEvent.click(screen.getByText('logout'))
    await waitFor(() => expect(screen.getByTestId('status')).toHaveTextContent('anonymous'))
    expect(authService.logout).toHaveBeenCalled()
  })

  it('signs the user out when the session can no longer be refreshed', async () => {
    authService.restoreSession.mockResolvedValue(user)
    mount()
    await waitFor(() => expect(screen.getByTestId('status')).toHaveTextContent('authenticated'))
    act(() => tokenStore.notifyAuthLost())
    expect(screen.getByTestId('status')).toHaveTextContent('anonymous')
  })

  it('useAuth outside the provider is a clear error', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {})
    expect(() => render(<Probe />)).toThrow(/inside <AuthProvider>/)
    spy.mockRestore()
  })
})
