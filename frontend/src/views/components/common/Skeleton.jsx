import clsx from 'clsx'

/** Skeleton placeholder shown while content loads. Pass width/height classes via className. */
export default function Skeleton({ className }) {
  return <div aria-hidden="true" className={clsx('animate-pulse rounded bg-neutral-200', className)} />
}
