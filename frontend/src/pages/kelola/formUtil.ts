import { ApiError } from '../../api/errors'

export type Galat422 = Record<string, string>

export const bulat = (s: string) => (/^\d+$/.test(s.trim()) ? Number(s.trim()) : NaN)

/** Mengambil detail 422 dari server (kunci seperti "kriteria[0].bobot") sebagai peta kunci -> pesan. */
export function detailString(e: ApiError): Galat422 {
    const hasil: Galat422 = {}
    for (const [k, v] of Object.entries(e.detail ?? {})) if (typeof v === 'string') hasil[k] = v
    return hasil
}

export function keApiError(e: unknown): ApiError {
    return e instanceof ApiError ? e : new ApiError(0, 'KESALAHAN_SERVER', 'Terjadi kesalahan tak terduga')
}

export const inputCls = 'mt-1 w-full rounded-lg border px-2 py-1'
