import { formatINR } from './format'
// Form validation that mirrors the server's rules (docs/srs/02-functional.md), so users get
// instant feedback. The server still validates everything; its field errors are shown too.

export const PASSWORD_RULES = [
  { id: 'length', label: 'At least 8 characters', test: (p) => [...p].length >= 8 },
  { id: 'upper', label: 'One uppercase letter', test: (p) => /\p{Lu}/u.test(p) },
  { id: 'lower', label: 'One lowercase letter', test: (p) => /\p{Ll}/u.test(p) },
  { id: 'digit', label: 'One digit', test: (p) => /\p{Nd}/u.test(p) },
]

const COMMON_PASSWORDS = new Set([
  'password1', 'password12', 'password123', 'password1234',
  '12345678a', '123456789a', 'qwerty123', 'qwerty1234',
  'welcome1', 'welcome123', 'admin123', 'admin1234',
  'letmein1', 'iloveyou1', 'abc12345', 'trustngo1', 'india123',
])

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export function hasUnsafeText(value) {
  const s = value ?? ''
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i)
    if (c === 60 || c === 62 || (c < 32 && c !== 9)) return true
  }
  return false
}

export function passwordContainsPersonalInfo(password, name = '', email = '') {
  const low = (password ?? '').toLowerCase()
  if (!low) return false
  const local = (email ?? '').trim().split('@')[0]?.toLowerCase() ?? ''
  if ([...local].length >= 3 && low.includes(local)) return true
  for (const part of (name ?? '').toLowerCase().split(/\s+/)) {
    if ([...part].length >= 3 && low.includes(part)) return true
  }
  return false
}

/** Scores a password from 0..4 for the live strength bar. */
export function passwordStrength(password = '') {
  if (!password) return { score: 0, label: '' }
  if (COMMON_PASSWORDS.has(password.trim().toLowerCase())) return { score: 1, label: 'Weak (common password)' }
  const len = [...password].length
  const checks = PASSWORD_RULES.filter((r) => r.test(password)).length
  const hasSymbol = /[^\p{L}\p{N}\s]/u.test(password)
  if (len < 8 || checks < 3) return { score: 1, label: 'Weak' }
  if (checks < 4) return { score: 2, label: 'Fair' }
  if (len >= 12 && hasSymbol) return { score: 4, label: 'Strong' }
  if (len >= 10 || hasSymbol) return { score: 3, label: 'Good' }
  return { score: 2, label: 'Fair' }
}

/** Allows only internal single-slash app paths to prevent open-redirect attacks after login. */
export function safeRedirectPath(candidate, fallback = '/') {
  if (typeof candidate !== 'string') return fallback
  const trimmed = candidate.trim()
  if (!trimmed.startsWith('/') || trimmed.startsWith('//') || trimmed.includes('\\')) return fallback
  if (trimmed === '/login' || trimmed === '/register' || trimmed.startsWith('/login?') || trimmed.startsWith('/register?')) {
    return fallback
  }
  return trimmed
}

export function validateEmail(email) {
  const v = (email ?? '').trim()
  if (!v) return 'Email is required'
  if (v.length > 254 || !EMAIL.test(v)) return 'Enter a valid email address'
  return ''
}

export function validatePassword(password, { name = '', email = '' } = {}) {
  if (!password) return 'Password is required'
  if (new TextEncoder().encode(password).length > 72) return 'Password must be at most 72 characters'
  const failed = PASSWORD_RULES.filter((r) => !r.test(password))
  if (failed.length) return `Password needs: ${failed.map((r) => r.label.toLowerCase()).join(', ')}`
  if (COMMON_PASSWORDS.has(password.trim().toLowerCase())) return 'This password is too common — choose a unique password'
  if (passwordContainsPersonalInfo(password, name, email)) return 'Password must not contain your name or email'
  return ''
}

/** Removes empty entries so callers can test `Object.keys(errors).length === 0`. */
function compact(errors) {
  return Object.fromEntries(Object.entries(errors).filter(([, v]) => v))
}

export function validateLogin({ email, password }) {
  return compact({ email: validateEmail(email), password: password ? '' : 'Password is required' })
}

export function validateRegister({ name, email, password, confirm, role }) {
  const trimmedName = name?.trim() ?? ''
  let nameError = ''
  if (!trimmedName) nameError = 'Name is required'
  else if (trimmedName.length > 100) nameError = 'Name must be at most 100 characters'
  else if (hasUnsafeText(trimmedName)) nameError = 'Name contains invalid characters'

  let confirmError = ''
  if (confirm !== undefined) {
    if (!confirm) confirmError = 'Please confirm your password'
    else if (password && confirm !== password) confirmError = 'Passwords do not match'
  }

  return compact({
    name: nameError,
    email: validateEmail(email),
    password: validatePassword(password, { name: trimmedName, email }),
    confirm: confirmError,
    role: role === 'donor' || role === 'ngo_admin' ? '' : 'Choose how you will use Trust-NGO',
  })
}

export function validateForgot({ email }) {
  return compact({ email: validateEmail(email) })
}

export function validateReset({ password, confirm }) {
  return compact({
    password: validatePassword(password),
    confirm: !confirm ? 'Please confirm your password' : password && confirm !== password ? 'Passwords do not match' : '',
  })
}

export function validateProfile({ name, phone }) {
  return compact({
    name: !name?.trim() ? 'Name is required' : '',
    phone: phone && !/^[0-9+()\-\s]{7,20}$/.test(phone.trim()) ? 'Enter a valid phone number' : '',
  })
}

export function validateNgo({ name, registration_no, website }) {
  let websiteError = ''
  if (website?.trim()) {
    try {
      const u = new URL(website.trim())
      if (u.protocol !== 'http:' && u.protocol !== 'https:') websiteError = 'Use a full web address starting with http:// or https://'
    } catch {
      websiteError = 'Use a full web address starting with http:// or https://'
    }
  }
  return compact({
    name: !name?.trim() ? 'NGO name is required' : '',
    registration_no: !registration_no?.trim() ? 'Registration number is required' : '',
    website: websiteError,
  })
}

const MONEY = /^\d{1,12}(\.\d{1,2})?$/

function validateMoney(value, label) {
  const v = (value ?? '').trim()
  if (!v) return `${label} is required`
  if (!MONEY.test(v)) return `${label} must be an amount like 100000 or 100000.50`
  if (Number(v) <= 0) return `${label} must be greater than zero`
  return ''
}

export function validateCampaignBasics({ title, category_id, description }) {
  return compact({
    title: !title?.trim() ? 'Title is required' : title.trim().length > 120 ? 'Title must be at most 120 characters' : '',
    category_id: category_id ? '' : 'Choose a category',
    description: (description ?? '').trim().length < 10 ? 'Tell the story in at least 10 characters' : '',
  })
}

export function validateCampaignFunding({ target_amount, min_donation, end_date, tiers }, { tiersLocked = false } = {}) {
  const errors = {
    target_amount: validateMoney(target_amount, 'Target'),
    min_donation: min_donation?.trim() ? validateMoney(min_donation, 'Minimum donation') : '',
    end_date: '',
  }
  if (!end_date) errors.end_date = 'End date is required'
  else if (Number.isNaN(Date.parse(end_date))) errors.end_date = 'Enter a valid date'
  if (!errors.target_amount && !errors.min_donation && min_donation?.trim() && Number(min_donation) > Number(target_amount)) {
    errors.min_donation = 'Minimum donation cannot be more than the target'
  }
  if (!tiersLocked) {
    // blank rows are ignored; a row with anything in it must be complete; at least one row is needed
    const used = (tiers ?? []).map((t, i) => ({ t, i })).filter(({ t }) => t.label?.trim() || t.amount?.trim())
    if (used.length === 0) errors.tiers = 'Add at least one donation tier'
    used.forEach(({ t, i }) => {
      if (!t.label?.trim()) errors[`tiers[${i}].label`] = 'Label is required'
      const m = validateMoney(t.amount, 'Amount')
      if (m) errors[`tiers[${i}].amount`] = m
    })
  }
  return compact(errors)
}

export const MAX_UPLOAD_BYTES = 10 * 1024 * 1024
export const DOC_MIME_TYPES = ['application/pdf', 'image/jpeg', 'image/png']
export const IMAGE_MIME_TYPES = ['image/jpeg', 'image/png']

/** Quick client-side check of a chosen file. The server decides from the file's real content. */
export function validateFile(file, allowed = DOC_MIME_TYPES) {
  if (!file) return 'Choose a file'
  if (file.size === 0) return 'That file is empty'
  if (file.size > MAX_UPLOAD_BYTES) return 'That file is larger than 10 MB'
  if (!allowed.includes(file.type)) {
    return allowed === IMAGE_MIME_TYPES ? 'Only JPG and PNG images are accepted' : 'Only PDF, JPG and PNG files are accepted'
  }
  return ''
}

/** Turns an ApiError's per-field details into { field: message } (first message wins). */
export function fieldErrorsFromApi(error) {
  const out = {}
  for (const d of error?.details ?? []) {
    if (d.field && !out[d.field]) out[d.field] = d.message ? `${labelize(d.field)} ${d.message}` : 'is invalid'
  }
  return out
}

function labelize(field) {
  const base = field.replace(/\[\d+\]\./, ' ').replace(/_id$/, '').replace(/_/g, ' ')
  return base.charAt(0).toUpperCase() + base.slice(1)
}

const DONATION_AMOUNT = /^\d{1,7}(\.\d{1,2})?$/

/**
 * Checks a donation amount typed by the donor (FR-4.1): a plain number with up to 2 decimals,
 * at least the campaign's minimum and at most INR 10,00,000. Returns an error message or ''.
 */
export function validateDonationAmount(value, minDonation) {
  const v = String(value ?? '').trim()
  if (!v) return 'Amount is required'
  if (!DONATION_AMOUNT.test(v)) return 'Enter an amount like 500 or 500.00'
  const n = Number(v)
  const min = Number(minDonation)
  if (!(n > 0)) return 'Amount must be greater than zero'
  if (Number.isFinite(min) && n < min) return `The minimum donation is ${formatINR(minDonation)}`
  if (n > 1000000) return `The maximum donation is ${formatINR(1000000)}`
  return ''
}