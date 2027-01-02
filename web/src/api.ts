// Types and calls for the RumahKu API. Every response has the shape {success, message, data, meta, error}.
import { useCallback, useEffect, useState } from 'react'
import { translate } from './messages.ts'

export type Named = { id: number; name: string }
export type Photo = { id: number; image_url: string; is_primary: boolean }
export type Facility = { id: number; amount: number; facility_type: Named }
export type Role = 'user' | 'agent' | 'owner'
export type Status = 'available' | 'sold' | 'rented' | 'inactive'

export type Listing = {
  id: number
  title: string
  price: number
  city: string
  province: string
  listing_type: 'dijual' | 'disewa'
  status: Status
  rent_period?: string
  land_size: number
  building_size: number
  is_featured: boolean
  is_negotiable: boolean
  certificate: string
  property_type: Named
  primary_image?: Photo
  facilities?: Facility[]
}

export type Property = Omit<Listing, 'primary_image'> & {
  description: string
  address: string
  payment_method: string
  facing_direction?: string
  has_car_access: boolean
  electrical_power: number
  floors: number
  furnishing: string
  year_built: number
  imb_pbb: boolean
  agent?: Agent
  images?: Photo[]
}

export type User = {
  id: number
  nik: string
  username: string
  full_name: string
  email: string
  phone_number: string
  role: Role
}

export type Agent = {
  id: number
  status: 'pending' | 'approved' | 'rejected'
  bio_description?: string
  siup4?: string
  created_at: string
  user: { id: number; username: string; full_name: string; phone_number?: string }
  agency?: { agency_name: string; address: string }
}

export type Review = {
  id: number
  user_id: number
  rating: number
  comment?: string
  created_at: string
  user: { username: string; full_name: string }
}

export type WishlistItem = { id: number; property: Property }
export type Meta = { page: number; limit: number; total: number }

const TOKEN_KEY = 'rumahku-token'
export const getToken = () => localStorage.getItem(TOKEN_KEY)
export const setToken = (token: string | null) =>
  token ? localStorage.setItem(TOKEN_KEY, token) : localStorage.removeItem(TOKEN_KEY)

/** ApiError carries a message in Indonesian that is ready to show. */
export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

/** Sends one request and returns the whole response body, or throws an ApiError. */
export async function request<T>(path: string, method = 'GET', body?: unknown): Promise<{ data: T; meta?: Meta }> {
  const token = getToken()
  let res: Response
  try {
    res = await fetch('/api' + path, {
      method,
      headers: {
        ...(body !== undefined && { 'Content-Type': 'application/json' }),
        ...(token && { Authorization: `Bearer ${token}` }),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'Tidak bisa terhubung ke server. Periksa internetmu, lalu coba lagi.')
  }
  const json = await res.json().catch(() => null)
  if (!res.ok || !json) {
    // A rejected token means the session is over; the login call itself also answers 401.
    if (res.status === 401 && token && path !== '/login') {
      window.dispatchEvent(new Event('session-expired'))
      throw new ApiError(401, 'Sesimu sudah berakhir. Silakan masuk lagi.')
    }
    throw new ApiError(res.status, translate(res.status, json?.error))
  }
  return json
}

/**
 * Loads one path and keeps its state. Pass null to wait until the path is known.
 * With keep, the data of the previous path stays available until the new data arrives.
 */
export function useApi<T>(path: string | null, keep = false) {
  const [state, setState] = useState<{ path: string | null; data?: T; meta?: Meta; error?: ApiError }>({ path: null })
  const [round, setRound] = useState(0)

  useEffect(() => {
    if (path === null) return
    let current = true // ignores answers that arrive after the path changed
    request<T>(path).then(
      ({ data, meta }) => current && setState({ path, data, meta }),
      (error: ApiError) => current && setState({ path, error }),
    )
    return () => {
      current = false
    }
  }, [path, round])

  const reload = useCallback(() => setRound((n) => n + 1), [])
  // Data of another path is stale, so without keep it counts as loading.
  const fresh = state.path === path
  return {
    data: fresh || keep ? state.data : undefined,
    meta: fresh || keep ? state.meta : undefined,
    error: fresh ? state.error : undefined,
    loading: !fresh,
    reload,
  }
}
