import { Link, useSearchParams } from 'react-router-dom'
import { useFetch } from '../hooks/useFetch'
import { Galat, Memuat } from '../components/StateBox'
import type { Paginated, StatusKomponen, StatusPenilaian, TugasItem } from '../api/types'

const LABEL_NILAI: Record<StatusPenilaian, string> = { belum_dinilai: 'Belum dinilai', draf: 'Draf', dikirim: 'Terkirim' }
const LABEL_KOMPONEN: Record<StatusKomponen, string> = { berjalan: 'Berjalan', final: 'Final', dirilis: 'Dirilis' }
const PER_HALAMAN = 20

export default function TugasPage() {
    const [params, setParams] = useSearchParams()
    const halaman = Math.max(1, Number(params.get('halaman')) || 1)
    const { data, error, memuat, reload } = useFetch<Paginated<TugasItem>>(
        `/penilai/tugas?halaman=${halaman}&per_halaman=${PER_HALAMAN}`,
    )

    function pindah(h: number) {
        setParams({ halaman: String(h) })
    }

    if (!data) return memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null

    const totalHalaman = Math.max(1, Math.ceil(data.total / data.per_halaman))

    return (
        <section>
            <h1 className="mb-4 text-xl font-semibold">Daftar Tugas Penilaian</h1>
            {error && <Galat error={error} onRetry={reload} />}
            {data.data.length === 0 ? (
                <p className="rounded-lg border bg-white shadow-kartu p-6 text-center text-gray-700">Belum ada tugas penilaian untukmu.</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border bg-white shadow-kartu">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b bg-gray-100">
                            <tr>
                                <th scope="col" className="p-2">Kelompok</th>
                                <th scope="col" className="p-2">Komponen</th>
                                <th scope="col" className="p-2">Penilaianku</th>
                                <th scope="col" className="p-2">Status komponen</th>
                                <th scope="col" className="p-2">Nilai totalku</th>
                                <th scope="col" className="p-2"><span className="sr-only">Aksi</span></th>
                            </tr>
                        </thead>
                        <tbody>
                            {data.data.map((t) => (
                                <tr key={t.penugasan_id} className="border-b last:border-0">
                                    <td className="p-2">{t.nama_kelompok ?? t.kode_kelompok}</td>
                                    <td className="p-2">{t.nama_komponen ?? t.komponen}</td>
                                    <td className="p-2">{LABEL_NILAI[t.status_penilaian]}</td>
                                    <td className="p-2">{LABEL_KOMPONEN[t.status_komponen]}</td>
                                    <td className="p-2">{t.nilai_total ?? '—'}</td>
                                    <td className="p-2">
                                        <Link to={`/penilaian/${t.penugasan_id}`} className="text-blue-700 underline">
                                            {t.status_komponen === 'berjalan' ? 'Nilai' : 'Lihat'}
                                        </Link>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            <nav aria-label="Paginasi" className="mt-4 flex items-center gap-3 text-sm">
                <button disabled={halaman <= 1} onClick={() => pindah(halaman - 1)} className="rounded-lg border px-3 py-1 disabled:opacity-50">Sebelumnya</button>
                <span>Halaman {data.halaman} dari {totalHalaman}</span>
                <button disabled={halaman >= totalHalaman} onClick={() => pindah(halaman + 1)} className="rounded-lg border px-3 py-1 disabled:opacity-50">Berikutnya</button>
            </nav>
        </section>
    )
}