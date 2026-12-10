import { useEffect, useRef, useState } from 'react'

/** True when the visitor asked their system for less motion. */
export function prefersReducedMotion() {
  return typeof window !== 'undefined' && typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/** Animations are skipped in tests (unless a test forces them on) so assertions see the final text at once. */
export function motionEnabled() {
  return import.meta.env?.MODE !== 'test' || globalThis.__FORCE_MOTION__ === true
}

/**
 * Tells when an element has scrolled into view (once). Without IntersectionObserver (old
 * browsers, tests) or with reduced motion it reports "visible" immediately.
 */
export function useInView({ threshold = 0, rootMargin = '0px 0px -8% 0px' } = {}) {
  const ref = useRef(null)
  const unsupported = typeof IntersectionObserver === 'undefined' || !motionEnabled() || prefersReducedMotion()
  const [visible, setVisible] = useState(unsupported)

  useEffect(() => {
    if (unsupported || visible) return undefined
    const el = ref.current
    if (!el) return undefined
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setVisible(true)
          io.disconnect()
        }
      },
      { threshold, rootMargin },
    )
    io.observe(el)
    return () => io.disconnect()
  }, [unsupported, visible, threshold, rootMargin])

  return [ref, visible]
}

/** Counts from 0 up to `target` once `start` is true (ease-out). Returns the value to show. */
export function useCountUp(target, { start = true, duration = 1100 } = {}) {
  const goal = Number.isFinite(Number(target)) ? Number(target) : 0
  const skip = !motionEnabled() || prefersReducedMotion()
  const [value, setValue] = useState(skip ? goal : 0)

  useEffect(() => {
    if (skip) {
      setValue(goal)
      return undefined
    }
    if (!start) return undefined
    let raf
    const t0 = performance.now()
    const tick = (now) => {
      const p = Math.min(1, (now - t0) / duration)
      const eased = 1 - Math.pow(1 - p, 3)
      setValue(goal * eased)
      if (p < 1) raf = requestAnimationFrame(tick)
    }
    raf = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(raf)
  }, [goal, start, duration, skip])

  return value
}
