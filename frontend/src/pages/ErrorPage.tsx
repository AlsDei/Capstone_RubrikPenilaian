import { isRouteErrorResponse, Link, useRouteError } from 'react-router-dom'

export default function ErrorPage() {
    const err = useRouteError()
    if (import.meta.env.DEV) console.error(err)
    const pesan = isRouteErrorResponse(err) ? `${err.status} ${err.statusText}` : 'Terjadi kesalahan tak terduga.'

    return (
        <section role="alert" className="py-10 text-center">
            <h1 className="text-2xl font-semibold">Ada yang salah</h1>
            <p className="mt-2">{pesan}</p>
            <Link to="/" className="mt-4 inline-block text-blue-700 underline">Kembali ke beranda</Link>
        </section>
    )
}