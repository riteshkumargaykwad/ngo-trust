import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import Button from './common/Button'
import StatusChip from './common/StatusChip'
import ErrorMessage from './common/ErrorMessage'
import EmptyState from './common/EmptyState'
import ProgressBar from './campaign/ProgressBar'

describe('Button', () => {
  it('calls onClick', async () => {
    const onClick = vi.fn()
    render(<Button onClick={onClick}>Donate</Button>)
    await userEvent.click(screen.getByRole('button', { name: 'Donate' }))
    expect(onClick).toHaveBeenCalledTimes(1)
  })
  it('is disabled and busy while loading, so it cannot be clicked twice', async () => {
    const onClick = vi.fn()
    render(<Button loading onClick={onClick}>Saving</Button>)
    const btn = screen.getByRole('button', { name: /saving/i })
    expect(btn).toBeDisabled()
    expect(btn).toHaveAttribute('aria-busy', 'true')
    await userEvent.click(btn)
    expect(onClick).not.toHaveBeenCalled()
  })
  it('defaults to type=button so it never submits a form by accident', () => {
    render(<Button>Go</Button>)
    expect(screen.getByRole('button')).toHaveAttribute('type', 'button')
  })
})

describe('StatusChip', () => {
  it('shows a text label and the tone from the style guide', () => {
    render(<StatusChip entity="milestone" value="in_progress" />)
    const chip = screen.getByText('In progress')
    expect(chip).toHaveAttribute('data-tone', 'info')
  })
  it.each([
    ['ngo', 'verified', 'success'],
    ['ngo', 'rejected', 'danger'],
    ['donation', 'initiated', 'warning'],
    ['campaign', 'draft', 'neutral'],
  ])('%s %s uses %s', (entity, value, tone) => {
    render(<StatusChip entity={entity} value={value} />)
    expect(screen.getByText(/./)).toHaveAttribute('data-tone', tone)
  })
})

describe('ErrorMessage', () => {
  it('is announced as an alert and offers retry', async () => {
    const retry = vi.fn()
    render(<ErrorMessage message="Could not load." onRetry={retry} />)
    expect(screen.getByRole('alert')).toHaveTextContent('Could not load.')
    await userEvent.click(screen.getByRole('button', { name: /try again/i }))
    expect(retry).toHaveBeenCalled()
  })
  it('uses a friendly default message', () => {
    render(<ErrorMessage />)
    expect(screen.getByRole('alert')).toHaveTextContent(/something went wrong/i)
  })
})

describe('EmptyState', () => {
  it('renders title and description', () => {
    render(<EmptyState title="Nothing here" description="Come back later" />)
    expect(screen.getByText('Nothing here')).toBeInTheDocument()
    expect(screen.getByText('Come back later')).toBeInTheDocument()
  })
})

describe('ProgressBar', () => {
  it('exposes its value to assistive tech', () => {
    render(<ProgressBar value={25} max={100} label="Campaign progress" />)
    const bar = screen.getByRole('progressbar', { name: 'Campaign progress' })
    expect(bar).toHaveAttribute('aria-valuenow', '25')
    expect(screen.getByText('25%')).toBeInTheDocument()
  })
  it('clamps above 100', () => {
    render(<ProgressBar value={500} max={100} />)
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '100')
  })
})
