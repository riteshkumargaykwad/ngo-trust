import { useId, useRef, useState } from 'react'
import clsx from 'clsx'
import { FileUp, X } from 'lucide-react'
import { formatBytes } from '../../../utils/format'
import { validateFile, DOC_MIME_TYPES } from '../../../utils/validators'

/**
 * FileUpload (style guide, section 5): drag and drop plus a button, shows the chosen file's name
 * and size, and states the limits. `onSelect(file)` is called only for a file that passes the
 * quick client-side check; the server still decides from the file's real content.
 */
export default function FileUpload({
  label,
  hint = 'PDF, JPG or PNG, up to 10 MB',
  accept = DOC_MIME_TYPES,
  file,
  onSelect,
  onClear,
  error,
  disabled = false,
}) {
  const id = useId()
  const input = useRef(null)
  const [localError, setLocalError] = useState('')
  const [dragging, setDragging] = useState(false)
  const shown = error || localError

  function choose(f) {
    if (!f) return
    const problem = validateFile(f, accept)
    setLocalError(problem)
    if (!problem) onSelect(f)
  }

  return (
    <div>
      {label && (
        <label htmlFor={id} className="mb-1 block text-sm font-medium text-neutral-900">
          {label}
        </label>
      )}
      <div
        onDragOver={(e) => {
          e.preventDefault()
          if (!disabled) setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(e) => {
          e.preventDefault()
          setDragging(false)
          if (!disabled) choose(e.dataTransfer.files?.[0])
        }}
        className={clsx(
          'flex flex-col items-center gap-2 rounded border border-dashed p-4 text-center',
          dragging ? 'border-primary-600 bg-primary-50' : 'border-neutral-200 bg-white',
          shown && 'border-danger',
        )}
      >
        <FileUp className="h-6 w-6 text-neutral-500" aria-hidden="true" />
        {file ? (
          <div className="flex items-center gap-2 text-sm text-neutral-900">
            <span className="font-medium">{file.name}</span>
            <span className="text-neutral-500">({formatBytes(file.size)})</span>
            {onClear && (
              <button type="button" onClick={onClear} aria-label={`Remove ${file.name}`} className="rounded text-neutral-500 hover:text-neutral-900">
                <X className="h-4 w-4" aria-hidden="true" />
              </button>
            )}
          </div>
        ) : (
          <p className="text-sm text-neutral-700">Drag a file here, or</p>
        )}
        <input
          ref={input}
          id={id}
          type="file"
          accept={accept.join(',')}
          disabled={disabled}
          className="sr-only"
          aria-describedby={`${id}-hint`}
          onChange={(e) => {
            choose(e.target.files?.[0])
            e.target.value = ''
          }}
        />
        <button
          type="button"
          disabled={disabled}
          onClick={() => input.current?.click()}
          className="rounded border border-neutral-200 bg-white px-3 py-1.5 text-sm font-medium text-neutral-900 hover:bg-neutral-50 disabled:opacity-60"
        >
          {file ? 'Choose a different file' : 'Choose a file'}
        </button>
        <p id={`${id}-hint`} className="text-xs text-neutral-500">
          {hint}
        </p>
      </div>
      {shown && (
        <p role="alert" className="mt-1 text-sm text-danger">
          {shown}
        </p>
      )}
    </div>
  )
}
