import { useEffect, useState } from 'react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { HeartHandshake, LogOut, Menu, UserCircle2, X } from 'lucide-react'
import clsx from 'clsx'
import Button from '../common/Button'
import { useAuth } from '../../../controllers/useAuth'
import { ROLE_LABELS, homePathForRole } from '../../../models/user'

function linkClass({ isActive }) {
  return clsx(
    'relative block whitespace-nowrap rounded px-3 py-2 text-sm font-medium',
    "after:absolute after:inset-x-3 after:bottom-1 after:h-0.5 after:origin-left after:scale-x-0 after:rounded-full after:bg-primary-600 after:transition-transform after:duration-300 after:content-['']",
    isActive ? 'text-primary-700 after:scale-x-100' : 'text-neutral-700 hover:text-neutral-900 hover:after:scale-x-100',
  )
}

/** Top navigation for every page: sticky, blurs and gains a shadow once the page scrolls. Collapses to a menu button below 768 px. */
export default function Navbar() {
  const { user, isAuthenticated, status, logout } = useAuth()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [scrolled, setScrolled] = useState(false)

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 8)
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [])

  const links = [{ to: '/', label: 'Campaigns', end: true }]
  if (isAuthenticated) {
    const home = homePathForRole(user.role)
    links.push({ to: home === '/' ? '/account' : home, label: 'Dashboard', end: home === '/admin' || home === '/donor' })
  }
  if (user?.role === 'donor') links.push({ to: '/donations', label: 'My donations' })

  async function onLogout() {
    setOpen(false)
    await logout()
    navigate('/')
  }

  return (
    <header className={clsx('glass sticky top-0 z-30 border-b transition-shadow duration-300', scrolled ? 'border-neutral-200 shadow-md' : 'border-transparent')}>
      <div className="mx-auto flex h-16 max-w-[1200px] items-center justify-between px-4 md:px-6">
        <Link to="/" className="group flex items-center gap-2 text-neutral-900 hover:text-neutral-900">
          <span className="flex h-9 w-9 items-center justify-center rounded bg-gradient-to-br from-primary-600 to-primary-800 text-white shadow-sm transition-transform duration-300 group-hover:rotate-6 group-hover:scale-105">
            <HeartHandshake className="h-5 w-5" aria-hidden="true" />
          </span>
          <span className="text-lg font-semibold tracking-tight">Trust-NGO</span>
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

        <div
          id="main-menu"
          className={clsx(
            'absolute left-0 right-0 top-16 z-30 border-b border-neutral-200 bg-white p-4 shadow-md md:static md:flex md:items-center md:gap-4 md:border-0 md:bg-transparent md:p-0 md:shadow-none',
            open ? 'block animate-fade-up' : 'hidden md:flex',
          )}
        >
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
                <Link to="/account" onClick={() => setOpen(false)} className="flex items-center gap-2 whitespace-nowrap rounded px-2 py-1 text-sm text-neutral-700 hover:bg-neutral-50 hover:text-neutral-900">
                  <UserCircle2 className="h-5 w-5" aria-hidden="true" />
                  <span className="hidden max-w-[11rem] truncate min-[1100px]:inline">
                    {user.name} <span className="text-neutral-500">· {ROLE_LABELS[user.role]}</span>
                  </span>
                </Link>
                <Button variant="ghost" size="sm" className="whitespace-nowrap" onClick={onLogout}>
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
