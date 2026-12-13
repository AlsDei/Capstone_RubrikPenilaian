import { useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { apiBlob } from '../api/client'
import { ApiError } from '../api/errors'
import type { Paginated, RekapItem } from '../api/types'
import { Galat, Informasi, Memuat } from '../components/StateBox'
import { useFetch } from '../hooks/useFetch'

const PER_HALAMAN = 20
type Tingkat = 'kelompok' | 'mahasiswa'

function BelumLengkap() {
    return (
        <Informasi judul="Rekap belum dapat ditampilkan">
            <p>
                Rekap hanya tersedia setelah semua kelompok dan semua komponen berstatus final.
                Masih ada hasil yang belum difinalisasi.
            </p>
            <p className="mt-1">
                Periksa dan finalisasi hasil di halaman <Link to="/status" className="underline">Status Komponen</Link>,
                lalu kembali ke halaman ini.
            </p>
        </Informasi>
    )
}

const BELUM_LENGKAP = ['BELUM_LENGKAP', 'BELUM_FINAL']

export default function RekapPage() {
    const [params, setParams] = useSearchParams()
    const tingkat: Tingkat = params.get('tingkat') === 'mahasiswa' ? 'mahasiswa' : 'kelompok'
    const halaman = Math.max(1, Number(params.get('halaman')) || 1)
    const query = new URLSearchParams({ tingkat, halaman: String(halaman), per_halaman: String(PER_HALAMAN) })

    const { data, error, memuat, reload } = useFetch<Paginated<RekapItem>>(`/rekap?${query}`)
    const [mengunduh, setMengunduh] = useState(false)
    const [galatUnduh, setGalatUnduh] = useState<ApiError | null>(null)
    const unduhSedang = useRef(false)

    const belumLengkap = (error && BELUM_LENGKAP.includes(error.kode)) || (galatUnduh && BELUM_LENGKAP.includes(galatUnduh.kode))
    const totalHalaman = data ? Math.max(1, Math.ceil(data.total / data.per_halaman)) : 1
    const kodeKomponen = data?.data[0]?.komponen.map((k) => k.kode) ?? []

    function ubahParam(ubah: (p: URLSearchParams) => void) {
        setParams((sebelumnya) => {
            const berikutnya = new URLSearchParams(sebelumnya)
            ubah(berikutnya)
            return berikutnya
        })
    }

    async function unduh() {
        if (unduhSedang.current) return
        unduhSedang.current = true
        setMengunduh(true)
        setGalatUnduh(null)
        try {
            await apiBlob(`/rekap?${new URLSearchParams({ tingkat, format: 'csv' })}`, `rekap-${tingkat}.csv`)
        } catch (e) {
            setGalatUnduh(e instanceof ApiError ? e : new ApiError(0, 'KESALAHAN_SERVER', 'Terjadi kesalahan tak terduga'))
        } finally {
            unduhSedang.current = false
            setMengunduh(false)
        }
    }

    return (
        <section>
            <h1 className="mb-4 text-xl font-semibold">Rekap Nilai</h1>
            <div className="mb-4 flex flex-wrap items-end gap-3">
                <div>
                    <label htmlFor="rekap-tingkat" className="block text-sm font-medium">Tingkat</label>
                    <select
                        id="rekap-tingkat"
                        value={tingkat}
                        onChange={(e) => ubahParam((p) => { p.set('tingkat', e.target.value); p.set('halaman', '1') })}
                        className="mt-1 rounded-lg border px-3 py-2"
                    >
                        <option value="kelompok">Per kelompok</option>
                        <option value="mahasiswa">Per mahasiswa</option>
                    </select>
                </div>
                <button
                    onClick={unduh}
                    disabled={mengunduh || !!belumLengkap}
                    className="rounded-lg border bg-white shadow-kartu px-3 py-2 disabled:opacity-50"
                >
                    {mengunduh ? 'Mengunduh…' : 'Unduh CSV'}
                </button>
            </div>

            {galatUnduh && !belumLengkap && <Galat error={galatUnduh} />}

            {belumLengkap ? (
                <BelumLengkap />
            ) : !data ? (
                memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null
            ) : data.data.length === 0 ? (
                <p className="rounded-lg border bg-white shadow-kartu p-6 text-center text-gray-700">Belum ada data rekap</p>
            ) : (
                <>
                    {error && <Galat error={error} onRetry={reload} />}
                    <div className="overflow-x-auto rounded-lg border bg-white shadow-kartu">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b bg-gray-100">
                                <tr>
                                    <th scope="col" className="p-2">Kelompok</th>
                                    {tingkat === 'mahasiswa' && <th scope="col" className="p-2">NRP</th>}
                                    {tingkat === 'mahasiswa' && <th scope="col" className="p-2">Nama mahasiswa</th>}
                                    {kodeKomponen.map((kode) => <th key={kode} scope="col" className="p-2">{kode}</th>)}
                                    <th scope="col" className="p-2">Nilai akhir</th>
                                </tr>
                            </thead>
                            <tbody>
                                {data.data.map((item) => (
                                    <tr key={`${item.kode_kelompok}:${item.nrp ?? ''}`} className="border-b last:border-0">
                                        <td className="whitespace-nowrap p-2">{item.nama_kelompok ?? item.kode_kelompok}</td>
                                        {tingkat === 'mahasiswa' && <td className="p-2">{item.nrp ?? '—'}</td>}
                                        {tingkat === 'mahasiswa' && <td className="p-2">{item.nama_mahasiswa ?? '—'}</td>}
                                        {item.komponen.map((k) => <td key={k.kode} className="p-2">{k.nilai_gabungan}</td>)}
                                        <td className="p-2 font-medium">{item.nilai_akhir}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    <nav aria-label="Paginasi" className="mt-4 flex items-center gap-3 text-sm">
                        <button
                            disabled={halaman <= 1}
                            onClick={() => ubahParam((p) => p.set('halaman', String(halaman - 1)))}
                            className="rounded-lg border px-3 py-1 disabled:opacity-50"
                        >
                            Sebelumnya
                        </button>
                        <span>Halaman {data.halaman} dari {totalHalaman}</span>
                        <button
                            disabled={halaman >= totalHalaman}
                            onClick={() => ubahParam((p) => p.set('halaman', String(halaman + 1)))}
                            className="rounded-lg border px-3 py-1 disabled:opacity-50"
                        >
                            Berikutnya
                        </button>
                    </nav>
                </>
            )}
        </section>
    )
}
