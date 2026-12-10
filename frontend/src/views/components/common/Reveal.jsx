import clsx from 'clsx'
import { useInView } from '../../../controllers/useMotion'

/** Fades and lifts its children into place when they scroll into view. `delay` is in ms. */
export default function Reveal({ as: Tag = 'div', delay = 0, className, children, ...rest }) {
  const [ref, visible] = useInView()
  return (
    <Tag ref={ref} className={clsx('reveal min-w-0', visible && 'is-visible', className)} style={{ '--reveal-delay': `${delay}ms` }} {...rest}>
      {children}
    </Tag>
  )
}
