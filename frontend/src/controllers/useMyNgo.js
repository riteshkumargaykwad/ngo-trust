import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import * as ngoService from '../services/ngoService'

/** The signed-in NGO admin's NGO; data is null until one is registered. */
export function useMyNgo(enabled = true) {
  return useQuery({ queryKey: ['my-ngo'], queryFn: ngoService.fetchMyNgo, enabled, retry: false })
}

export function useCreateNgo() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload) => ngoService.createNgo(payload),
    onSuccess: (ngo) => qc.setQueryData(['my-ngo'], ngo),
  })
}

export function useUpdateNgo() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }) => ngoService.updateNgo(id, payload),
    onSuccess: (ngo) => qc.setQueryData(['my-ngo'], ngo),
  })
}

export function useUploadDocument() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ ngoId, file, docType }) => ngoService.uploadNgoDocument(ngoId, file, docType),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['my-ngo'] }),
  })
}
