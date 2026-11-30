import { Link } from 'react-router-dom'
import type { ApiError } from '../api/errors'

export function Memuat() {
    return <p role="status" className="py-6 text-gray-700">Memuat…</p>
}

export function Galat({ error, onRetry }: { error: ApiError; onRetry?: () => void }) {
    const judul =
        error.status === 403 ? 'Tidak berhak'
            : error.status === 404 ? 'Tidak ditemukan'
                : error.status === 0 ? 'Tidak dapat terhubung ke server'
                    : 'Terjadi kesalahan'
    return (
        <div role="alert" className="rounded border border-red-300 bg-red-50 p-4 text-red-900">
            <p className="font-medium">{judul}</p>
            {error.status !== 0 && <p className="text-sm">{error.message}</p>}
            <div className="mt-2 flex gap-3 text-sm">
                {onRetry && error.status !== 403 && error.status !== 404 && (
                    <button onClick={onRetry} className="rounded border border-red-400 px-3 py-1">Coba lagi</button>
                )}
                <Link to="/" className="underline">Kembali ke beranda</Link>
            </div>
        </div>
    )
}