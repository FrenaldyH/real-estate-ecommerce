import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { ApiError, getToken, request, setToken, type Role, type User, type WishlistItem } from './api'
import { Loading, Problem, useToast } from './ui'

type Session = {
  user: User | null
  loading: boolean
  /** Set when a saved login could not be checked, for example while offline. */
  error: ApiError | null
  login: (username: string, password: string) => Promise<void>
  logout: () => void
  refresh: () => Promise<void>
  /** Property ID to wishlist row ID. */
  saved: Map<number, number>
  toggleSaved: (propertyId: number) => Promise<void>
}

const USERNAME_KEY = 'rumahku-username'
const Context = createContext<Session | null>(null)

export function useSession() {
  const session = useContext(Context)
  if (!session) throw new Error('useSession needs a SessionProvider')
  return session
}

export function SessionProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(getToken() !== null)
  const [error, setError] = useState<ApiError | null>(null)
  const [saved, setSaved] = useState(new Map<number, number>())
  const toast = useToast()

  const logout = useCallback(() => {
    setToken(null)
    localStorage.removeItem(USERNAME_KEY)
    setUser(null)
    setSaved(new Map())
  }, [])

  // The role comes from the server each time, because the owner can change it at any moment.
  const refresh = useCallback(async () => {
    const username = localStorage.getItem(USERNAME_KEY)
    if (!getToken() || !username) {
      logout()
      setLoading(false)
      return
    }
    try {
      const [me, wishlist] = await Promise.all([
        request<User>(`/user/${encodeURIComponent(username)}`),
        request<WishlistItem[]>('/wishlist'),
      ])
      setUser(me.data)
      setSaved(new Map(wishlist.data.map((w) => [w.property.id, w.id])))
      setError(null)
    } catch (e) {
      setError(e as ApiError)
    } finally {
      setLoading(false)
    }
  }, [logout])

  useEffect(() => {
    void refresh()
  }, [refresh])

  useEffect(() => {
    const expired = () => {
      logout()
      toast('Sesimu sudah berakhir. Silakan masuk lagi.')
    }
    window.addEventListener('session-expired', expired)
    return () => window.removeEventListener('session-expired', expired)
  }, [logout, toast])

  const login = useCallback(
    async (username: string, password: string) => {
      const { data } = await request<{ token: string }>('/login', 'POST', { username, password })
      setToken(data.token)
      localStorage.setItem(USERNAME_KEY, username)
      await refresh()
    },
    [refresh],
  )

  const toggleSaved = useCallback(
    async (propertyId: number) => {
      const row = saved.get(propertyId)
      const next = new Map(saved)
      if (row === undefined) {
        const { data } = await request<WishlistItem>('/wishlist', 'POST', { property_id: propertyId })
        next.set(propertyId, data.id)
      } else {
        await request(`/wishlist/${row}`, 'DELETE')
        next.delete(propertyId)
      }
      setSaved(next)
    },
    [saved],
  )

  const value = useMemo(
    () => ({ user, loading, error, login, logout, refresh, saved, toggleSaved }),
    [user, loading, error, login, logout, refresh, saved, toggleSaved],
  )
  return <Context value={value}>{children}</Context>
}

/** Shows a page only to signed-in users, optionally of one role. The API checks this again. */
export function Private({ role, children }: { role?: Role; children: ReactNode }) {
  const { user, loading, error, refresh } = useSession()
  const location = useLocation()
  if (loading) return <Loading />
  if (!user && error) return <Problem error={error} retry={refresh} />
  if (!user) return <Navigate to="/masuk" state={{ from: location.pathname }} replace />
  if (role && user.role !== role) return <Problem error={new ApiError(403, 'Halaman ini bukan untuk akunmu.')} />
  return children
}
