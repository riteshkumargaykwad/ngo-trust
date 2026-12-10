import client from './apiClient'
import { toCampaign } from '../models/campaign'
import { toDonation, toSubscription } from '../models/donation'

const num = (v) => Number(v) || 0

function toSeries(rows = []) {
  return rows.map((r) => ({ day: r.day, amount: num(r.amount), count: num(r.count) }))
}

function toTotals(rows = []) {
  return rows.map((r) => ({ id: r.id, name: r.name, amount: num(r.amount), count: num(r.count) }))
}

/** Public numbers for the home page (no sign-in). */
export async function fetchPublicStats() {
  const { data } = await client.get('/stats')
  const s = data.data
  return { verifiedNgos: num(s.verified_ngos), activeCampaigns: num(s.active_campaigns), donors: num(s.donors), donations: num(s.donations), totalRaised: num(s.total_raised) }
}

export async function fetchDonorDashboard() {
  const { data } = await client.get('/me/dashboard')
  const d = data.data
  return {
    stats: {
      totalDonated: num(d.stats.total_donated),
      donationCount: num(d.stats.donation_count),
      campaignsSupported: num(d.stats.campaigns_supported),
      activeMonthlyGifts: num(d.stats.active_monthly_gifts),
      monthlyCommitment: num(d.stats.monthly_commitment),
    },
    byCategory: toTotals(d.by_category),
    monthly: toSeries(d.monthly),
    recent: (d.recent ?? []).map(toDonation),
    subscriptions: (d.subscriptions ?? []).map(toSubscription),
  }
}

export async function fetchNgoDashboard() {
  const { data } = await client.get('/me/ngo/dashboard')
  const d = data.data
  return {
    ngo: d.ngo,
    stats: {
      campaignsDraft: num(d.stats.campaigns_draft),
      campaignsActive: num(d.stats.campaigns_active),
      campaignsCompleted: num(d.stats.campaigns_completed),
      campaignsClosed: num(d.stats.campaigns_closed),
      totalRaised: num(d.stats.total_raised),
      totalTarget: num(d.stats.total_target),
      donationCount: num(d.stats.donation_count),
      donorCount: num(d.stats.donor_count),
      raised30d: num(d.stats.raised_30d),
    },
    daily: toSeries(d.daily),
    campaigns: toTotals(d.campaigns),
    recent: (d.recent ?? []).map((r) => ({ id: r.id, donorName: r.donor_name, campaignId: r.campaign_id, campaignTitle: r.campaign_title, amount: num(r.amount), paidAt: r.paid_at })),
  }
}

export async function fetchAdminDashboard() {
  const { data } = await client.get('/admin/dashboard')
  const d = data.data
  const s = d.stats
  return {
    stats: {
      donors: num(s.donors),
      ngoAdmins: num(s.ngo_admins),
      ngosPending: num(s.ngos_pending),
      ngosVerified: num(s.ngos_verified),
      ngosRejected: num(s.ngos_rejected),
      campaignsDraft: num(s.campaigns_draft),
      campaignsActive: num(s.campaigns_active),
      campaignsCompleted: num(s.campaigns_completed),
      campaignsClosed: num(s.campaigns_closed),
      totalRaised: num(s.total_raised),
      totalRefunded: num(s.total_refunded),
      donationCount: num(s.donation_count),
      donationCount30d: num(s.donation_count_30d),
      donated30d: num(s.donated_30d),
      activeMonthlyGifts: num(s.active_monthly_gifts),
    },
    daily: toSeries(d.daily),
    topCampaigns: toTotals(d.top_campaigns),
    categories: toTotals(d.categories),
    pendingNgos: (d.pending_ngos ?? []).map((n) => ({ id: n.id, name: n.name, city: n.city, owner: n.owner, createdAt: n.created_at })),
    pendingTotal: num(d.pending_total),
    recentDonations: (d.recent_donations ?? []).map(toAdminDonation),
    activity: (d.activity ?? []).map((a) => ({ id: a.id, action: a.action, entityType: a.entity_type, entityId: a.entity_id, actorRole: a.actor_role, createdAt: a.created_at })),
  }
}

export function toAdminDonation(raw) {
  return { ...toDonation(raw), donor: raw.donor ? { name: raw.donor.name, email: raw.donor.email } : null }
}

export async function listAdminDonations({ status = '', page = 1, limit = 10 } = {}) {
  const params = { page, limit }
  if (status) params.status = status
  const { data } = await client.get('/admin/donations', { params })
  return { items: data.data.map(toAdminDonation), meta: data.meta }
}

export async function listAdminCampaigns({ status = '', q = '', page = 1, limit = 10 } = {}) {
  const params = { page, limit }
  if (status) params.status = status
  if (q) params.q = q
  const { data } = await client.get('/admin/campaigns', { params })
  return { items: data.data.map(toCampaign), meta: data.meta }
}

export async function refundDonation(id, reason) {
  const { data } = await client.post(`/admin/donations/${id}/refund`, { reason })
  return toAdminDonation(data.data)
}
