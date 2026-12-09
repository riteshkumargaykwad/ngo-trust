import { describe, expect, it, vi } from 'vitest'
import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { ToastProvider, useToast } from '../../context/ToastContext'
import Modal from './common/Modal'
import FileUpload from './common/FileUpload'
import Pagination, { pageWindow } from './common/Pagination'
import { SelectField, TextArea, TextField } from './common/Field'
import VerifiedBadge from './common/VerifiedBadge'
import CampaignCard from './campaign/CampaignCard'
import { MemoryRouter } from 'react-router-dom'
import { fakeFile, sampleCampaign } from '../../test/render'

describe('Field components', () => {
  it('connect the label, hint and error for assistive tech', () => {
    render(
      <>
        <TextField label="Email" hint="We never share it" required />
        <TextField label="Name" error="Name is required" />
        <TextArea label="Story" error="Too short" />
        <SelectField label="Category" error="Pick one" options={[{ value: 'a', label: 'A' }]} placeholder="Choose" />
      </>,
    )
    const email = screen.getByLabelText(/email/i)
    expect(email).toHaveAccessibleDescription('We never share it')
    expect(email).toBeRequired()
    expect(email).not.toHaveAttribute('aria-invalid')

    const name = screen.getByLabelText('Name')
    expect(name).toHaveAttribute('aria-invalid', 'true')
    expect(name).toHaveAccessibleDescription('Name is required')
    expect(screen.getByLabelText('Story')).toHaveAccessibleDescription('Too short')
    expect(screen.getByLabelText('Category')).toHaveAccessibleDescription('Pick one')
  })

  it('hides the hint when there is an error', () => {
    render(<TextField label="Email" hint="A hint" error="An error" />)
    expect(screen.queryByText('A hint')).not.toBeInTheDocument()
    expect(screen.getByText('An error')).toBeInTheDocument()
  })
})

describe('Modal', () => {
  function Harness({ dismissible = true }) {
    const [open, setOpen] = useState(false)
    return (
      <>
        <button onClick={() => setOpen(true)}>open</button>
        <Modal open={open} onClose={() => setOpen(false)} title="Confirm" dismissible={dismissible} footer={<button>Yes</button>}>
          <input aria-label="inside" />
        </Modal>
      </>
    )
  }

  it('moves focus into the dialog, traps Tab, closes on Esc and restores focus', async () => {
    render(<Harness />)
    const opener = screen.getByText('open')
    await userEvent.click(opener)
    const dialog = screen.getByRole('dialog', { name: 'Confirm' })
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect(dialog).toContainElement(document.activeElement)

    // Tab cycles inside the dialog: close button -> input -> Yes -> close button
    const close = screen.getByRole('button', { name: 'Close dialog' })
    const yes = screen.getByRole('button', { name: 'Yes' })
    yes.focus()
    await userEvent.tab()
    expect(close).toHaveFocus()
    await userEvent.tab({ shift: true })
    expect(yes).toHaveFocus()

    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(opener).toHaveFocus()
  })

  it('closes from the close button and the backdrop', async () => {
    render(<Harness />)
    await userEvent.click(screen.getByText('open'))
    await userEvent.click(screen.getByRole('button', { name: 'Close dialog' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    await userEvent.click(screen.getByText('open'))
    await userEvent.click(document.querySelector('[aria-hidden="true"].absolute'))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('a non-dismissible modal ignores Esc and has no close button', async () => {
    render(<Harness dismissible={false} />)
    await userEvent.click(screen.getByText('open'))
    await userEvent.keyboard('{Escape}')
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Close dialog' })).not.toBeInTheDocument()
  })
})

describe('FileUpload', () => {
  it('accepts a valid file and shows its name and size', async () => {
    const onSelect = vi.fn()
    const { container, rerender } = render(<FileUpload label="Document" onSelect={onSelect} />)
    expect(screen.getByText(/pdf, jpg or png, up to 10 mb/i)).toBeInTheDocument()
    const f = fakeFile('scan.pdf', 'application/pdf', 2048)
    await userEvent.upload(container.querySelector('input'), f)
    expect(onSelect).toHaveBeenCalledWith(f)
    rerender(<FileUpload label="Document" file={f} onSelect={onSelect} onClear={() => {}} />)
    expect(screen.getByText('scan.pdf')).toBeInTheDocument()
    expect(screen.getByText('(2.0 KB)')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Remove scan.pdf' })).toBeInTheDocument()
  })

  it('rejects wrong types and big files without calling onSelect', async () => {
    const onSelect = vi.fn()
    const { container } = render(<FileUpload label="Document" onSelect={onSelect} />)
    const input = container.querySelector('input')
    await userEvent.upload(input, fakeFile('a.exe', 'application/x-msdownload'), { applyAccept: false })
    expect(await screen.findByRole('alert')).toHaveTextContent(/only pdf, jpg and png/i)
    await userEvent.upload(input, fakeFile('big.png', 'image/png', 10 * 1024 * 1024 + 1))
    expect(await screen.findByRole('alert')).toHaveTextContent(/larger than 10 MB/i)
    expect(onSelect).not.toHaveBeenCalled()
  })

  it('handles drag and drop', () => {
    const onSelect = vi.fn()
    render(<FileUpload label="Document" onSelect={onSelect} />)
    const zone = screen.getByText(/drag a file here/i).parentElement
    const f = fakeFile('dropped.png', 'image/png')
    const fire = (name) => {
      const ev = new Event(name, { bubbles: true, cancelable: true })
      ev.dataTransfer = { files: [f] }
      act(() => { zone.dispatchEvent(ev) })
    }
    fire('dragover')
    fire('drop')
    expect(onSelect).toHaveBeenCalledWith(f)
  })

  it('is inert when disabled', () => {
    render(<FileUpload label="Document" onSelect={vi.fn()} disabled />)
    expect(screen.getByRole('button', { name: /choose a file/i })).toBeDisabled()
  })
})

describe('Pagination', () => {
  it('renders nothing for one page', () => {
    const { container } = render(<Pagination page={1} totalPages={1} onPageChange={() => {}} />)
    expect(container).toBeEmptyDOMElement()
  })
  it('windows long ranges with gaps', () => {
    expect(pageWindow(1, 5)).toEqual([1, 2, 'gap', 5])
    expect(pageWindow(5, 9)).toEqual([1, 'gap', 4, 5, 6, 'gap', 9])
    expect(pageWindow(2, 3)).toEqual([1, 2, 3])
  })
  it('previous and next', async () => {
    const onPageChange = vi.fn()
    render(<Pagination page={2} totalPages={3} onPageChange={onPageChange} />)
    await userEvent.click(screen.getByRole('button', { name: 'Next page' }))
    await userEvent.click(screen.getByRole('button', { name: 'Previous page' }))
    expect(onPageChange.mock.calls).toEqual([[3], [1]])
    expect(screen.getByRole('button', { name: 'Page 2' })).toHaveAttribute('aria-current', 'page')
  })
  it('disables next on the last page', () => {
    render(<Pagination page={3} totalPages={3} onPageChange={() => {}} />)
    expect(screen.getByRole('button', { name: 'Next page' })).toBeDisabled()
  })
})

describe('Toast', () => {
  function Fire() {
    const toast = useToast()
    return (
      <>
        <button onClick={() => toast.success('Saved!')}>ok</button>
        <button onClick={() => toast.error('Broke!')}>bad</button>
      </>
    )
  }

  it('announces success politely and errors as alerts, and can be dismissed', async () => {
    render(<ToastProvider><Fire /></ToastProvider>)
    await userEvent.click(screen.getByText('ok'))
    await userEvent.click(screen.getByText('bad'))
    expect(screen.getByRole('status')).toHaveTextContent('Saved!')
    expect(screen.getByRole('alert')).toHaveTextContent('Broke!')
    await userEvent.click(screen.getAllByRole('button', { name: 'Dismiss notification' })[0])
    expect(screen.queryByText('Saved!')).not.toBeInTheDocument()
  })

  it('disappears by itself after 5 seconds', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      render(<ToastProvider><Fire /></ToastProvider>)
      await userEvent.click(screen.getByText('ok'))
      expect(screen.getByText('Saved!')).toBeInTheDocument()
      act(() => { vi.advanceTimersByTime(4900) })
      expect(screen.getByText('Saved!')).toBeInTheDocument()
      act(() => { vi.advanceTimersByTime(200) })
      await waitFor(() => expect(screen.queryByText('Saved!')).not.toBeInTheDocument())
    } finally {
      vi.useRealTimers()
    }
  })

  it('useToast outside the provider is a clear error', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {})
    expect(() => render(<Fire />)).toThrow(/inside <ToastProvider>/)
    spy.mockRestore()
  })
})

describe('CampaignCard and VerifiedBadge', () => {
  const card = (c) => render(<MemoryRouter><CampaignCard campaign={c} /></MemoryRouter>)

  it('the verified badge shows text, not only an icon', () => {
    render(<VerifiedBadge />)
    expect(screen.getByText('Verified')).toBeInTheDocument()
  })
  it('shows the cover image when there is one, a placeholder when not', () => {
    const { container, unmount } = card(sampleCampaign({ coverUrl: '/api/v1/files/covers/a.png' }))
    expect(container.querySelector('img')).toHaveAttribute('src', '/api/v1/files/covers/a.png')
    unmount()
    const second = card(sampleCampaign())
    expect(second.container.querySelector('img')).toBeNull()
  })
  it('labels non-active campaigns with a status chip and "Ended"', () => {
    card(sampleCampaign({ status: 'closed' }))
    expect(screen.getByText('Closed')).toBeInTheDocument()
    expect(screen.getByText('Ended')).toBeInTheDocument()
  })
  it.each([[0, 'Ends today'], [1, '1 day left'], [30, '30 days left']])('days left %i reads "%s"', (days, text) => {
    card(sampleCampaign({ daysLeft: days }))
    expect(screen.getByText(text)).toBeInTheDocument()
  })
  it('an over-funded campaign still shows a full bar', () => {
    card(sampleCampaign({ progressPercent: 150 }))
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '100')
  })
})
