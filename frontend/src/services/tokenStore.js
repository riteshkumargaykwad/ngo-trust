// Where the tokens live (see docs/design/architecture-decisions.md, ADR-3):
//   * access token (15 min): in memory only, so a page script cannot read it from storage
//   * refresh token (7 days): in localStorage when "Keep me signed in" is enabled, or in
//     sessionStorage on shared/public devices so closing the tab immediately wipes the session.
const REFRESH_KEY = 'trustngo.refresh'

let accessToken = null
let authLostHandler = null
let persistent = true

export const tokenStore = {
  getAccess: () => accessToken,
  /** Controls whether future sessions persist across browser restarts (true) or tab-only (false). */
  setPersistent(flag) {
    persistent = Boolean(flag)
  },
  isPersistent: () => persistent,
  getRefresh() {
    try {
      return window.sessionStorage.getItem(REFRESH_KEY) || window.localStorage.getItem(REFRESH_KEY)
    } catch {
      return null
    }
  },
  set({ access, refresh }) {
    accessToken = access ?? null
    if (refresh) {
      try {
        const useSession = !persistent || Boolean(window.sessionStorage.getItem(REFRESH_KEY))
        if (useSession) {
          window.localStorage.removeItem(REFRESH_KEY)
          window.sessionStorage.setItem(REFRESH_KEY, refresh)
        } else {
          window.sessionStorage.removeItem(REFRESH_KEY)
          window.localStorage.setItem(REFRESH_KEY, refresh)
        }
      } catch {
        /* storage unavailable: the user will have to log in again after a reload */
      }
    }
  },
  clear() {
    accessToken = null
    persistent = true
    try {
      window.localStorage.removeItem(REFRESH_KEY)
      window.sessionStorage.removeItem(REFRESH_KEY)
    } catch {
      /* ignore */
    }
  },
  /** AuthContext registers a callback that runs when the session can no longer be refreshed. */
  onAuthLost(fn) {
    authLostHandler = fn
  },
  notifyAuthLost() {
    if (authLostHandler) authLostHandler()
  },
}
