import { useQuery } from '@tanstack/react-query'
import { fetchCategories } from '../services/campaignService'

/** Campaign categories (FR-3.7). Rarely change, so cache for 10 minutes. */
export function useCategories() {
  return useQuery({
    queryKey: ['categories'],
    queryFn: fetchCategories,
    staleTime: 10 * 60 * 1000,
  })
}
