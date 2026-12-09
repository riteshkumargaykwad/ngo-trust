import { useContext } from 'react'
import { AuthContext } from '../context/AuthContext'

/** The signed-in user and the auth actions (login, register, logout, updateProfile). */
export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside <AuthProvider>')
  return ctx
}
