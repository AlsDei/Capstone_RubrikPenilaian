import { Link } from 'react-router-dom'

export default function ForbiddenPage() {
    return (
        <section className="py-10 text-center">
            <h1 className="text-2xl font-semibold">Tidak berhak</h1>
            <p className="mt-2">Peranmu tidak boleh membuka halaman ini.</p>
            <Link to="/" className="mt-4 inline-block text-blue-700 underline">Kembali ke beranda</Link>
        </section>
    )
}