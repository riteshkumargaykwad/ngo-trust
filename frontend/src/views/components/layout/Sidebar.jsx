import { NavLink } from 'react-router-dom'
import clsx from 'clsx'
import { LayoutDashboard, FilePlus2, Building2, HandHeart, Megaphone, ShieldCheck, UserCircle2, WalletCards } from 'lucide-react'
import { useAuth } from '../../../controllers/useAuth'
import { ROLES } from '../../../models/user'

const ITEMS = {
  [ROLES.NGO_ADMIN]: [
    { to: '/ngo', label: 'Overview', icon: LayoutDashboard, end: true },
    { to: '/ngo/register', label: 'NGO details', icon: Building2 },
    { to: '/ngo/campaigns/new', label: 'New campaign', icon: FilePlus2 },
  ],
  [ROLES.PLATFORM_ADMIN]: [
    { to: '/admin', label: 'Overview', icon: LayoutDashboard, end: true },
    { to: '/admin/ngos', label: 'NGO review', icon: ShieldCheck },
    { to: '/admin/campaigns', label: 'Campaigns', icon: Megaphone },
    { to: '/admin/donations', label: 'Donations', icon: WalletCards },
  ],
  [ROLES.DONOR]: [
    { to: '/donor', label: 'Dashboard', icon: LayoutDashboard, end: true },
    { to: '/donations', label: 'My donations', icon: HandHeart },
  ],
}

/** Sidebar by role (style guide, section 6). On small screens it becomes a horizontal strip. */
export default function Sidebar() {
  const { user } = useAuth()
  const items = [...(ITEMS[user?.role] ?? []), { to: '/account', label: 'My profile', icon: UserCircle2 }]
  return (
    <nav aria-label="Dashboard" className="md:sticky md:top-24 md:w-56 md:shrink-0 md:self-start">
      <ul className="flex gap-1 overflow-x-auto md:flex-col">
        {items.map(({ to, label, icon: Icon, end }) => (
          <li key={to} className="shrink-0">
            <NavLink
              to={to}
              end={end}
              className={({ isActive }) =>
                clsx('flex items-center gap-2 whitespace-nowrap rounded px-3 py-2 text-sm font-medium', isActive ? 'bg-primary-50 text-primary-700' : 'text-neutral-700 hover:bg-neutral-50')
              }
            >
              <Icon className="h-4 w-4" aria-hidden="true" />
              {label}
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  )
}
