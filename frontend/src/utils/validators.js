import { formatINR } from './format'
// Form validation that mirrors the server's rules (docs/srs/02-functional.md), so users get
// instant feedback. The server still validates everything; its field errors are shown too.

export const PASSWORD_RULES = [
  { id: 'length', label: 'At least 8 characters', test: (p) => [...p].length >= 8 },
  { id: 'upper', label: 'One uppercase letter', test: (p) => /\p{Lu}/u.test(p) },
  { id: 'digit', label: 'One digit', test: (p) => /\p{Nd}/u.test(p) },
]

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export function validateEmail(email) {
  const v = (email ?? '').trim()
  if (!v) return 'Email is required'
  if (!EMAIL.test(v)) return 'Enter a valid email address'
  return ''
}

export function validatePassword(password) {
  if (!password) return 'Password is required'
  const failed = PASSWORD_RULES.filter((r) => !r.test(password))
  return failed.length ? `Password needs: ${failed.map((r) => r.label.toLowerCase()).join(', ')}` : ''
}

/** Removes empty entries so callers can test `Object.keys(errors).length === 0`. */
function compact(errors) {
  return Object.fromEntries(Object.entries(errors).filter(([, v]) => v))
}

export function validateLogin({ email, password }) {
  return compact({ email: validateEmail(email), password: password ? '' : 'Password is required' })
}

export function validateRegister({ name, email, password, role }) {
  return compact({
    name: !name?.trim() ? 'Name is required' : name.trim().length > 100 ? 'Name must be at most 100 characters' : '',
    email: validateEmail(email),
    password: validatePassword(password),
    role: role === 'donor' || role === 'ngo_admin' ? '' : 'Choose how you will use Trust-NGO',
  })
}

export function validateForgot({ email }) {
  return compact({ email: validateEmail(email) })
}

export function validateReset({ password, confirm }) {
  return compact({
    password: validatePassword(password),
    confirm: password && confirm !== password ? 'Passwords do not match' : '',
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