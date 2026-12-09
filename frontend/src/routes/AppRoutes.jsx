import { Routes, Route } from 'react-router-dom'
import PublicLayout from '../views/layouts/PublicLayout'
import HomePage from '../views/pages/public/HomePage'
import DesignSystemPage from '../views/pages/public/DesignSystemPage'
import NotFoundPage from '../views/pages/public/NotFoundPage'

/** All routes. Auth, donor, NGO and admin routes are added in later phases. */
export default function AppRoutes() {
  return (
    <Routes>
      <Route element={<PublicLayout />}>
        <Route index element={<HomePage />} />
        <Route path="design" element={<DesignSystemPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  )
}
