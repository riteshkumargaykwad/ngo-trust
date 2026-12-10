import { useState } from 'react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { HeartHandshake, LogOut, Menu, UserCircle2, X } from 'lucide-react'
import clsx from 'clsx'
import Button from '../common/Button'
import { useAuth } from '../../../controllers/useAuth'
import { ROLE_LABELS, homePathForRole } from '../../../models/user'

function linkClass({ isActive }) {
  return clsx('block rounded px-3 py-2 text-sm font-medium', isActive ? 'bg-primary-50 text-primary-700' : 'text-neutral-700 hover:bg-neutral-50')
}

/** Top navigation for every page. Collapses to a menu button below 768 px. */
export default function Navbar() {
  const { user, isAuthenticated, status, logout } = useAuth()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)

  const links = [{ to: '/', label: 'Campaigns', end: true }]
  if (isAuthenticated) links.push({ to: homePathForRole(user.role) === '/' ? '/account' : homePathForRole(user.role), label: user.role === 'donor' ? 'My account' : 'Dashboard' })
  if (user?.role === 'donor') links.push({ to: '/donations', label: 'My donations' })
  links.push({ to: '/design', label: 'Design system' })

  async function onLogout() {
    setOpen(false)
    await logout()
    navigate('/')
  }

  return (
    <header className="border-b border-neutral-200 bg-white">
      <div className="mx-auto flex h-16 max-w-[1200px] items-center justify-between px-4 md:px-6">
        <Link to="/" className="flex items-center gap-2 text-neutral-900 hover:text-neutral-900">
          <HeartHandshake className="h-6 w-6 text-primary-600" aria-hidden="true" />
          <span className="text-lg font-semibold">Trust-NGO</span>
        </Link>

        <button
          type="button"
          className="rounded p-2 text-neutral-700 hover:bg-neutral-50 md:hidden"
          aria-label={open ? 'Close menu' : 'Open menu'}
          aria-expanded={open}
          aria-controls="main-menu"
          onClick={() => setOpen((v) => !v)}
        >
          {open ? <X className="h-6 w-6" aria-hidden="true" /> : <Menu className="h-6 w-6" aria-hidden="true" />}
        </button>

        <div id="main-menu" className={clsx('absolute left-0 right-0 top-16 z-30 border-b border-neutral-200 bg-white p-4 md:static md:flex md:items-center md:gap-4 md:border-0 md:p-0', open ? 'block' : 'hidden md:flex')}>
          <nav aria-label="Main">
            <ul className="flex flex-col gap-1 md:flex-row md:items-center">
              {links.map((l) => (
                <li key={l.to}>
                  <NavLink to={l.to} end={l.end} className={linkClass} onClick={() => setOpen(false)}>
                    {l.label}
                  </NavLink>
                </li>
              ))}
            </ul>
          </nav>
          <div className="mt-3 flex flex-col gap-2 md:mt-0 md:flex-row md:items-center">
            {status === 'loading' && <span className="text-sm text-neutral-500">Loading…</span>}
            {status === 'anonymous' && (
              <>
                <Link to="/login" onClick={() => setOpen(false)}>
                  <Button variant="secondary" size="sm" className="w-full md:w-auto">
                    Log in
                  </Button>
                </Link>
                <Link to="/register" onClick={() => setOpen(false)}>
                  <Button size="sm" className="w-full md:w-auto">
                    Register
                  </Button>
                </Link>
              </>
            )}
            {isAuthenticated && (
              <>
                <Link to="/account" onClick={() => setOpen(false)} className="flex items-center gap-2 rounded px-2 py-1 text-sm text-neutral-700 hover:bg-neutral-50 hover:text-neutral-900">
                  <UserCircle2 className="h-5 w-5" aria-hidden="true" />
                  <span>
                    {user.name} <span className="text-neutral-500">· {ROLE_LABELS[user.role]}</span>
                  </span>
                </Link>
                <Button variant="ghost" size="sm" onClick={onLogout}>
                  <LogOut className="h-4 w-4" aria-hidden="true" />
                  Log out
                </Button>
              </>
            )}
          </div>
        </div>
      </div>
    </header>
  )
}
