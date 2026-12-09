import client, { uploadFile } from './apiClient'
import { toCategory, toCampaign } from '../models/campaign'

export async function fetchCategories() {
  const { data } = await client.get('/categories')
  return (data.data ?? []).map(toCategory)
}

/** Public campaign search. `params` may contain q, category, status, sort, min_target, max_target, page, limit. */
export async function listCampaigns(params = {}) {
  const clean = Object.fromEntries(Object.entries(params).filter(([, v]) => v !== '' && v != null))
  const { data } = await client.get('/campaigns', { params: clean })
  return { items: data.data.map(toCampaign), meta: data.meta }
}

export async function fetchCampaign(id) {
  const { data } = await client.get(`/campaigns/${id}`)
  return toCampaign(data.data)
}

export async function listMyCampaigns({ page = 1, limit = 50 } = {}) {
  const { data } = await client.get('/me/campaigns', { params: { page, limit } })
  return { items: data.data.map(toCampaign), meta: data.meta }
}

export async function createCampaign(payload) {
  const { data } = await client.post('/campaigns', payload)
  return toCampaign(data.data)
}

export async function updateCampaign(id, payload) {
  const { data } = await client.patch(`/campaigns/${id}`, payload)
  return toCampaign(data.data)
}

export async function publishCampaign(id) {
  const { data } = await client.post(`/campaigns/${id}/publish`)
  return toCampaign(data.data)
}

export async function uploadCover(id, file) {
  return toCampaign(await uploadFile(`/campaigns/${id}/cover`, file))
}
