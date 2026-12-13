import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { api } from '../api/client'
import { ApiError } from '../api/errors'
import AlasanDialog from '../components/AlasanDialog'
import { Galat, Memuat } from '../components/StateBox'
import StatusBadge from '../components/StatusBadge'
import { useFetch } from '../hooks/useFetch'
import type {
    HasilDetail, HasilItem, KomponenItem, Paginated, StatusPenilaian,
} from '../api/types'

const PER_HALAMAN = 20
const LABEL_PENILAIAN: Record<StatusPenilaian, string> = {
    dikirim: 'Terkirim',
    draf: 'Draf',
    belum_dinilai: 'Belum dinilai',
}

export default function StatusPage() {
    const [params, setParams] = useSearchParams()
    const halaman = Math.max(1, Number(params.get('halaman')) || 1)
    const kodeKelompok = params.get('kode_kelompok') ?? ''
    const komponenTerpilih = params.get('komponen') ?? ''
    const query = new URLSearchParams({
        halaman: String(halaman),
        per_halaman: String(PER_HALAMAN),
    })
    if (kodeKelompok) query.set('kode_kelompok', kodeKelompok)
    if (komponenTerpilih) query.set('komponen', komponenTerpilih)

    const { data, error, memuat, reload } = useFetch<Paginated<HasilItem>>(`/hasil?${query}`)
    const { data: daftarKomponen, error: errorKomponen } =
        useFetch<Paginated<KomponenItem>>('/komponen?halaman=1&per_halaman=100')
    const kelompokDetail = params.get('kelompok')
    const komponenDetail = params.get('detail_komponen')
    const panelDetail = useRef<HTMLDivElement>(null)

    // Detail tampil di bawah tabel; gulir ke sana agar pengguna tahu panelnya sudah terbuka.
    useEffect(() => {
        if (!kelompokDetail || !komponenDetail) return
        const kurangGerak = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
        panelDetail.current?.scrollIntoView?.({ behavior: kurangGerak ? 'auto' : 'smooth', block: 'start' })
    }, [kelompokDetail, komponenDetail])

    function ubahFilter(nama: 'kode_kelompok' | 'komponen', nilai: string) {
        setParams((sebelumnya) => {
            const berikutnya = new URLSearchParams(sebelumnya)
            if (nilai) berikutnya.set(nama, nilai)
            else berikutnya.delete(nama)
            berikutnya.delete('kelompok')
            berikutnya.delete('detail_komponen')
            berikutnya.set('halaman', '1')
            return berikutnya
        })
    }

    function pindahHalaman(nomor: number) {
        setParams((sebelumnya) => {
            const berikutnya = new URLSearchParams(sebelumnya)
            berikutnya.set('halaman', String(nomor))
            return berikutnya
        })
    }

    const totalHalaman = data ? Math.max(1, Math.ceil(data.total / data.per_halaman)) : 1

    return (
        <section>
            <h1 className="mb-4 text-xl font-semibold">Status Komponen</h1>
            <div className="mb-4 grid gap-3 sm:grid-cols-2">
                <div>
                    <label htmlFor="filter-kelompok" className="block text-sm font-medium">Kode kelompok</label>
                    <input
                        id="filter-kelompok"
                        value={kodeKelompok}
                        onChange={(event) => ubahFilter('kode_kelompok', event.target.value)}
                        className="mt-1 w-full rounded-lg border px-3 py-2"
                    />
                </div>
                <div>
                    <label htmlFor="filter-komponen" className="block text-sm font-medium">Komponen</label>
                    <select
                        id="filter-komponen"
                        value={komponenTerpilih}
                        onChange={(event) => ubahFilter('komponen', event.target.value)}
                        className="mt-1 w-full rounded-lg border px-3 py-2"
                    >
                        <option value="">Semua komponen</option>
                        {daftarKomponen?.data.map((komponen) => (
                            <option key={komponen.kode} value={komponen.kode}>{komponen.nama}</option>
                        ))}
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
                                    <th scope="col" className="p-2">Kelompok</th>
                                    <th scope="col" className="p-2">Komponen</th>
                                    <th scope="col" className="p-2">Nilai gabungan</th>
                                    <th scope="col" className="p-2">Kalibrasi</th>
                                    <th scope="col" className="p-2">Terkirim</th>
                                    <th scope="col" className="p-2">Status</th>
                                    <th scope="col" className="p-2">Detail</th>
                                </tr>
                            </thead>
                            <tbody>
                                {data.data.map((hasil) => {
                                    const queryDetail = new URLSearchParams(params)
                                    queryDetail.set('kelompok', hasil.kode_kelompok)
                                    queryDetail.set('detail_komponen', hasil.komponen)
                                    return (
                                        <tr
                                            key={`${hasil.kode_kelompok}:${hasil.komponen}`}
                                            className={`border-b last:border-0 ${hasil.kode_kelompok === kelompokDetail && hasil.komponen === komponenDetail ? 'bg-blue-50' : ''}`}
                                        >
                                            <td className="whitespace-nowrap p-2">{hasil.nama_kelompok ?? hasil.kode_kelompok}</td>
                                            <td className="p-2">{hasil.nama_komponen ?? hasil.komponen}</td>
                                            <td className="p-2">{hasil.nilai_gabungan ?? '—'}</td>
                                            <td className="p-2">
                                                {hasil.perlu_kalibrasi
                                                    ? <span className="rounded-lg bg-amber-100 px-2 py-1 text-amber-900">Perlu</span>
                                                    : '—'}
                                            </td>
                                            <td className="p-2">{hasil.jumlah_dikirim ?? 0}/{hasil.jumlah_penugasan ?? 0}</td>
                                            <td className="p-2"><StatusBadge status={hasil.status} /></td>
                                            <td className="p-2">
                                                <Link to={`?${queryDetail}`} className="text-blue-700 underline">Detail</Link>
                                            </td>
                                        </tr>
                                    )
                                })}
                            </tbody>
                        </table>
                    </div>
                    <nav aria-label="Paginasi" className="mt-4 flex items-center gap-3 text-sm">
                        <button
                            disabled={halaman <= 1}
                            onClick={() => pindahHalaman(halaman - 1)}
                            className="rounded-lg border px-3 py-1 disabled:opacity-50"
                        >
                            Sebelumnya
                        </button>
                        <span>Halaman {data.halaman} dari {totalHalaman}</span>
                        <button
                            disabled={halaman >= totalHalaman}
                            onClick={() => pindahHalaman(halaman + 1)}
                            className="rounded-lg border px-3 py-1 disabled:opacity-50"
                        >
                            Berikutnya
                        </button>
                    </nav>
                </>
            )}

            {kelompokDetail && komponenDetail && (
                <div ref={panelDetail} className="scroll-mt-24">
                    <PanelDetail
                        key={`${kelompokDetail}:${komponenDetail}`}
                        kodeKelompok={kelompokDetail}
                        komponen={komponenDetail}
                        reloadDaftar={reload}
                    />
                </div>
            )}
        </section>
    )
}

function PanelDetail({
    kodeKelompok, komponen, reloadDaftar,
}: {
    kodeKelompok: string
    komponen: string
    reloadDaftar: () => void
}) {
    const path = `/hasil/${encodeURIComponent(kodeKelompok)}/${encodeURIComponent(komponen)}`
    const { data, error, memuat, reload } = useFetch<HasilDetail>(path)
    const [dialogTerbuka, setDialogTerbuka] = useState(false)
    const [sedang, setSedang] = useState(false)
    const [pesanSukses, setPesanSukses] = useState<string | null>(null)
    const [pesanGalat, setPesanGalat] = useState<string | null>(null)
    const [aksiUntukDiulang, setAksiUntukDiulang] = useState<{
        aksi: 'finalisasi' | 'buka-kembali' | 'rilis'
        body?: { alasan: string }
    } | null>(null)
    const pemicuBukaKembali = useRef<HTMLButtonElement>(null)
    const aksiSedang = useRef(false)

    async function jalankan(
        aksi: 'finalisasi' | 'buka-kembali' | 'rilis',
        body?: { alasan: string },
    ): Promise<ApiError | null> {
        if (aksiSedang.current) return new ApiError(409, 'SEDANG_DIPROSES', 'Sedang diproses. Silakan coba lagi.')
        aksiSedang.current = true
        setSedang(true)
        setPesanGalat(null)
        setPesanSukses(null)
        setAksiUntukDiulang(null)
        const url = `${path}/${aksi}`
        try {
            await api<HasilItem>(url, {
                method: 'POST',
                ...(body ? { body: JSON.stringify(body) } : {}),
            })
            setPesanSukses(
                aksi === 'finalisasi' ? 'Komponen berhasil difinalisasi.'
                    : aksi === 'buka-kembali' ? 'Komponen berhasil dibuka kembali.'
                        : 'Nilai berhasil dirilis.',
            )
            reload()
            reloadDaftar()
            return null
        } catch (e) {
            const galatApi = e instanceof ApiError
                ? e
                : new ApiError(0, 'KESALAHAN_SERVER', 'Terjadi kesalahan tak terduga.')
            if (galatApi.status === 409) {
                setPesanGalat(`${galatApi.message}${galatApi.kode === 'SEDANG_DIPROSES' ? ' Silakan coba lagi.' : ''}`)
                reload()
                reloadDaftar()
            } else if (galatApi.status !== 422 || aksi !== 'buka-kembali') {
                setPesanGalat(
                    galatApi.status === 0
                        ? 'Tidak dapat terhubung ke server. Coba lagi.'
                        : 'Aksi gagal. Silakan coba lagi.',
                )
                setAksiUntukDiulang({ aksi, body })
            }
            return galatApi
        } finally {
            aksiSedang.current = false
            setSedang(false)
        }
    }

    async function ulangiAksi() {
        if (!aksiUntukDiulang) return
        const errorUlang = await jalankan(aksiUntukDiulang.aksi, aksiUntukDiulang.body)
        if (!errorUlang) setDialogTerbuka(false)
    }

    if (!data) return memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null

    const penilai = data.penilai
    return (
        <section className="mt-8 rounded-lg border bg-white p-5 shadow-kartu">
            <h2 className="mb-3 text-lg font-semibold">
                Detail {data.kode_kelompok} · {data.nama_komponen ?? data.komponen}
            </h2>
            {error && <Galat error={error} onRetry={reload} />}
            <div className="mb-3 flex flex-wrap items-center gap-3">
                <StatusBadge status={data.status} />
                {data.perlu_kalibrasi && (
                    <span className="rounded-lg bg-amber-100 px-2 py-1 text-sm text-amber-900">Perlu kalibrasi</span>
                )}
            </div>

            <div className="overflow-x-auto rounded-lg border bg-white shadow-kartu">
                <table className="w-full text-left text-sm">
                    <caption className="sr-only">Skor setiap kriteria dari masing-masing penilai</caption>
                    <thead className="border-b bg-gray-100">
                        <tr>
                            <th scope="col" className="p-2">Kriteria</th>
                            {penilai.map((orang) => (
                                <th scope="col" key={orang.penugasan_id} className="p-2">
                                    {orang.nama_penilai ?? orang.penilai}
                                    <span className="block text-xs font-normal text-gray-600">{orang.peran}</span>
                                </th>
                            ))}
                            <th scope="col" className="p-2">Selisih</th>
                            <th scope="col" className="p-2">Kalibrasi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {data.kriteria.map((kriteria) => (
                            <tr key={kriteria.kriteria_id} className="border-b last:border-0">
                                <th scope="row" className="p-2 font-medium">
                                    {kriteria.nama}
                                    <span className="block text-xs font-normal text-gray-600">CPMK {kriteria.cpmk} · Bobot {kriteria.bobot}</span>
                                </th>
                                {penilai.map((orang) => {
                                    const skor = kriteria.skor.find((nilai) => nilai.penilai === orang.penilai)
                                    return <td key={orang.penugasan_id} className="p-2">{skor?.nilai ?? '—'}</td>
                                })}
                                <td className="p-2">{kriteria.selisih ?? '—'}</td>
                                <td className="p-2">
                                    {kriteria.perlu_kalibrasi
                                        ? <span className="rounded-lg bg-amber-100 px-2 py-1 text-xs text-amber-900">Perlu kalibrasi</span>
                                        : '—'}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                    <tfoot className="border-t bg-gray-50">
                        <tr>
                            <th scope="row" className="p-2 font-medium">Nilai total penilai</th>
                            {penilai.map((orang) => (
                                <td key={orang.penugasan_id} className="p-2">{orang.nilai_total ?? '—'}</td>
                            ))}
                            <td className="p-2" colSpan={2}>Nilai gabungan: {data.nilai_gabungan ?? '—'}</td>
                        </tr>
                    </tfoot>
                </table>
            </div>
            <p className="mt-2 text-xs text-gray-600">
                Nilai gabungan dihitung dari skor mentah semua penilai, jadi bisa berbeda beberapa perseratus dari rata-rata nilai total.
            </p>

            <h3 className="mb-2 mt-5 font-medium">Status penilai</h3>
            <ul aria-label="Status penilai" className="mb-5 list-inside list-disc text-sm">
                {penilai.map((orang) => (
                    <li key={orang.penugasan_id}>
                        {orang.nama_penilai ?? orang.penilai}: {LABEL_PENILAIAN[orang.status_penilaian]}
                    </li>
                ))}
            </ul>

            {pesanSukses && <p role="status" className="mb-3 rounded-lg border border-green-300 bg-green-50 p-2 text-sm text-green-900">{pesanSukses}</p>}
            {pesanGalat && !dialogTerbuka && (
                <div role="alert" className="mb-3 rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-900">
                    <p>{pesanGalat}</p>
                    {aksiUntukDiulang && (
                        <button
                            type="button"
                            disabled={sedang}
                            onClick={() => void jalankan(aksiUntukDiulang.aksi, aksiUntukDiulang.body)}
                            className="mt-2 rounded-lg border border-red-400 px-3 py-1 disabled:opacity-50"
                        >
                            Coba lagi
                        </button>
                    )}
                </div>
            )}

            {data.status === 'berjalan' ? (
                <div className="flex flex-wrap items-center gap-3">
                    <button
                        type="button"
                        disabled={sedang}
                        onClick={() => void jalankan('finalisasi')}
                        className="rounded-lg bg-blue-700 px-3 py-2 text-white disabled:opacity-50"
                    >
                        Finalisasi
                    </button>
                    <p className="text-sm text-gray-600">Jika penilaian belum lengkap atau perlu kalibrasi, server akan menolak finalisasi.</p>
                </div>
            ) : data.status === 'final' ? (
                <div className="flex flex-wrap gap-3">
                    <button
                        ref={pemicuBukaKembali}
                        type="button"
                        disabled={sedang}
                        onClick={() => setDialogTerbuka(true)}
                        className="rounded-lg border px-3 py-2 disabled:opacity-50"
                    >
                        Buka kembali
                    </button>
                    <button
                        type="button"
                        disabled={sedang}
                        onClick={() => {
                            if (window.confirm('Rilis nilai ini? Nilai yang dirilis tidak dapat dibuka kembali.')) {
                                void jalankan('rilis')
                            }
                        }}
                        className="rounded-lg bg-green-700 px-3 py-2 text-white disabled:opacity-50"
                    >
                        Rilis
                    </button>
                    <p className="basis-full text-sm text-gray-600">Nilai yang dirilis tidak dapat dibuka kembali.</p>
                </div>
            ) : (
                <p className="rounded-lg border bg-gray-100 p-3 text-sm text-gray-700">Sudah dirilis, tidak dapat diubah.</p>
            )}
            <AlasanDialog
                terbuka={dialogTerbuka}
                sedang={sedang}
                pemicuRef={pemicuBukaKembali}
                pesanGalat={dialogTerbuka ? pesanGalat : null}
                onRetry={dialogTerbuka && aksiUntukDiulang?.aksi === 'buka-kembali' ? () => void ulangiAksi() : undefined}
                onClose={() => setDialogTerbuka(false)}
                onConfirm={(alasan) => jalankan('buka-kembali', { alasan })}
            />
        </section>
    )
}
