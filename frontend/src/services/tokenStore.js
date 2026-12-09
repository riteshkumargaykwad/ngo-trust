// Where the tokens live (see docs/design/architecture-decisions.md, ADR-3):
//   * access token (15 min): in memory only, so a page script cannot read it from storage
//   * refresh token (7 days): in localStorage, so a reload keeps the user signed in
// Known trade-off: localStorage is readable by any script that runs on the page. The refresh
// token is rotated on every use and reuse revokes the session, which limits the damage.
const REFRESH_KEY = 'trustngo.refresh'

let accessToken = null
let authLostHandler = null

export const tokenStore = {
  getAccess: () => accessToken,
  getRefresh() {
    try {
      return window.localStorage.getItem(REFRESH_KEY)
    } catch {
      return null
    }
  },
  set({ access, refresh }) {
    accessToken = access ?? null
    if (refresh) {
      try {
        window.localStorage.setItem(REFRESH_KEY, refresh)
      } catch {
        /* storage unavailable: the user will have to log in again after a reload */
      }
    }
  },
  clear() {
    accessToken = null
    try {
      window.localStorage.removeItem(REFRESH_KEY)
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
