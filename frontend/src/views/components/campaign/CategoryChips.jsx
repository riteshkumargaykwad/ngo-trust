import { Baby, Eye, GraduationCap, HeartPulse, LayoutGrid, LifeBuoy, PawPrint, TreePine, Utensils } from 'lucide-react'
import clsx from 'clsx'

const ICONS = {
  healthcare: HeartPulse,
  education: GraduationCap,
  'animal-welfare': PawPrint,
  'eye-care': Eye,
  'child-welfare': Baby,
  'food-hunger': Utensils,
  environment: TreePine,
  'disaster-relief': LifeBuoy,
}

/** Quick category filter shown above the campaign grid. It sets the same `category` filter as the select. */
export default function CategoryChips({ categories, value, onChange }) {
  const chip =
    'inline-flex shrink-0 items-center gap-2 rounded-full border px-3.5 py-1.5 text-sm font-medium transition-all duration-200 hover:-translate-y-0.5 hover:shadow-sm'
  return (
    <div role="group" aria-label="Browse by category" className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 md:mx-0 md:flex-wrap md:px-0">
      <button type="button" aria-pressed={!value} onClick={() => onChange('')} className={clsx(chip, !value ? 'border-primary-600 bg-primary-600 text-white' : 'border-neutral-200 bg-white text-neutral-700')}>
        <LayoutGrid className="h-4 w-4" aria-hidden="true" />
        All
      </button>
      {categories.map((c) => {
        const Icon = ICONS[c.slug] ?? LayoutGrid
        const active = value === c.slug
        return (
          <button key={c.id} type="button" aria-pressed={active} onClick={() => onChange(active ? '' : c.slug)} className={clsx(chip, active ? 'border-primary-600 bg-primary-600 text-white' : 'border-neutral-200 bg-white text-neutral-700')}>
            <Icon className="h-4 w-4" aria-hidden="true" />
            {c.name}
          </button>
        )
      })}
    </div>
  )
}
