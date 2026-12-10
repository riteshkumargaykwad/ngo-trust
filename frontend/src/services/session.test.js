import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import axios, { AxiosError } from 'axios'
import client, { ApiError } from './apiClient'
import { tokenStore } from './tokenStore'

const originalClientAdapter = client.defaults.adapter
const originalAxiosAdapter = axios.defaults.adapter

/** Build the response (or rejection) an HTTP adapter would produce for a status code. */
function respond(config, status, data = {}) {
  const response = { status, statusText: '', headers: {}, config, data }
  if (status >= 200 && status < 300) return Promise.resolve(response)
  return Promise.reject(new AxiosError(`HTTP ${status}`, 'ERR_BAD_RESPONSE', config, null, response))
}

const ok = (access, refresh) => ({ data: { access_token: access, refresh_token: refresh } })

beforeEach(() => {
  localStorage.clear()
  tokenStore.clear()
  tokenStore.onAuthLost(null)
})

afterEach(() => {
  client.defaults.adapter = originalClientAdapter
  axios.defaults.adapter = originalAxiosAdapter
})

describe('token store', () => {
  it('keeps the access token in memory only and the refresh token in localStorage', () => {
    tokenStore.set({ access: 'A1', refresh: 'R1' })
    expect(tokenStore.getAccess()).toBe('A1')
    expect(tokenStore.getRefresh()).toBe('R1')
    expect(localStorage.getItem('trustngo.refresh')).toBe('R1')
    expect(JSON.stringify({ ...localStorage })).not.toContain('A1')
  })
  it('clear() removes both', () => {
    tokenStore.set({ access: 'A1', refresh: 'R1' })
    tokenStore.clear()
    expect(tokenStore.getAccess()).toBeNull()
    expect(tokenStore.getRefresh()).toBeNull()
  })
  it('stores the refresh token in sessionStorage when shared-device mode is chosen', () => {
    tokenStore.setPersistent(false)
    tokenStore.set({ access: 'A1', refresh: 'R-SESSION' })
    expect(localStorage.getItem('trustngo.refresh')).toBeNull()
    expect(sessionStorage.getItem('trustngo.refresh')).toBe('R-SESSION')
    expect(tokenStore.getRefresh()).toBe('R-SESSION')
  })
})

describe('api client: attaching the token', () => {
  it('sends the access token as a bearer header', async () => {
    tokenStore.set({ access: 'A1', refresh: 'R1' })
    let seen
    client.defaults.adapter = (config) => {
      seen = config.headers.Authorization
      return respond(config, 200, { data: {} })
    }
    await client.get('/me')
    expect(seen).toBe('Bearer A1')
  })
  it('sends no header when signed out', async () => {
    let seen = 'untouched'
    client.defaults.adapter = (config) => {
      seen = config.headers.Authorization
      return respond(config, 200, { data: {} })
    }
    await client.get('/categories')
    expect(seen).toBeUndefined()
  })
})

describe('api client: refreshing an expired session (AC3.3)', () => {
  it('on a 401 it refreshes once, stores the new tokens and retries the request', async () => {
    tokenStore.set({ access: 'OLD', refresh: 'R1' })
    const calls = []
    client.defaults.adapter = (config) => {
      calls.push(`${config.method} ${config.url} ${config.headers.Authorization}`)
      return config.headers.Authorization === 'Bearer NEW' ? respond(config, 200, { data: { ok: true } }) : respond(config, 401, { error: { code: 'UNAUTHENTICATED', message: 'expired' } })
    }
    const refreshCalls = []
    axios.defaults.adapter = (config) => {
      refreshCalls.push(JSON.parse(config.data))
      return respond(config, 200, { data: { access_token: 'NEW', refresh_token: 'R2' } })
    }

    const { data } = await client.get('/me')
    expect(data.data.ok).toBe(true)
    expect(calls).toEqual(['get /me Bearer OLD', 'get /me Bearer NEW'])
    expect(refreshCalls).toEqual([{ refresh_token: 'R1' }])
    expect(tokenStore.getAccess()).toBe('NEW')
    expect(tokenStore.getRefresh()).toBe('R2')
  })

  it('several requests that fail together share ONE refresh (a second refresh would look like theft)', async () => {
    tokenStore.set({ access: 'OLD', refresh: 'R1' })
    client.defaults.adapter = (config) =>
      config.headers.Authorization === 'Bearer NEW' ? respond(config, 200, { data: {} }) : respond(config, 401, { error: { code: 'UNAUTHENTICATED', message: 'expired' } })
    const refresh = vi.fn((config) => respond(config, 200, ok('NEW', 'R2')))
    axios.defaults.adapter = (config) => new Promise((resolve) => setTimeout(() => resolve(refresh(config)), 20))

    await Promise.all([client.get('/me'), client.get('/me/ngo'), client.get('/me/campaigns')])
    expect(refresh).toHaveBeenCalledTimes(1)
  })

  it('signs the user out when the refresh fails', async () => {
    tokenStore.set({ access: 'OLD', refresh: 'R1' })
    const lost = vi.fn()
    tokenStore.onAuthLost(lost)
    client.defaults.adapter = (config) => respond(config, 401, { error: { code: 'UNAUTHENTICATED', message: 'expired' } })
    axios.defaults.adapter = (config) => respond(config, 401, { error: { code: 'UNAUTHENTICATED', message: 'revoked' } })

    await expect(client.get('/me')).rejects.toMatchObject({ status: 401 })
    expect(lost).toHaveBeenCalledTimes(1)
    expect(tokenStore.getRefresh()).toBeNull()
    expect(tokenStore.getAccess()).toBeNull()
  })

  it('never retries twice for one request', async () => {
    tokenStore.set({ access: 'OLD', refresh: 'R1' })
    let attempts = 0
    client.defaults.adapter = (config) => {
      attempts += 1
      return respond(config, 401, { error: { code: 'UNAUTHENTICATED', message: 'still no' } })
    }
    axios.defaults.adapter = (config) => respond(config, 200, ok('NEW', 'R2'))
    await expect(client.get('/me')).rejects.toBeInstanceOf(ApiError)
    expect(attempts).toBe(2) // the original call and exactly one retry
  })

  it('does not refresh for /auth/* calls: a wrong password is a 401 too', async () => {
    tokenStore.set({ access: 'OLD', refresh: 'R1' })
    const refresh = vi.fn()
    axios.defaults.adapter = (config) => { refresh(); return respond(config, 200, ok('X', 'Y')) }
    client.defaults.adapter = (config) => respond(config, 401, { error: { code: 'UNAUTHENTICATED', message: 'Email or password is incorrect.' } })

    await expect(client.post('/auth/login', {})).rejects.toMatchObject({ status: 401, message: 'Email or password is incorrect.' })
    expect(refresh).not.toHaveBeenCalled()
    expect(tokenStore.getRefresh()).toBe('R1')
  })

  it('does not try to refresh without a refresh token', async () => {
    const refresh = vi.fn()
    axios.defaults.adapter = (config) => { refresh(); return respond(config, 200, ok('X', 'Y')) }
    client.defaults.adapter = (config) => respond(config, 401, { error: { code: 'UNAUTHENTICATED', message: 'Please log in' } })
    await expect(client.get('/me')).rejects.toMatchObject({ status: 401 })
    expect(refresh).not.toHaveBeenCalled()
  })

  it('passes other errors through untouched', async () => {
    tokenStore.set({ access: 'A', refresh: 'R' })
    const refresh = vi.fn()
    axios.defaults.adapter = (config) => { refresh(); return respond(config, 200, ok('X', 'Y')) }
    client.defaults.adapter = (config) => respond(config, 403, { error: { code: 'FORBIDDEN', message: 'No.' } })
    await expect(client.get('/admin/ngos')).rejects.toMatchObject({ status: 403, code: 'FORBIDDEN' })
    expect(refresh).not.toHaveBeenCalled()
  })
})
