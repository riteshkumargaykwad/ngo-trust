export const ROLES = {
  DONOR: 'donor',
  NGO_ADMIN: 'ngo_admin',
  PLATFORM_ADMIN: 'platform_admin',
}

export const ROLE_LABELS = {
  donor: 'Donor',
  ngo_admin: 'NGO admin',
  platform_admin: 'Platform admin',
}

/** Where a user lands after logging in. */
export function homePathForRole(role) {
  if (role === ROLES.NGO_ADMIN) return '/ngo'
  if (role === ROLES.PLATFORM_ADMIN) return '/admin'
  if (role === ROLES.DONOR) return '/donor'
  return '/'
}

/** Normalizes an API user so views never depend on raw response details. */
export function toUser(raw) {
  return {
    id: String(raw.id),
    name: String(raw.name),
    email: String(raw.email),
    phone: raw.phone ?? '',
    role: String(raw.role),
  }
}
