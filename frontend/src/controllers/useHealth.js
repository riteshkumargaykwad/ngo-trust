import { useQuery } from '@tanstack/react-query'
import { fetchHealth } from '../services/healthService'

/** System status for the home page: API + database health, refreshed every 30 s. */
export function useHealth() {
  return useQuery({
    queryKey: ['health'],
    queryFn: fetchHealth,
    refetchInterval: 30000,
  })
}
