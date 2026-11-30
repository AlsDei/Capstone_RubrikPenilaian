import { useCallback, useEffect, useState } from 'react'
import { api } from '../api/client'
import { ApiError } from '../api/errors'

interface Hasil<T> { key: string; path: string; data?: T; error?: ApiError }

export function useFetch<T>(path: string) {
    const [res, setRes] = useState<Hasil<T> | null>(null)
    const [tick, setTick] = useState(0)
    const key = `${path}|${tick}`

    useEffect(() => {
        const ctrl = new AbortController()
        api<T>(path, { signal: ctrl.signal }).then(
            (data) => {
                if (!ctrl.signal.aborted) setRes({ key, path, data })
            },
            (e) => {
                if (ctrl.signal.aborted) return
                const error = e instanceof ApiError ? e : new ApiError(0, 'JARINGAN_PUTUS', 'Terjadi kesalahan')
                // data lama (path sama) dipertahankan supaya layar tidak berkedip dan isian tidak hilang
                setRes((prev) => ({ key, path, data: prev?.path === path ? prev.data : undefined, error }))
            },
        )
        return () => ctrl.abort() // permintaan usang dibatalkan (FT3)
    }, [path, key])

    const reload = useCallback(() => setTick((t) => t + 1), [])
    const memuat = res?.key !== key
    const data = res?.path === path ? res.data : undefined
    const error = !memuat ? res?.error : undefined
    return { data, error, memuat, reload }
}