import { useQuery, useMutation, useQueryClient, keepPreviousData } from '@tanstack/react-query'
import * as campaignService from '../services/campaignService'

/** Campaign categories (FR-3.7). Rarely change, so cache for 10 minutes. */
export function useCategories() {
  return useQuery({
    queryKey: ['categories'],
    queryFn: campaignService.fetchCategories,
    staleTime: 10 * 60 * 1000,
  })
}

/** Public campaign search (FR-3.4). The previous page stays visible while the next one loads. */
export function useCampaignSearch(params) {
  return useQuery({
    queryKey: ['campaigns', params],
    queryFn: () => campaignService.listCampaigns(params),
    placeholderData: keepPreviousData,
  })
}

/** One campaign (public; drafts only for their owner). */
export function useCampaignDetail(id) {
  return useQuery({
    queryKey: ['campaign', id],
    queryFn: () => campaignService.fetchCampaign(id),
    enabled: Boolean(id),
    retry: false,
  })
}

/** All campaigns of the signed-in NGO admin's NGO, drafts included. */
export function useMyCampaigns() {
  return useQuery({ queryKey: ['my-campaigns'], queryFn: () => campaignService.listMyCampaigns() })
}

function useCampaignMutation(fn) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: fn,
    onSuccess: (campaign) => {
      qc.invalidateQueries({ queryKey: ['campaigns'] })
      qc.invalidateQueries({ queryKey: ['my-campaigns'] })
      if (campaign?.id) qc.setQueryData(['campaign', campaign.id], campaign)
    },
  })
}

export const useCreateCampaign = () => useCampaignMutation((payload) => campaignService.createCampaign(payload))
export const useUpdateCampaign = () => useCampaignMutation(({ id, payload }) => campaignService.updateCampaign(id, payload))
export const usePublishCampaign = () => useCampaignMutation((id) => campaignService.publishCampaign(id))
export const useUploadCover = () => useCampaignMutation(({ id, file }) => campaignService.uploadCover(id, file))
