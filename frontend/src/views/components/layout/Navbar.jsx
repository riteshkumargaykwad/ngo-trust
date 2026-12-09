import { Link, NavLink } from 'react-router-dom'
import { HeartHandshake } from 'lucide-react'
import clsx from 'clsx'

const NAV = [
  { to: '/', label: 'Home', end: true },
  { to: '/design', label: 'Design system' },
]

/** Top navigation shared by all public pages. Login/user menu is added in Phase 3. */
export default function Navbar() {
  return (
    <header className="border-b border-neutral-200 bg-white">
      <div className="mx-auto flex h-16 max-w-[1200px] items-center justify-between px-4 md:px-6">
        <Link to="/" className="flex items-center gap-2 text-neutral-900 hover:text-neutral-900">
          <HeartHandshake className="h-6 w-6 text-primary-600" aria-hidden="true" />
          <span className="text-lg font-semibold">Trust-NGO</span>
        </Link>
        <nav aria-label="Main">
          <ul className="flex items-center gap-1">
            {NAV.map((item) => (
              <li key={item.to}>
                <NavLink
                  to={item.to}
                  end={item.end}
                  className={({ isActive }) =>
                    clsx(
                      'rounded px-3 py-2 text-sm font-medium',
                      isActive ? 'bg-primary-50 text-primary-700' : 'text-neutral-700 hover:bg-neutral-50',
                    )
                  }
                >
                  {item.label}
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>
      </div>
    </header>
  )
}
