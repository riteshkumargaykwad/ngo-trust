import { Link, Outlet } from 'react-router-dom'
import { HeartHandshake } from 'lucide-react'

/** AuthLayout: centered card on a neutral background (login, register, password reset). */
export default function AuthLayout() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-neutral-50 px-4 py-10">
      <Link to="/" className="mb-6 flex items-center gap-2 text-neutral-900 hover:text-neutral-900">
        <HeartHandshake className="h-7 w-7 text-primary-600" aria-hidden="true" />
        <span className="text-xl font-semibold">Trust-NGO</span>
      </Link>
      <main className="w-full max-w-[400px] rounded border border-neutral-200 bg-white p-6 shadow-sm">
        <Outlet />
      </main>
    </div>
  )
}
