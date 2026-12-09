import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as ngoService from '../services/ngoService'

/** The NGO review queue for platform admins, by status and page. */
export function useAdminNgos(status, page) {
  return useQuery({
    queryKey: ['admin-ngos', status, page],
    queryFn: () => ngoService.fetchAdminNgos({ status, page }),
    placeholderData: keepPreviousData,
  })
}

function useReviewMutation(fn) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: fn,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['admin-ngos'] }),
  })
}

export const useApproveNgo = () => useReviewMutation((id) => ngoService.approveNgo(id))
export const useRejectNgo = () => useReviewMutation(({ id, reason }) => ngoService.rejectNgo(id, reason))
