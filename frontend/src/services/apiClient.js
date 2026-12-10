import axios from 'axios'
import { API_BASE, refreshSession } from './sessionService'
import { tokenStore } from './tokenStore'

/**
 * Error thrown for every failed API call. It carries the backend error code,
 * a message that is safe to show to users, and per-field details for forms.
 */
export class ApiError extends Error {
  constructor({ status, code, message, details = [] }) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }
}

const client = axios.create({
  baseURL: API_BASE,
  timeout: 15000,
  headers: { Accept: 'application/json' },
})

function extractErrorBody(data) {
  if (!data) return null
  if (typeof data === 'object' && !(data instanceof ArrayBuffer) && !(typeof Blob !== 'undefined' && data instanceof Blob)) {
    return data.error || null
  }
  if (data instanceof ArrayBuffer) {
    try {
      return JSON.parse(new TextDecoder().decode(data))?.error || null
    } catch {
      return null
    }
  }
  return null
}

/** Turns any axios failure into an ApiError with a plain-language message. */
export function toApiError(error) {
  if (error?.response) {
    const body = extractErrorBody(error.response.data)
    return new ApiError({
      status: error.response.status,
      code: body?.code || 'UNKNOWN',
      message: body?.message || 'Something went wrong. Please try again.',
      details: body?.details || [],
    })
  }
  if (error?.code === 'ECONNABORTED') {
    return new ApiError({ status: 0, code: 'TIMEOUT', message: 'The server took too long to respond. Please try again.' })
  }
  return new ApiError({
    status: 0,
    code: 'NETWORK',
    message: 'We could not reach the server. Check your connection and try again.',
  })
}

// Attach the access token to every request.
client.interceptors.request.use((config) => {
  const token = tokenStore.getAccess()
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

// On a 401 (expired access token), refresh once and retry the request. If the session cannot
// be refreshed the user is signed out. Calls to /auth/* are never retried: a wrong password
// is a 401 too, and must not trigger a refresh.
client.interceptors.response.use(
  (response) => response,
  async (error) => {
    const original = error.config
    const isAuthCall = original?.url?.startsWith('/auth/')
    if (error.response?.status === 401 && original && !original._retried && !isAuthCall && tokenStore.getRefresh()) {
      original._retried = true
      try {
        const session = await refreshSession()
        original.headers.Authorization = `Bearer ${session.access_token}`
        return client(original)
      } catch {
        tokenStore.clear()
        tokenStore.notifyAuthLost()
      }
    }
    throw toApiError(error)
  },
)

/** Uploads one file (multipart). `fields` are extra form values such as doc_type. */
export async function uploadFile(url, file, fields = {}) {
  const form = new FormData()
  Object.entries(fields).forEach(([k, v]) => form.append(k, v))
  form.append('file', file)
  const { data } = await client.post(url, form)
  return data.data
}

export default client
