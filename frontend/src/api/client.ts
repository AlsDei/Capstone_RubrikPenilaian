import { useSession } from '../store/session'
import { ApiError } from './errors'

export { ApiError }

const BASE = import.meta.env.VITE_API_URL ?? ''

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
    const token = useSession.getState().token
    let res: Response
    try {
        res = await fetch(`${BASE}/api/v1${path}`, {
            ...init,
            headers: {
                'Content-Type': 'application/json',
                ...(token ? { Authorization: `Bearer ${token}` } : {}),
                ...init.headers,
            },
        })
    } catch {
        throw new ApiError(0, 'JARINGAN_PUTUS', 'Tidak dapat terhubung ke server')
    }
    if (res.status === 204) return undefined as T
    const body = await res.json().catch(() => null)
    if (!res.ok) {
        const e = body?.error
        if (res.status === 401 && e?.kode === 'TIDAK_TERAUTENTIKASI') useSession.getState().logout()
        throw new ApiError(res.status, e?.kode ?? 'KESALAHAN_SERVER', e?.pesan ?? 'Terjadi kesalahan', e?.detail)
    }
    return body as T
}