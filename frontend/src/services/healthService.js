import axios from 'axios'
import { toApiError } from './apiClient'

// /healthz lives outside /api/v1, so it uses a plain axios call (same origin via proxy).
export async function fetchHealth() {
  try {
    const { data } = await axios.get('/healthz', { timeout: 5000 })
    return data
  } catch (error) {
    // A 503 still carries a useful body ("degraded"); show it instead of a vague error.
    if (error?.response?.data?.status) return error.response.data
    throw toApiError(error)
  }
}
