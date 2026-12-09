import { describe, it, expect } from 'vitest'
import { toApiError, ApiError } from './apiClient'

describe('toApiError', () => {
  it('maps a backend error envelope', () => {
    const e = toApiError({
      response: {
        status: 422,
        data: { error: { code: 'VALIDATION_FAILED', message: 'Please fix.', details: [{ field: 'email', message: 'bad' }] } },
      },
    })
    expect(e).toBeInstanceOf(ApiError)
    expect(e.status).toBe(422)
    expect(e.code).toBe('VALIDATION_FAILED')
    expect(e.message).toBe('Please fix.')
    expect(e.details[0].field).toBe('email')
  })
  it('uses a friendly message when the body is not an envelope', () => {
    const e = toApiError({ response: { status: 502, data: '<html>Bad gateway</html>' } })
    expect(e.code).toBe('UNKNOWN')
    expect(e.message).toMatch(/something went wrong/i)
    expect(e.message).not.toMatch(/html/i)
  })
  it('explains network failures in plain language', () => {
    const e = toApiError(new Error('Network Error'))
    expect(e.code).toBe('NETWORK')
    expect(e.message).toMatch(/could not reach the server/i)
  })
  it('explains timeouts', () => {
    const e = toApiError({ code: 'ECONNABORTED' })
    expect(e.code).toBe('TIMEOUT')
  })
})
