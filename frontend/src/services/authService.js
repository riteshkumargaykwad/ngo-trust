import client from './apiClient'
import { tokenStore } from './tokenStore'
import { refreshSession } from './sessionService'
import { toUser } from '../models/user'

function storeSession(data) {
  tokenStore.set({ access: data.access_token, refresh: data.refresh_token })
  return toUser(data.user)
}

export async function register({ name, email, password, role, website_url }) {
  const body = { name, email, password, role }
  if (website_url) body.website_url = website_url
  const { data } = await client.post('/auth/register', body)
  return storeSession(data.data)
}

export async function login(email, password) {
  const { data } = await client.post('/auth/login', { email, password })
  return storeSession(data.data)
}

/** Ends the session. The tokens are always cleared locally, even if the server cannot be reached. */
export async function logout() {
  const refresh = tokenStore.getRefresh()
  try {
    if (refresh && tokenStore.getAccess()) await client.post('/auth/logout', { refresh_token: refresh })
  } catch {
    /* the server session will expire on its own */
  } finally {
    tokenStore.clear()
  }
}

/** On page load: turn a stored refresh token back into a signed-in user, or return null. */
export async function restoreSession() {
  if (!tokenStore.getRefresh()) return null
  try {
    await refreshSession()
    return await fetchMe()
  } catch {
    tokenStore.clear()
    return null
  }
}

export async function fetchMe() {
  const { data } = await client.get('/me')
  return toUser(data.data)
}

export async function updateMe({ name, phone }) {
  const { data } = await client.patch('/me', { name, phone })
  return toUser(data.data)
}

export async function forgotPassword(email) {
  await client.post('/auth/forgot-password', { email })
}

export async function resetPassword(token, newPassword) {
  await client.post('/auth/reset-password', { token, new_password: newPassword })
}
