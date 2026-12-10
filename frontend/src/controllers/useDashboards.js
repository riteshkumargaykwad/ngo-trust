import { useMutation, useQuery, useQueryClient, keepPreviousData } from '@tanstack/react-query'
import * as dashboardService from '../services/dashboardService'

/** Home page numbers. They are decoration, so a failure must never break the page. */
export function usePublicStats() {
  return useQuery({ queryKey: ['public-stats'], queryFn: dashboardService.fetchPublicStats, staleTime: 60 * 1000, retry: false })
}

export const useDonorDashboard = () => useQuery({ queryKey: ['dashboard', 'donor'], queryFn: dashboardService.fetchDonorDashboard })

export const useNgoDashboard = (enabled = true) =>
  useQuery({ queryKey: ['dashboard', 'ngo'], queryFn: dashboardService.fetchNgoDashboard, enabled, retry: false })

export const useAdminDashboard = () => useQuery({ queryKey: ['dashboard', 'admin'], queryFn: dashboardService.fetchAdminDashboard })

export function useAdminDonations(params) {
  return useQuery({
    queryKey: ['admin-donations', params],
    queryFn: () => dashboardService.listAdminDonations(params),
    placeholderData: keepPreviousData,
  })
}

export function useAdminCampaigns(params) {
  return useQuery({
    queryKey: ['admin-campaigns', params],
    queryFn: () => dashboardService.listAdminCampaigns(params),
    placeholderData: keepPreviousData,
  })
}

export function useRefundDonation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, reason }) => dashboardService.refundDonation(id, reason),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin-donations'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
      qc.invalidateQueries({ queryKey: ['campaigns'] })
      qc.invalidateQueries({ queryKey: ['campaign'] })
    },
  })
}
