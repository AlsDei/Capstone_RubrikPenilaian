import { useSession } from '../store/session'
import { ApiError } from './errors'

export { ApiError }

const BASE = import.meta.env.VITE_API_URL ?? ''

async function fetchApi(path: string, init: RequestInit = {}): Promise<Response> {
    const token = useSession.getState().token
    try {
        return await fetch(`${BASE}/api/v1${path}`, {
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
}

async function errorFromResponse(res: Response): Promise<ApiError> {
    const body = await res.json().catch(() => null)
    const e = body?.error
    if (res.status === 401 && e?.kode === 'TIDAK_TERAUTENTIKASI') useSession.getState().logout()
    return new ApiError(res.status, e?.kode ?? 'KESALAHAN_SERVER', e?.pesan ?? 'Terjadi kesalahan', e?.detail)
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
    const res = await fetchApi(path, init)
    if (res.status === 204) return undefined as T
    if (!res.ok) throw await errorFromResponse(res)
    const body = await res.json().catch(() => null)
    return body as T
}

export async function apiBlob(path: string, fallbackFilename = 'rekap.csv'): Promise<void> {
    const res = await fetchApi(path)
    if (!res.ok) throw await errorFromResponse(res)

    const blob = await res.blob()
    const disposition = res.headers.get('Content-Disposition') ?? ''
    const filename = /filename="([^"]+)"|filename=([^;\s]+)/i.exec(disposition)
    const objectUrl = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = objectUrl
    link.download = filename?.[1] ?? filename?.[2] ?? fallbackFilename
    document.body.appendChild(link)
    const releaseObjectUrl = URL.revokeObjectURL.bind(URL)
    try {
        link.click()
    } finally {
        link.remove()
        window.setTimeout(() => releaseObjectUrl(objectUrl), 0)
    }
}