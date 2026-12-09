import { createContext, useCallback, useEffect, useMemo, useState } from 'react'
import * as authService from '../services/authService'
import { tokenStore } from '../services/tokenStore'

/**
 * AuthContext holds who is signed in. status is 'loading' while a stored session is being
 * restored on page load, then 'authenticated' or 'anonymous'.
 * Views read it through the useAuth hook (controllers/useAuth.js).
 */
export const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [state, setState] = useState({ status: 'loading', user: null })

  useEffect(() => {
    let cancelled = false
    tokenStore.onAuthLost(() => setState({ status: 'anonymous', user: null }))
    authService.restoreSession().then((user) => {
      if (!cancelled) setState(user ? { status: 'authenticated', user } : { status: 'anonymous', user: null })
    })
    return () => {
      cancelled = true
      tokenStore.onAuthLost(null)
    }
  }, [])

  const login = useCallback(async (email, password) => {
    const user = await authService.login(email, password)
    setState({ status: 'authenticated', user })
    return user
  }, [])

  const register = useCallback(async (input) => {
    const user = await authService.register(input)
    setState({ status: 'authenticated', user })
    return user
  }, [])

  const logout = useCallback(async () => {
    await authService.logout()
    setState({ status: 'anonymous', user: null })
  }, [])

  const updateProfile = useCallback(async (input) => {
    const user = await authService.updateMe(input)
    setState({ status: 'authenticated', user })
    return user
  }, [])

  const value = useMemo(
    () => ({
      status: state.status,
      user: state.user,
      isAuthenticated: state.status === 'authenticated',
      hasRole: (...roles) => state.status === 'authenticated' && roles.includes(state.user.role),
      login,
      register,
      logout,
      updateProfile,
    }),
    [state, login, register, logout, updateProfile],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
