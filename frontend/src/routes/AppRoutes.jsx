import { Route, Routes } from 'react-router-dom'
import PublicLayout from '../views/layouts/PublicLayout'
import AuthLayout from '../views/layouts/AuthLayout'
import DashboardLayout from '../views/layouts/DashboardLayout'
import HomePage from '../views/pages/public/HomePage'
import CampaignDetailPage from '../views/pages/public/CampaignDetailPage'
import DesignSystemPage from '../views/pages/public/DesignSystemPage'
import NotFoundPage from '../views/pages/public/NotFoundPage'
import LoginPage from '../views/pages/auth/LoginPage'
import RegisterPage from '../views/pages/auth/RegisterPage'
import ForgotPasswordPage from '../views/pages/auth/ForgotPasswordPage'
import ResetPasswordPage from '../views/pages/auth/ResetPasswordPage'
import ProfilePage from '../views/pages/auth/ProfilePage'
import NgoDashboardPage from '../views/pages/ngo/NgoDashboardPage'
import NgoRegisterPage from '../views/pages/ngo/NgoRegisterPage'
import CampaignFormPage from '../views/pages/ngo/CampaignFormPage'
import NgoReviewPage from '../views/pages/admin/NgoReviewPage'
import AdminDashboardPage from '../views/pages/admin/AdminDashboardPage'
import AdminDonationsPage from '../views/pages/admin/AdminDonationsPage'
import AdminCampaignsPage from '../views/pages/admin/AdminCampaignsPage'
import DonorDashboardPage from '../views/pages/donor/DonorDashboardPage'
import MyDonationsPage from '../views/pages/donor/MyDonationsPage'
import PayPage from '../views/pages/donor/PayPage'
import { GuestOnlyRoute, ProtectedRoute } from './ProtectedRoute'
import { ROLES } from '../models/user'

/**
 * All routes. Access rules live here, next to the paths:
 *   public pages | guest-only pages | any signed-in user | one role only (403 page otherwise)
 * Donor pages: donations and payment (Phase 4); dashboard and trace come in later phases.
 */
export default function AppRoutes() {
  return (
    <Routes>
      <Route element={<PublicLayout />}>
        <Route index element={<HomePage />} />
        <Route path="campaigns/:id" element={<CampaignDetailPage />} />
        <Route path="design" element={<DesignSystemPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>

      <Route element={<AuthLayout />}>
        <Route element={<GuestOnlyRoute />}>
          <Route path="login" element={<LoginPage />} />
          <Route path="register" element={<RegisterPage />} />
          <Route path="forgot-password" element={<ForgotPasswordPage />} />
          <Route path="reset-password" element={<ResetPasswordPage />} />
        </Route>
      </Route>

      <Route element={<ProtectedRoute />}>
        <Route element={<DashboardLayout />}>
          <Route path="account" element={<ProfilePage />} />
        </Route>
      </Route>

      <Route element={<ProtectedRoute roles={[ROLES.DONOR]} />}>
        <Route element={<DashboardLayout />}>
          <Route path="donor" element={<DonorDashboardPage />} />
          <Route path="donations" element={<MyDonationsPage />} />
          <Route path="pay/:donationId" element={<PayPage />} />
        </Route>
      </Route>

      <Route element={<ProtectedRoute roles={[ROLES.NGO_ADMIN]} />}>
        <Route element={<DashboardLayout />}>
          <Route path="ngo" element={<NgoDashboardPage />} />
          <Route path="ngo/register" element={<NgoRegisterPage />} />
          <Route path="ngo/campaigns/new" element={<CampaignFormPage />} />
          <Route path="ngo/campaigns/:id/edit" element={<CampaignFormPage />} />
        </Route>
      </Route>

      <Route element={<ProtectedRoute roles={[ROLES.PLATFORM_ADMIN]} />}>
        <Route element={<DashboardLayout />}>
          <Route path="admin" element={<AdminDashboardPage />} />
          <Route path="admin/ngos" element={<NgoReviewPage />} />
          <Route path="admin/campaigns" element={<AdminCampaignsPage />} />
          <Route path="admin/donations" element={<AdminDonationsPage />} />
        </Route>
      </Route>
    </Routes>
  )
}
