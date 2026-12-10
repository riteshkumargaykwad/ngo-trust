import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { ExternalLink, CheckCircle2, FlaskConical, XCircle } from 'lucide-react'
import Button from '../common/Button'
import Modal from '../common/Modal'
import { useMockPay, useRefreshAfterPayment, useVerifyPayment, openReceipt, saveReceipt } from '../../../controllers/useDonation'
import { useAuth } from '../../../controllers/useAuth'
import { useToast } from '../../../context/ToastContext'
import { openRazorpay, PaymentCancelledError } from '../../../utils/razorpay'
import { formatINR } from '../../../utils/format'

/**
 * The payment step of a donation. It works with both gateways:
 *  - "mock": a clearly labelled test panel (Pay / Simulate failure), no real money;
 *  - "razorpay": opens Razorpay's checkout window.
 * Either way the browser only gets a payment id and signature, and the server decides whether the
 * payment is real by verifying the signature (FR-4.3). Phases: ready, processing, success, failed.
 */
export default function CheckoutDialog({ donation, open, onClose }) {
  const { user } = useAuth()
  const toast = useToast()
  const mockPay = useMockPay()
  const verify = useVerifyPayment()
  const refresh = useRefreshAfterPayment()
  const [phase, setPhase] = useState('ready')
  const [message, setMessage] = useState('')
  const [paid, setPaid] = useState(null)
  const [downloading, setDownloading] = useState('')
  const lastId = useRef(donation?.id)

  // A different donation starts from the beginning.
  useEffect(() => {
    if (donation?.id !== lastId.current) {
      lastId.current = donation?.id
      setPhase('ready')
      setMessage('')
      setPaid(null)
    }
  }, [donation?.id])

  if (!donation) return null
  const checkout = donation.checkout
  const isMock = checkout?.provider === 'mock'
  const amount = formatINR(donation.amount)

  async function confirm({ paymentId, orderId, signature }) {
    const result = await verify.mutateAsync({ donationId: donation.id, orderId, paymentId, signature })
    setPaid(result)
    setPhase('success')
    refresh(donation.campaign?.id)
  }

  function fail(err, fallback) {
    setMessage(err?.message || fallback)
    setPhase('failed')
  }

  async function onMockPay() {
    setPhase('processing')
    try {
      const pay = await mockPay.mutateAsync({ donationId: donation.id, outcome: 'success' })
      await confirm({ paymentId: pay.paymentId, orderId: checkout.orderId, signature: pay.signature })
    } catch (err) {
      fail(err, 'We could not confirm the payment.')
    }
  }

  async function onMockFail() {
    setPhase('processing')
    try {
      await mockPay.mutateAsync({ donationId: donation.id, outcome: 'failed' })
      setMessage('The test payment was declined. Nothing was charged and your donation was not counted.')
      setPhase('failed')
    } catch (err) {
      fail(err, 'Something went wrong. Please try again.')
    }
  }

  async function onRazorpay() {
    setPhase('processing')
    try {
      const r = await openRazorpay({
        checkout,
        name: 'Trust-NGO',
        description: donation.campaign?.title ?? 'Donation',
        prefill: { name: user?.name, email: user?.email },
      })
      await confirm(r)
    } catch (err) {
      if (err instanceof PaymentCancelledError) {
        setMessage(err.message)
        setPhase('failed')
      } else {
        fail(err, 'We could not confirm the payment.')
      }
    }
  }

  async function onReceipt(mode) {
    setDownloading(mode)
    try {
      if (mode === 'open') await openReceipt(paid)
      else await saveReceipt(paid)
    } catch (err) {
      toast.error(err.message || 'We could not open the receipt. Try again from My donations.')
    } finally {
      setDownloading('')
    }
  }

  const busy = phase === 'processing'
  let title = 'Complete your donation'
  if (phase === 'success') title = 'Thank you for your donation!'
  if (phase === 'failed') title = 'Payment not completed'

  let footer
  if (phase === 'success') {
    footer = (
      <>
        <Button variant="secondary" onClick={onClose}>
          Close
        </Button>
        <Link to="/donations" onClick={onClose}>
          <Button variant="secondary">View my donations</Button>
        </Link>
        <Button variant="secondary" loading={downloading === 'open'} disabled={Boolean(downloading)} onClick={() => onReceipt('open')}>
          <ExternalLink className="h-4 w-4" aria-hidden="true" />
          View receipt
        </Button>
        <Button loading={downloading === 'save'} disabled={Boolean(downloading)} onClick={() => onReceipt('save')}>
          Download receipt
        </Button>
      </>
    )
  } else if (phase === 'failed') {
    footer = (
      <>
        <Button variant="secondary" onClick={onClose}>
          Close
        </Button>
        <Button onClick={() => setPhase('ready')}>Try again</Button>
      </>
    )
  } else {
    footer = (
      <Button variant="secondary" onClick={onClose} disabled={busy}>
        Cancel
      </Button>
    )
  }

  return (
    <Modal open={open} onClose={onClose} title={title} footer={footer} dismissible={!busy}>
      {phase === 'success' && paid && (
        <div role="status" className="space-y-3">
          <p className="flex items-center gap-2 text-success">
            <CheckCircle2 className="h-5 w-5" aria-hidden="true" />
            <span className="font-medium">Your payment of {formatINR(paid.amount)} was received.</span>
          </p>
          <dl className="grid grid-cols-2 gap-2 text-sm">
            <dt className="text-neutral-500">Receipt number</dt>
            <dd className="text-right font-medium text-neutral-900 tabular">{paid.receiptNo}</dd>
            <dt className="text-neutral-500">Campaign</dt>
            <dd className="text-right font-medium text-neutral-900">{paid.campaign?.title}</dd>
          </dl>
          <p className="text-sm text-neutral-500">We emailed you the receipt. You can follow how your donation is used from My donations.</p>
        </div>
      )}

      {phase === 'failed' && (
        <div role="alert" className="flex items-start gap-3 rounded border border-danger/30 bg-danger/10 p-4">
          <XCircle className="mt-0.5 h-5 w-5 shrink-0 text-danger" aria-hidden="true" />
          <p className="text-sm text-neutral-900">{message}</p>
        </div>
      )}

      {phase === 'processing' && (
        <p role="status" className="text-sm text-neutral-700">
          Confirming your payment… please do not close this window.
        </p>
      )}

      {phase === 'ready' && (
        <div className="space-y-4">
          <dl className="grid grid-cols-2 gap-2 text-sm">
            <dt className="text-neutral-500">Campaign</dt>
            <dd className="text-right font-medium text-neutral-900">{donation.campaign?.title}</dd>
            <dt className="text-neutral-500">{donation.type === 'recurring' ? 'Monthly gift' : 'Donation'}</dt>
            <dd className="text-right text-lg font-semibold text-neutral-900 tabular">{amount}</dd>
          </dl>
          {isMock ? (
            <div className="space-y-3 rounded border border-warning/30 bg-warning/10 p-4">
              <p className="flex items-center gap-2 text-sm font-medium text-neutral-900">
                <FlaskConical className="h-4 w-4" aria-hidden="true" />
                Test payment: no real money is used
              </p>
              <p className="text-sm text-neutral-700">This build uses a practice payment gateway. Choose what should happen:</p>
              <div className="flex flex-wrap gap-2">
                <Button onClick={onMockPay}>Pay {amount}</Button>
                <Button variant="secondary" onClick={onMockFail}>
                  Simulate a failed payment
                </Button>
              </div>
            </div>
          ) : (
            <Button onClick={onRazorpay} className="w-full">
              Pay {amount} securely
            </Button>
          )}
          <p className="text-xs text-neutral-500">If you close this window, you can finish this donation later from My donations.</p>
        </div>
      )}
    </Modal>
  )
}
