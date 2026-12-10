import clsx from 'clsx'

/** Card: white surface, radius 8, shadow-sm, 16 or 24 px padding (style guide, section 5). */
export default function Card({ as: Tag = 'div', padding = 'md', interactive = false, className, children, ...rest }) {
  return (
    <Tag
      className={clsx(
        'rounded border border-neutral-200 bg-white shadow-sm',
        padding === 'lg' ? 'p-6' : 'p-4',
        interactive && 'lift',
        className,
      )}
      {...rest}
    >
      {children}
    </Tag>
  )
}
