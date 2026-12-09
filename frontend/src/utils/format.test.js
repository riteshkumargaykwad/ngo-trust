import { describe, it, expect } from 'vitest'
import { formatINR, formatDate, percent } from './format'
import { statusLabel, statusTone, STATUS_TONES, CHIP_TONES } from '../models/constants'

describe('formatINR', () => {
  it('formats in Indian grouping with the rupee sign', () => {
    expect(formatINR('125000')).toBe('₹1,25,000.00')
    expect(formatINR(1250.5)).toBe('₹1,250.50')
    expect(formatINR('0')).toBe('₹0.00')
  })
  it('shows an em dash for missing or invalid values', () => {
    expect(formatINR(null)).toBe('—')
    expect(formatINR(undefined)).toBe('—')
    expect(formatINR('abc')).toBe('—')
  })
})

describe('formatDate', () => {
  it('formats as DD MMM YYYY (UTC)', () => {
    expect(formatDate('2026-03-05T10:00:00Z')).toBe('05 Mar 2026')
    expect(formatDate('2026-12-31')).toBe('31 Dec 2026')
  })
  it('handles empty and invalid input', () => {
    expect(formatDate('')).toBe('—')
    expect(formatDate('nonsense')).toBe('—')
  })
})

describe('percent', () => {
  it('computes and clamps', () => {
    expect(percent(50, 200)).toBe(25)
    expect(percent(300, 200)).toBe(100)
    expect(percent(-5, 200)).toBe(0)
  })
  it('is 0 when the whole is zero or inputs are bad', () => {
    expect(percent(5, 0)).toBe(0)
    expect(percent('x', 10)).toBe(0)
  })
})

describe('status constants (style guide section 2)', () => {
  it('maps every state to a valid tone', () => {
    for (const values of Object.values(STATUS_TONES)) {
      for (const tone of Object.values(values)) expect(CHIP_TONES).toContain(tone)
    }
  })
  it('matches the style guide examples', () => {
    expect(statusTone('ngo', 'pending')).toBe('warning')
    expect(statusTone('ngo', 'verified')).toBe('success')
    expect(statusTone('milestone', 'rejected')).toBe('danger')
    expect(statusTone('allocation', 'released')).toBe('success')
    expect(statusTone('score', 'New NGO')).toBe('neutral')
  })
  it('falls back to neutral for unknown values', () => {
    expect(statusTone('ngo', 'weird')).toBe('neutral')
    expect(statusTone('unknown', 'x')).toBe('neutral')
  })
  it('creates readable labels', () => {
    expect(statusLabel('in_progress')).toBe('In progress')
    expect(statusLabel('verified')).toBe('Verified')
    expect(statusLabel('')).toBe('')
  })
})
