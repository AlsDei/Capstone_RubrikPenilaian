import { useSearchParams } from 'react-router-dom'
import { Galat, Memuat } from '../components/StateBox'
import { useFetch } from '../hooks/useFetch'
import type { AuditItem, KomponenItem, Paginated } from '../api/types'

const PER_HALAMAN = 20

export default function AuditPage() {
    const [params, setParams] = useSearchParams()
    const halaman = Math.max(1, Number(params.get('halaman')) || 1)
    const kodeKelompok = params.get('kode_kelompok') ?? ''
    const komponen = params.get('komponen') ?? ''
    const query = new URLSearchParams({ halaman: String(halaman), per_halaman: String(PER_HALAMAN) })
    if (kodeKelompok) query.set('kode_kelompok', kodeKelompok)
    if (komponen) query.set('komponen', komponen)

    const { data, error, memuat, reload } = useFetch<Paginated<AuditItem>>(`/audit?${query}`)
    const { data: daftarKomponen, error: errorKomponen } =
        useFetch<Paginated<KomponenItem>>('/komponen?halaman=1&per_halaman=100')

    function ubahParam(nama: string, nilai: string) {
        setParams((sebelumnya) => {
            const berikutnya = new URLSearchParams(sebelumnya)
            if (nilai) berikutnya.set(nama, nilai)
            else berikutnya.delete(nama)
            // pindah halaman tidak mereset halaman; mengubah filter kembali ke halaman 1
            if (nama !== 'halaman') berikutnya.set('halaman', '1')
            return berikutnya
        })
    }

    const totalHalaman = data ? Math.max(1, Math.ceil(data.total / data.per_halaman)) : 1

    return (
        <section>
            <h1 className="mb-4 text-xl font-semibold">Jejak Audit</h1>
            <div className="mb-4 grid gap-3 sm:grid-cols-2">
                <div>
                    <label htmlFor="filter-kelompok" className="block text-sm font-medium">Kode kelompok</label>
                    <input id="filter-kelompok" value={kodeKelompok}
                        onChange={(e) => ubahParam('kode_kelompok', e.target.value)}
                        className="mt-1 w-full rounded-lg border px-3 py-2" />
                </div>
                <div>
                    <label htmlFor="filter-komponen" className="block text-sm font-medium">Komponen</label>
                    <select id="filter-komponen" value={komponen}
                        onChange={(e) => ubahParam('komponen', e.target.value)}
                        className="mt-1 w-full rounded-lg border px-3 py-2">
                        <option value="">Semua komponen</option>
                        {daftarKomponen?.data.map((k) => <option key={k.kode} value={k.kode}>{k.nama}</option>)}
                    </select>
                    {errorKomponen && (
                        <p role="alert" className="mt-1 text-sm text-red-700">
                            Daftar komponen tidak dapat dimuat: {errorKomponen.message}
                        </p>
                    )}
                </div>
            </div>

            {error && data && <Galat error={error} onRetry={reload} />}
            {!data ? (
                memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null
            ) : data.data.length === 0 ? (
                <p className="rounded-lg border bg-white shadow-kartu p-6 text-center text-gray-700">Tidak ada data yang cocok</p>
            ) : (
                <>
                    <div className="overflow-x-auto rounded-lg border bg-white shadow-kartu">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b bg-gray-100">
                                <tr>
                                    <th scope="col" className="p-2">Waktu</th>
                                    <th scope="col" className="p-2">Aktor</th>
                                    <th scope="col" className="p-2">Aksi</th>
                                    <th scope="col" className="p-2">Kelompok</th>
                                    <th scope="col" className="p-2">Komponen</th>
                                    <th scope="col" className="p-2">Alasan</th>
                                </tr>
                            </thead>
                            <tbody>
                                {data.data.map((a) => (
                                    <tr key={a.id} className="border-b last:border-0">
                                        <td className="whitespace-nowrap p-2">{new Date(a.waktu).toLocaleString('id-ID')}</td>
                                        <td className="p-2">{a.aktor}</td>
                                        <td className="p-2">{a.aksi}</td>
                                        <td className="p-2">{a.kode_kelompok ?? '—'}</td>
                                        <td className="p-2">{a.komponen ?? '—'}</td>
                                        <td className="p-2">{a.alasan ?? '—'}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    <nav aria-label="Paginasi" className="mt-4 flex items-center gap-3 text-sm">
                        <button disabled={halaman <= 1} onClick={() => ubahParam('halaman', String(halaman - 1))}
                            className="rounded-lg border px-3 py-1 disabled:opacity-50">Sebelumnya</button>
                        <span>Halaman {data.halaman} dari {totalHalaman}</span>
                        <button disabled={halaman >= totalHalaman} onClick={() => ubahParam('halaman', String(halaman + 1))}
                            className="rounded-lg border px-3 py-1 disabled:opacity-50">Berikutnya</button>
                    </nav>
                </>
            )}
        </section>
    )
}
