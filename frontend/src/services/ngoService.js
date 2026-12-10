import client, { uploadFile } from './apiClient'
import { toNgo, toDocument } from '../models/ngo'

/** The signed-in NGO admin's NGO, or null when none is registered yet. */
export async function fetchMyNgo() {
  try {
    const { data } = await client.get('/me/ngo')
    return toNgo(data.data)
  } catch (e) {
    if (e.status === 404) return null
    throw e
  }
}

export async function createNgo(payload) {
  const { data } = await client.post('/ngos', payload)
  return toNgo(data.data)
}

export async function updateNgo(id, payload) {
  const { data } = await client.patch(`/ngos/${id}`, payload)
  return toNgo(data.data)
}

export async function uploadNgoDocument(ngoId, file, docType) {
  return toDocument(await uploadFile(`/ngos/${ngoId}/documents`, file, { doc_type: docType }))
}

/** Admin review queue. Returns { items, meta }. */
export async function fetchAdminNgos({ status = 'pending', page = 1, limit = 20 } = {}) {
  const { data } = await client.get('/admin/ngos', { params: { status, page, limit } })
  return { items: data.data.map(toNgo), meta: data.meta }
}

export async function approveNgo(id) {
  const { data } = await client.post(`/admin/ngos/${id}/approve`)
  return toNgo(data.data)
}

export async function rejectNgo(id, reason) {
  const { data } = await client.post(`/admin/ngos/${id}/reject`, { reason })
  return toNgo(data.data)
}

/**
 * Downloads a private document with the user's token and returns an object URL that can be
 * opened in a new tab. (A plain link would not carry the Authorization header.)
 */
export async function fetchDocumentObjectUrl(downloadUrl) {
  const path = downloadUrl.replace(/^\/api\/v1/, '')
  const { data } = await client.get(path, { responseType: 'blob' })
  const url = URL.createObjectURL(data)
  setTimeout(() => URL.revokeObjectURL(url), 5 * 60 * 1000)
  return url
}
