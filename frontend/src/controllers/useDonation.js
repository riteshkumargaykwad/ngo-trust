import { useMutation, useQuery, useQueryClient, keepPreviousData } from '@tanstack/react-query'
import * as donationService from '../services/donationService'
import * as paymentService from '../services/paymentService'

/** After money moves, every number derived from it must be refetched (AC4.11). */
export function useRefreshAfterPayment() {
  const qc = useQueryClient()
  return (campaignId) => {
    if (campaignId) qc.invalidateQueries({ queryKey: ['campaign', campaignId] })
    qc.invalidateQueries({ queryKey: ['campaigns'] })
    qc.invalidateQueries({ queryKey: ['my-donations'] })
    qc.invalidateQueries({ queryKey: ['donation'] })
  }
}

export function useCreateDonation() {
  return useMutation({ mutationFn: ({ campaignId, ...input }) => donationService.createDonation(campaignId, input) })
}

export function useSubscribe() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ campaignId, ...input }) => donationService.subscribe(campaignId, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['subscriptions'] }),
  })
}

export function useDonation(id) {
  return useQuery({
    queryKey: ['donation', id],
    queryFn: () => donationService.fetchDonation(id),
    enabled: Boolean(id),
    retry: false,
  })
}

export function useMyDonations(page) {
  return useQuery({
    queryKey: ['my-donations', page],
    queryFn: () => donationService.listMyDonations({ page }),
    placeholderData: keepPreviousData,
  })
}

export function useSubscriptions() {
  return useQuery({ queryKey: ['subscriptions'], queryFn: donationService.listSubscriptions })
}

export function useCancelSubscription() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id) => donationService.cancelSubscription(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['subscriptions'] }),
  })
}

export function useVerifyPayment() {
  return useMutation({ mutationFn: (payload) => paymentService.verifyPayment(payload) })
}

export function useMockPay() {
  return useMutation({ mutationFn: ({ donationId, outcome }) => paymentService.mockPay(donationId, outcome) })
}

/** Downloads a receipt PDF and hands it to the browser as a file save. */
export async function saveReceipt(donation) {
  const blob = await donationService.downloadReceipt(donation.id)
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `receipt-${donation.receiptNo ?? donation.id}.pdf`
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
