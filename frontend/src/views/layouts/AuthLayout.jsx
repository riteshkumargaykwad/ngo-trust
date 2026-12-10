import { Link, Outlet } from 'react-router-dom'
import { HeartHandshake, Lock, ShieldCheck } from 'lucide-react'

/** AuthLayout: centered card with visible security guarantees (login, register, password reset). */
export default function AuthLayout() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-gradient-to-b from-primary-50/50 via-neutral-50 to-neutral-100 px-4 py-10">
      <Link to="/" className="mb-6 flex items-center gap-2.5 text-neutral-900 hover:text-neutral-900">
        <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary-600 text-white shadow-sm">
          <HeartHandshake className="h-5 w-5" aria-hidden="true" />
        </span>
        <span className="text-xl font-bold tracking-tight">Trust-NGO</span>
      </Link>

      <main className="w-full max-w-[430px] overflow-hidden rounded-xl border border-neutral-200 bg-white shadow-md">
        <div className="flex items-center justify-between border-b border-neutral-100 bg-neutral-50/80 px-6 py-2.5 text-xs text-neutral-600">
          <span className="inline-flex items-center gap-1.5 font-medium text-primary-700">
            <ShieldCheck className="h-3.5 w-3.5" aria-hidden="true" />
            Protected authentication
          </span>
          <span className="inline-flex items-center gap-1 text-neutral-500">
            <Lock className="h-3 w-3" aria-hidden="true" />
            Rotating JWT session
          </span>
        </div>
        <div className="p-6 sm:p-7">
          <Outlet />
        </div>
      </main>

      <p className="mt-5 max-w-[420px] text-center text-xs text-neutral-500">
        Passwords are hashed with bcrypt (cost 12) and never stored in plain text. Repeated failed sign-in attempts automatically lock the account for 15 minutes.
      </p>
    </div>
  )
}
