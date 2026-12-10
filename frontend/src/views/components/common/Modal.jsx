import { useEffect, useId, useRef } from 'react'
import { X } from 'lucide-react'

const FOCUSABLE = 'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])'

function focusableIn(root) {
  return [...root.querySelectorAll(FOCUSABLE)].filter((el) => !el.hasAttribute('hidden') && el.getAttribute('aria-hidden') !== 'true')
}

/**
 * Modal (style guide, section 5): focus is trapped inside, Esc closes it, and focus returns to
 * the element that opened it. A destructive action needs its own confirm step inside the modal.
 *
 * The setup effect runs only when the modal opens or closes. `onClose` and `dismissible` are read
 * through refs: if the effect re-ran on every parent render, focus would jump back to the first
 * button each time the user typed a character into a field inside the dialog.
 */
export default function Modal({ open, onClose, title, children, footer, dismissible = true }) {
  const titleId = useId()
  const dialogRef = useRef(null)
  const opener = useRef(null)
  const closeRef = useRef(onClose)
  const dismissRef = useRef(dismissible)

  useEffect(() => {
    closeRef.current = onClose
    dismissRef.current = dismissible
  })

  useEffect(() => {
    if (!open) return undefined
    opener.current = document.activeElement
    const dialog = dialogRef.current
    const first = dialog ? focusableIn(dialog)[0] : null
    ;(first || dialog)?.focus()

    function onKey(e) {
      if (e.key === 'Escape' && dismissRef.current) {
        e.stopPropagation()
        closeRef.current?.()
        return
      }
      if (e.key !== 'Tab' || !dialog) return
      const items = focusableIn(dialog)
      if (items.length === 0) {
        e.preventDefault()
        return
      }
      const firstEl = items[0]
      const lastEl = items[items.length - 1]
      if (e.shiftKey && document.activeElement === firstEl) {
        e.preventDefault()
        lastEl.focus()
      } else if (!e.shiftKey && document.activeElement === lastEl) {
        e.preventDefault()
        firstEl.focus()
      }
    }
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('keydown', onKey)
      if (opener.current && typeof opener.current.focus === 'function') opener.current.focus()
    }
  }, [open])

  if (!open) return null
  return (
    <div className="fixed inset-0 z-40 flex items-center justify-center p-4">
      <div className="absolute inset-0 animate-fade-in bg-neutral-900/50 backdrop-blur-[2px]" aria-hidden="true" onClick={dismissible ? onClose : undefined} />
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        className="relative z-10 w-full max-w-lg animate-scale-in rounded border border-neutral-200 bg-white p-6 shadow-lg"
      >
        <div className="flex items-start justify-between gap-4">
          <h2 id={titleId} className="text-xl">
            {title}
          </h2>
          {dismissible && (
            <button type="button" onClick={onClose} aria-label="Close dialog" className="rounded text-neutral-500 hover:text-neutral-900">
              <X className="h-5 w-5" aria-hidden="true" />
            </button>
          )}
        </div>
        <div className="mt-4">{children}</div>
        {footer && <div className="mt-6 flex flex-wrap justify-end gap-3">{footer}</div>}
      </div>
    </div>
  )
}
