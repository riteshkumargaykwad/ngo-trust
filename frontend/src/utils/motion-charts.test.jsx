import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import CampaignBar from '../views/components/charts/CampaignBar'
import DonationsLine, { compactINR } from '../views/components/charts/DonationsLine'
import UtilizationDonut from '../views/components/charts/UtilizationDonut'
import Button from '../views/components/common/Button'
import CountUp from '../views/components/common/CountUp'
import Reveal from '../views/components/common/Reveal'
import { activityActor, activityLabel, timeAgo } from './activity'

describe('compactINR', () => {
  it.each([[0, '₹0'], [999, '₹999'], [1500, '₹1.5 K'], [100000, '₹1 L'], [250000, '₹2.5 L'], [12500000, '₹1.3 Cr'], [10000000, '₹1 Cr']])('%s -> %s', (n, out) => expect(compactINR(n)).toBe(out))
})

describe('DonationsLine', () => {
  const data = [
    { day: '2026-05-01', amount: 0, count: 0 },
    { day: '2026-05-02', amount: 1500, count: 2 },
    { day: '2026-05-03', amount: 500, count: 1 },
  ]

  it('has a text summary for screen readers', () => {
    render(<DonationsLine data={data} label="Donations per day" />)
    expect(screen.getByRole('img', { name: 'Donations per day: ₹2,000.00 in total over 3 days, highest ₹1,500.00' })).toBeInTheDocument()
    expect(screen.getByText('Peak ₹1.5 K')).toBeInTheDocument()
  })

  it('shows an empty message when there is no money in the period', () => {
    render(<DonationsLine data={data.map((d) => ({ ...d, amount: 0 }))} emptyText="Nothing yet." />)
    expect(screen.getByRole('img', { name: /nothing yet/i })).toBeInTheDocument()
  })

  it('shows the exact value of the point under the pointer', () => {
    const { container } = render(<DonationsLine data={data} />)
    const svg = container.querySelector('svg')
    svg.getBoundingClientRect = () => ({ left: 0, width: 600, top: 0, height: 190, right: 600, bottom: 190 })
    fireEvent.mouseMove(svg, { clientX: 300 })
    const tip = screen.getByRole('status')
    expect(tip).toHaveTextContent('₹1,500.00')
    expect(tip).toHaveTextContent('02 May 2026 · 2 donations')
    fireEvent.mouseLeave(svg)
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('labels months on a monthly series', () => {
    render(<DonationsLine unit="month" data={[{ day: '2026-01-01', amount: 100, count: 1 }, { day: '2026-02-01', amount: 200, count: 1 }]} />)
    expect(screen.getByText('Jan 26')).toBeInTheDocument()
    expect(screen.getByText('Feb 26')).toBeInTheDocument()
  })
})

describe('CampaignBar', () => {
  it('draws one bar per item, links names and shows the amounts', () => {
    render(
      <MemoryRouter>
        <CampaignBar items={[{ id: 'a', name: 'Alpha', amount: 1000, href: '/campaigns/a' }, { id: 'b', name: 'Beta', amount: 250 }]} />
      </MemoryRouter>,
    )
    expect(screen.getByRole('link', { name: 'Alpha' })).toHaveAttribute('href', '/campaigns/a')
    expect(screen.getByText('Beta')).toBeInTheDocument()
    expect(screen.getByText('₹1,000.00')).toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(2)
  })
  it('shows the empty text', () => {
    render(<CampaignBar items={[]} emptyText="Nothing raised." />)
    expect(screen.getByText('Nothing raised.')).toBeInTheDocument()
  })
})

describe('UtilizationDonut', () => {
  it('shows a legend with every group and ignores empty groups', () => {
    render(<UtilizationDonut title="Donated" segments={[{ label: 'Eye-care', value: 3000 }, { label: 'Education', value: 1000 }, { label: 'Zero', value: 0 }]} />)
    expect(screen.getByRole('img', { name: 'Donated: ₹4,000.00 across 2 groups' })).toBeInTheDocument()
    const legend = screen.getByRole('list')
    expect(within(legend).getAllByRole('listitem')).toHaveLength(2)
    expect(within(legend).getByText('₹3,000.00')).toBeInTheDocument()
  })
  it('counts plain numbers when money is off', () => {
    render(<UtilizationDonut money={false} title="Campaigns" segments={[{ label: 'Active', value: 3 }, { label: 'Draft', value: 1 }]} />)
    expect(screen.getByRole('img', { name: 'Campaigns: 4 across 2 groups' })).toBeInTheDocument()
  })
  it('shows the empty text when everything is zero', () => {
    render(<UtilizationDonut segments={[{ label: 'A', value: 0 }]} emptyText="No data." />)
    expect(screen.getByText('No data.')).toBeInTheDocument()
  })
})

describe('motion helpers', () => {
  it('CountUp shows the final number at once in tests and keeps an accessible label', () => {
    render(<CountUp value={1250000} format="inr" />)
    expect(screen.getByLabelText('₹12,50,000.00')).toHaveTextContent('₹12,50,000.00')
    render(<CountUp value={1234} />)
    expect(screen.getByLabelText('1,234')).toBeInTheDocument()
    render(<CountUp value={5} format={(x) => `${Math.round(x)} items`} />)
    expect(screen.getByLabelText('5 items')).toBeInTheDocument()
  })

  it('Reveal is visible straight away without IntersectionObserver or with motion off', () => {
    render(<Reveal delay={120}>content</Reveal>)
    const el = screen.getByText('content')
    expect(el).toHaveClass('reveal', 'is-visible')
    expect(el.style.getPropertyValue('--reveal-delay')).toBe('120ms')
  })

  describe('with motion switched on', () => {
    let trigger
    beforeEach(() => {
      globalThis.__FORCE_MOTION__ = true
      globalThis.IntersectionObserver = class {
        constructor(cb) {
          trigger = () => cb([{ isIntersecting: true }])
        }
        observe() {}
        disconnect() {}
      }
    })
    afterEach(() => {
      delete globalThis.__FORCE_MOTION__
      delete globalThis.IntersectionObserver
      vi.restoreAllMocks()
    })

    it('Reveal stays hidden until the element scrolls into view', () => {
      render(<Reveal>late</Reveal>)
      expect(screen.getByText('late')).not.toHaveClass('is-visible')
      act(() => trigger())
      expect(screen.getByText('late')).toHaveClass('is-visible')
    })

    it('CountUp starts at 0, then counts up to the value once visible', async () => {
      vi.spyOn(globalThis, 'requestAnimationFrame').mockImplementation((cb) => setTimeout(() => cb(performance.now() + 5000), 0))
      render(<CountUp value={2500} />)
      expect(screen.getByLabelText('2,500')).toHaveTextContent('0')
      act(() => trigger())
      await waitFor(() => expect(screen.getByLabelText('2,500')).toHaveTextContent('2,500'))
    })

    it('does nothing fancy when the visitor prefers reduced motion', () => {
      vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: true })
      render(<Reveal>calm</Reveal>)
      expect(screen.getByText('calm')).toHaveClass('is-visible')
      render(<CountUp value={77} />)
      expect(screen.getByLabelText('77')).toHaveTextContent('77')
    })
  })
})
describe('Button variants for dark backgrounds', () => {
  it('light and glass set their own text color, so text is never white on white', () => {
    render(
      <>
        <Button variant="light">Light</Button>
        <Button variant="glass">Glass</Button>
      </>,
    )
    expect(screen.getByRole('button', { name: 'Light' })).toHaveClass('bg-white', 'text-primary-700')
    expect(screen.getByRole('button', { name: 'Light' })).not.toHaveClass('text-white')
    expect(screen.getByRole('button', { name: 'Glass' })).toHaveClass('text-white', 'bg-white/10')
    expect(screen.getByRole('button', { name: 'Glass' })).not.toHaveClass('bg-white')
  })
})

describe('activity helpers', () => {
  it('gives known actions plain labels and tidies unknown ones', () => {
    expect(activityLabel('donation.refund')).toBe('Donation refunded')
    expect(activityLabel('milestone.verify')).toBe('Milestone verify')
    expect(activityLabel(undefined)).toBe('')
  })
  it('names the actor', () => {
    expect(activityActor('donor')).toBe('by a donor')
    expect(activityActor('ngo_admin')).toBe('by an NGO admin')
    expect(activityActor(null)).toBe('by the system')
  })
  it('says how long ago', () => {
    const now = Date.parse('2026-05-10T12:00:00Z')
    expect(timeAgo('2026-05-10T11:59:50Z', now)).toBe('just now')
    expect(timeAgo('2026-05-10T11:30:00Z', now)).toBe('30 min ago')
    expect(timeAgo('2026-05-10T09:00:00Z', now)).toBe('3 h ago')
    expect(timeAgo('2026-05-09T09:00:00Z', now)).toBe('1 day ago')
    expect(timeAgo('2026-05-01T09:00:00Z', now)).toBe('9 days ago')
    expect(timeAgo('2026-01-01T09:00:00Z', now)).toBe('01 Jan 2026')
    expect(timeAgo('nonsense', now)).toBe('')
  })
})
