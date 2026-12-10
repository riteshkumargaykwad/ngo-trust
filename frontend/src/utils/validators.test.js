import { describe, expect, it } from 'vitest'
import {
  PASSWORD_RULES, fieldErrorsFromApi, passwordContainsPersonalInfo, passwordStrength, safeRedirectPath,
  validateCampaignBasics, validateCampaignFunding, validateEmail, validateFile, validateLogin,
  validateNgo, validatePassword, validateProfile, validateRegister, validateReset, MAX_UPLOAD_BYTES, IMAGE_MIME_TYPES,
} from './validators'
import { daysLeftLabel, formatBytes } from './format'

describe('password rules (FR-1.1)', () => {
  it('accepts a strong password', () => {
    expect(validatePassword('Passw0rd')).toBe('')
    expect(validatePassword('Ünïcode9Pass')).toBe('')
  })
  it.each([
    ['short1A', 'at least 8 characters'],
    ['alllowercase1', 'one uppercase letter'],
    ['ALLUPPERCASE1', 'one lowercase letter'],
    ['NoDigitsHere', 'one digit'],
  ])('%s fails: %s', (pw, text) => {
    expect(validatePassword(pw)).toContain(text)
  })
  it('lists every missing rule together', () => {
    expect(validatePassword('abc')).toMatch(/8 characters.*uppercase.*digit/)
    expect(validatePassword('')).toBe('Password is required')
  })
  it('blocks common passwords and passwords containing personal info', () => {
    expect(validatePassword('Password123')).toMatch(/too common/i)
    expect(validatePassword('Asha99Pass', { name: 'Asha Patil', email: 'donor@example.org' })).toMatch(/name or email/i)
    expect(passwordContainsPersonalInfo('MyDonor99', 'Rohan', 'donor@example.org')).toBe(true)
    expect(passwordStrength('Strong-Pass99').score).toBe(4)
  })
  it('exposes the rules for the live checklist', () => {
    expect(PASSWORD_RULES.map((r) => r.id)).toEqual(['length', 'upper', 'lower', 'digit'])
  })
})

describe('login and register validation', () => {
  it('validates email shape', () => {
    expect(validateEmail('a@b.co')).toBe('')
    for (const bad of ['', 'plain', 'a@b', '@b.co', 'a b@c.de']) expect(validateEmail(bad)).not.toBe('')
  })
  it('sanitizes post-login redirect paths against open redirects', () => {
    expect(safeRedirectPath('/donations', '/donor')).toBe('/donations')
    expect(safeRedirectPath('//evil.example/steal', '/donor')).toBe('/donor')
    expect(safeRedirectPath('https://evil.example', '/donor')).toBe('/donor')
    expect(safeRedirectPath('/login', '/donor')).toBe('/donor')
  })
  it('login needs email and password', () => {
    expect(Object.keys(validateLogin({ email: '', password: '' }))).toEqual(['email', 'password'])
    expect(validateLogin({ email: 'a@b.co', password: 'x' })).toEqual({})
  })
  it('register checks every field including HTML in names and password confirmation', () => {
    expect(Object.keys(validateRegister({ name: ' ', email: 'x', password: 'abc', confirm: '', role: 'admin' })).sort()).toEqual(['confirm', 'email', 'name', 'password', 'role'])
    expect(validateRegister({ name: '<script>', email: 'a@b.co', password: 'Passw0rd', confirm: 'Passw0rd', role: 'donor' }).name).toMatch(/invalid characters/)
    expect(validateRegister({ name: 'Asha', email: 'a@b.co', password: 'Passw0rd', confirm: 'Mismatch1', role: 'donor' }).confirm).toMatch(/do not match/)
    expect(validateRegister({ name: 'Asha', email: 'a@b.co', password: 'Passw0rd', confirm: 'Passw0rd', role: 'ngo_admin' })).toEqual({})
  })
  it('reset needs matching passwords', () => {
    expect(validateReset({ password: 'Passw0rd', confirm: 'Passw0rd1' }).confirm).toMatch(/do not match/)
    expect(validateReset({ password: 'Passw0rd', confirm: 'Passw0rd' })).toEqual({})
  })
  it('profile validates name and phone', () => {
    expect(validateProfile({ name: '', phone: '' }).name).toBeTruthy()
    expect(validateProfile({ name: 'A', phone: 'call me' }).phone).toBeTruthy()
    expect(validateProfile({ name: 'A', phone: '+91 98765 43210' })).toEqual({})
  })
})

describe('NGO and campaign validation', () => {
  it('NGO needs a name and registration number; website must be http(s)', () => {
    expect(Object.keys(validateNgo({ name: '', registration_no: '', website: '' }))).toEqual(['name', 'registration_no'])
    expect(validateNgo({ name: 'A', registration_no: 'R', website: 'ftp://x.org' }).website).toBeTruthy()
    expect(validateNgo({ name: 'A', registration_no: 'R', website: 'not a url' }).website).toBeTruthy()
    expect(validateNgo({ name: 'A', registration_no: 'R', website: 'https://x.org' })).toEqual({})
  })
  it('campaign basics', () => {
    expect(Object.keys(validateCampaignBasics({ title: '', category_id: '', description: 'short' })).sort()).toEqual(['category_id', 'description', 'title'])
    expect(validateCampaignBasics({ title: 'T', category_id: 'c', description: 'A long enough story.' })).toEqual({})
  })
  it('campaign funding checks money, dates and tiers', () => {
    const ok = { target_amount: '100000', min_donation: '', end_date: '2030-01-01', tiers: [{ label: 'A', amount: '500' }] }
    expect(validateCampaignFunding(ok)).toEqual({})
    expect(validateCampaignFunding({ ...ok, target_amount: '0' }).target_amount).toMatch(/greater than zero/)
    expect(validateCampaignFunding({ ...ok, target_amount: '10.123' }).target_amount).toMatch(/amount like/)
    expect(validateCampaignFunding({ ...ok, target_amount: '' }).target_amount).toMatch(/required/)
    expect(validateCampaignFunding({ ...ok, min_donation: '200000' }).min_donation).toMatch(/more than the target/)
    expect(validateCampaignFunding({ ...ok, end_date: '' }).end_date).toMatch(/required/)
    const t = validateCampaignFunding({ ...ok, tiers: [{ label: '', amount: '0' }, { label: 'B', amount: 'x' }] })
    expect(Object.keys(t).sort()).toEqual(['tiers[0].amount', 'tiers[0].label', 'tiers[1].amount'])
    expect(validateCampaignFunding({ ...ok, tiers: [{ label: '', amount: '' }] }).tiers).toBe('Add at least one donation tier')
    expect(validateCampaignFunding({ ...ok, tiers: [{ label: 'A', amount: '5' }, { label: '', amount: '' }] })).toEqual({}) // blank extra rows are ignored
    expect(validateCampaignFunding({ ...ok, tiers: [{ label: '', amount: '' }] }, { tiersLocked: true })).toEqual({})
  })
})

describe('file checks (NFR-S4)', () => {
  const file = (type, size) => ({ type, size })
  it('accepts PDF, JPG and PNG up to 10 MB', () => {
    for (const t of ['application/pdf', 'image/jpeg', 'image/png']) expect(validateFile(file(t, 1000))).toBe('')
    expect(validateFile(file('application/pdf', MAX_UPLOAD_BYTES))).toBe('')
  })
  it('rejects other types, empty and oversized files', () => {
    expect(validateFile(file('application/x-msdownload', 10))).toMatch(/Only PDF, JPG and PNG/)
    expect(validateFile(file('text/html', 10))).toBeTruthy()
    expect(validateFile(file('application/pdf', MAX_UPLOAD_BYTES + 1))).toMatch(/larger than 10 MB/)
    expect(validateFile(file('application/pdf', 0))).toMatch(/empty/)
    expect(validateFile(null)).toBeTruthy()
  })
  it('covers must be images', () => {
    expect(validateFile(file('application/pdf', 10), IMAGE_MIME_TYPES)).toMatch(/JPG and PNG images/)
    expect(validateFile(file('image/png', 10), IMAGE_MIME_TYPES)).toBe('')
  })
})

describe('server error mapping', () => {
  it('turns API field details into form errors (first message wins)', () => {
    const err = { details: [{ field: 'email', message: 'must be a valid email address' }, { field: 'email', message: 'second' }, { field: 'tiers[0].label', message: 'is required' }] }
    expect(fieldErrorsFromApi(err)).toEqual({ email: 'Email must be a valid email address', 'tiers[0].label': 'Tiers label is required' })
  })
  it('handles missing details', () => {
    expect(fieldErrorsFromApi({})).toEqual({})
    expect(fieldErrorsFromApi(null)).toEqual({})
  })
})

describe('display helpers added in Phase 3', () => {
  it('daysLeftLabel', () => {
    expect(daysLeftLabel(12)).toBe('12 days left')
    expect(daysLeftLabel(1)).toBe('1 day left')
    expect(daysLeftLabel(0)).toBe('Ends today')
    expect(daysLeftLabel(5, 'closed')).toBe('Ended')
  })
  it('formatBytes', () => {
    expect(formatBytes(512)).toBe('512 B')
    expect(formatBytes(1536)).toBe('1.5 KB')
    expect(formatBytes(5 * 1024 * 1024)).toBe('5.0 MB')
    expect(formatBytes(-1)).toBe('—')
  })
})
