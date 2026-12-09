import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '../controllers/useAuth'
import Loader from '../views/components/common/Loader'
import ForbiddenPage from '../views/pages/public/ForbiddenPage'
import { homePathForRole } from '../models/user'

/**
 * Guards a group of routes (AC3.12).
 *  - while a stored session is being restored: a loader (so a reload does not bounce the user to /login)
 *  - not signed in: redirect to /login, remembering where they wanted to go
 *  - signed in with the wrong role: a 403 page
 * Usage: <Route element={<ProtectedRoute roles={['ngo_admin']} />}> ...child routes... </Route>
 */
export function ProtectedRoute({ roles }) {
  const { status, user } = useAuth()
  const location = useLocation()

  if (status === 'loading') {
    return (
      <div className="flex min-h-[40vh] items-center justify-center">
        <Loader label="Checking your session…" />
      </div>
    )
  }
  if (status !== 'authenticated') {
    return <Navigate to="/login" replace state={{ from: `${location.pathname}${location.search}` }} />
  }
  if (roles && !roles.includes(user.role)) return <ForbiddenPage />
  return <Outlet />
}

/** Login and register are for signed-out users; signed-in users go to their own home. */
export function GuestOnlyRoute() {
  const { status, user } = useAuth()
  if (status === 'authenticated') return <Navigate to={homePathForRole(user.role)} replace />
  return <Outlet />
}

export default ProtectedRoute
