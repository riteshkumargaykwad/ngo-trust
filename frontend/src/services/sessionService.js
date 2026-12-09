import axios from 'axios'
import { tokenStore } from './tokenStore'

export const API_BASE = import.meta.env.VITE_API_URL || '/api/v1'

let inflight = null

/**
 * Exchanges the stored refresh token for a new token pair. Calls share one request
 * ("single flight"): if several requests get a 401 at the same moment, only one refresh
 * is sent. A second refresh with the already-used token would look like token theft to the
 * server and end the session.
 * Uses plain axios (no interceptors) so a failed refresh cannot trigger another refresh.
 */
export function refreshSession() {
  if (inflight) return inflight
  const refresh = tokenStore.getRefresh()
  if (!refresh) return Promise.reject(new Error('no refresh token'))
  inflight = axios
    .post(`${API_BASE}/auth/refresh`, { refresh_token: refresh }, { timeout: 15000 })
    .then(({ data }) => {
      const s = data.data
      tokenStore.set({ access: s.access_token, refresh: s.refresh_token })
      return s
    })
    .finally(() => {
      inflight = null
    })
  return inflight
}
