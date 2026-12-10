import { Link } from 'react-router-dom'
import { HeartHandshake } from 'lucide-react'

/** Site footer: brand, quick links and the project credit. */
export default function Footer() {
  return (
    <footer className="mt-12 bg-primary-900 text-primary-100">
      <div className="mx-auto grid max-w-[1200px] gap-8 px-4 py-10 md:grid-cols-4 md:px-6">
        <div className="md:col-span-2">
          <p className="flex items-center gap-2 text-lg font-semibold text-white">
            <HeartHandshake className="h-5 w-5 text-accent-500" aria-hidden="true" />
            Trust-NGO
          </p>
          <p className="mt-3 max-w-md text-sm text-primary-100">Donate &amp; Track. A transparency layer for what happens after the donation: every rupee followed from payment to proof.</p>
        </div>
        <nav aria-label="Explore">
          <p className="text-sm font-semibold text-white">Explore</p>
          <ul className="mt-3 space-y-2 text-sm">
            <li><Link to="/" className="text-primary-100 hover:text-white">Campaigns</Link></li>
            <li><Link to="/register" className="text-primary-100 hover:text-white">Create an account</Link></li>
            <li><Link to="/login" className="text-primary-100 hover:text-white">Log in</Link></li>
            <li><Link to="/design" className="text-primary-100 hover:text-white">Design system</Link></li>
          </ul>
        </nav>
        <nav aria-label="For organisations">
          <p className="text-sm font-semibold text-white">For NGOs</p>
          <ul className="mt-3 space-y-2 text-sm">
            <li><Link to="/register" className="text-primary-100 hover:text-white">Sign up as an NGO</Link></li>
            <li><Link to="/ngo" className="text-primary-100 hover:text-white">NGO dashboard</Link></li>
          </ul>
        </nav>
      </div>
      <div className="border-t border-white/10">
        <div className="mx-auto max-w-[1200px] px-4 py-4 text-xs text-primary-100/80 md:px-6">
          <p>PVG&apos;s COET &amp; GKPIOM, Pune · Department of Computer Engineering · 2026-27</p>
        </div>
      </div>
    </footer>
  )
}
