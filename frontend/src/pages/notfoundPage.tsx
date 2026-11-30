import { Link } from 'react-router-dom'

export default function NotFoundPage() {
    return (
        <section className="py-10 text-center">
            <h1 className="text-2xl font-semibold">Halaman tidak ditemukan</h1>
            <Link to="/" className="mt-4 inline-block text-blue-700 underline">Kembali ke beranda</Link>
        </section>
    )
}