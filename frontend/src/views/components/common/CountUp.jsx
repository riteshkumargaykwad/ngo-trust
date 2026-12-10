import { useCountUp, useInView } from '../../../controllers/useMotion'
import { formatINR } from '../../../utils/format'

/**
 * A number that counts up when it scrolls into view. `format` is "inr" (₹ with Indian grouping),
 * "int" (plain whole number) or a function. The final value is always in the DOM text of the
 * wrapper's aria-label, so screen readers never hear the intermediate numbers.
 */
export default function CountUp({ value, format = 'int', className }) {
  const [ref, visible] = useInView()
  const n = Number(value)
  const shown = useCountUp(n, { start: visible })
  const fmt = (x) => {
    if (typeof format === 'function') return format(x)
    if (format === 'inr') return formatINR(x)
    return Math.round(x).toLocaleString('en-IN')
  }
  return (
    <span ref={ref} className={className} aria-label={fmt(n)}>
      <span aria-hidden="true">{fmt(shown)}</span>
    </span>
  )
}
