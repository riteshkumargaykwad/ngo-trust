import client from './apiClient'
import { toCategory } from '../models/campaign'

export async function fetchCategories() {
  const { data } = await client.get('/categories')
  return (data.data ?? []).map(toCategory)
}
