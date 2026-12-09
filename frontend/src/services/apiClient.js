import axios from 'axios'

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
  baseURL: import.meta.env.VITE_API_URL || '/api/v1',
  timeout: 15000,
  headers: { Accept: 'application/json' },
})

/** Turns any axios failure into an ApiError with a plain-language message. */
export function toApiError(error) {
  if (error?.response) {
    const body = error.response.data?.error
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

client.interceptors.response.use(
  (response) => response,
  (error) => Promise.reject(toApiError(error)),
)

export default client
