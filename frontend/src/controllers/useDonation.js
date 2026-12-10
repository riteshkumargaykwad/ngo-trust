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

// Keep object URLs alive for 5 minutes so browser "Open / Save" bars and antivirus scans
// never hit a revoked blob: URL before the file is written or opened.
const RECEIPT_URL_TTL_MS = 5 * 60 * 1000

function pdfBlobUrl(raw) {
  const pdfBlob = raw?.type === 'application/pdf' ? raw : new Blob([raw], { type: 'application/pdf' })
  const url = URL.createObjectURL(pdfBlob)
  setTimeout(() => URL.revokeObjectURL(url), RECEIPT_URL_TTL_MS)
  return url
}

function triggerFileSave(url, filename) {
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.rel = 'noopener'
  a.style.display = 'none'
  document.body.appendChild(a)
  a.click()
  setTimeout(() => a.remove(), 1000)
}

/** Downloads a receipt PDF and hands it to the browser as a file save. */
export async function saveReceipt(donation) {
  const blob = await donationService.downloadReceipt(donation.id)
  const url = pdfBlobUrl(blob)
  triggerFileSave(url, `receipt-${donation.receiptNo ?? donation.id}.pdf`)
}

/** Opens a receipt PDF directly in a new browser tab (falls back to download if popups are blocked). */
export async function openReceipt(donation) {
  const blob = await donationService.downloadReceipt(donation.id)
  const url = pdfBlobUrl(blob)
  const win = typeof window !== 'undefined' ? window.open(url, '_blank', 'noopener') : null
  if (!win) {
    triggerFileSave(url, `receipt-${donation.receiptNo ?? donation.id}.pdf`)
  }
}
