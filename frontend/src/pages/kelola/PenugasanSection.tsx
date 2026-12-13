import { useRef, useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api } from '../../api/client'
import { ApiError } from '../../api/errors'
import type { KomponenItem, Paginated, Penugasan } from '../../api/types'
import { Galat, Memuat } from '../../components/StateBox'
import { useFetch } from '../../hooks/useFetch'

const PER_HALAMAN = 20

type Field = 'penilai' | 'kode_kelompok' | 'komponen'
const FIELDS: Field[] = ['penilai', 'kode_kelompok', 'komponen']

const PESAN_KONFLIK: Record<string, string> = {
    PENILAI_MAKSIMAL: 'Kelompok dan komponen ini sudah memiliki 4 penilai. Cabut salah satu penilai sebelum menambah yang baru.',
    PENUGASAN_DUPLIKAT: 'Penilai ini sudah ditugaskan pada kelompok dan komponen tersebut.',
    PENUGASAN_SUDAH_DINILAI: 'Penilai sudah mengirim penilaian, sehingga penugasan tidak dapat dicabut.',
    NILAI_TERKUNCI: 'Nilai komponen ini sudah final atau dirilis. Buka kembali komponen di halaman Status sebelum mengubah penugasan.',
    SEDANG_DIPROSES: 'Komponen sedang diproses. Silakan coba lagi sebentar lagi.',
}

function pesanGalat(e: ApiError): string {
    if (e.status === 0) return 'Tidak dapat terhubung ke server. Coba lagi.'
    if (e.status === 404) return 'Penilai, kelompok, komponen, atau penugasan tidak ditemukan.'
    if (e.status === 409) return PESAN_KONFLIK[e.kode] ?? e.message
    return e.message
}

function detailPerField(e: ApiError): Partial<Record<Field, string>> {
    const hasil: Partial<Record<Field, string>> = {}
    for (const f of FIELDS) {
        const v = e.detail?.[f]
        if (typeof v === 'string') hasil[f] = v
    }
    return hasil
}

export default function PenugasanSection() {
    const [params, setParams] = useSearchParams()
    const halaman = Math.max(1, Number(params.get('halaman')) || 1)
    const { data, error, memuat, reload } =
        useFetch<Paginated<Penugasan>>(`/penugasan?halaman=${halaman}&per_halaman=${PER_HALAMAN}`)
    const { data: daftarKomponen, error: errorKomponen } =
        useFetch<Paginated<KomponenItem>>('/komponen?halaman=1&per_halaman=100')

    const [penilai, setPenilai] = useState('')
    const [kodeKelompok, setKodeKelompok] = useState('')
    const [komponen, setKomponen] = useState('')
    const [errorField, setErrorField] = useState<Partial<Record<Field, string>>>({})
    const [galatForm, setGalatForm] = useState<string | null>(null)
    const [sukses, setSukses] = useState<string | null>(null)
    const [mengirim, setMengirim] = useState(false)
    const kirimSedang = useRef(false)

    const [konfirmasiId, setKonfirmasiId] = useState<number | null>(null)
    const [menghapusId, setMenghapusId] = useState<number | null>(null)
    const [galatHapus, setGalatHapus] = useState<{ pesan: string; kode: string; id: number } | null>(null)
    const hapusSedang = useRef(false)

    async function tambah(event: FormEvent) {
        event.preventDefault()
        if (kirimSedang.current) return
        kirimSedang.current = true
        setMengirim(true)
        setErrorField({})
        setGalatForm(null)
        setSukses(null)
        try {
            const baru = await api<Penugasan>('/penugasan', {
                method: 'POST',
                body: JSON.stringify({ penilai: penilai.trim(), kode_kelompok: kodeKelompok.trim(), komponen }),
            })
            setSukses(`Penilai ${baru.penilai} ditugaskan ke ${baru.kode_kelompok} (${baru.komponen}).`)
            setPenilai('')
            setKodeKelompok('')
            reload()
        } catch (e) {
            const galatApi = e instanceof ApiError ? e : new ApiError(0, 'KESALAHAN_SERVER', 'Terjadi kesalahan tak terduga')
            if (galatApi.status === 422) {
                const perField = detailPerField(galatApi)
                setErrorField(perField)
                if (Object.keys(perField).length === 0) setGalatForm(galatApi.message)
            } else {
                setGalatForm(pesanGalat(galatApi))
                if (galatApi.status === 409) reload() // data di layar mungkin sudah usang
            }
        } finally {
            kirimSedang.current = false
            setMengirim(false)
        }
    }

    async function hapus(id: number) {
        if (hapusSedang.current) return
        hapusSedang.current = true
        setMenghapusId(id)
        setGalatHapus(null)
        setSukses(null)
        try {
            await api<void>(`/penugasan/${id}`, { method: 'DELETE' })
            setKonfirmasiId(null)
            setSukses('Penugasan dicabut.')
            reload()
        } catch (e) {
            const galatApi = e instanceof ApiError ? e : new ApiError(0, 'KESALAHAN_SERVER', 'Terjadi kesalahan tak terduga')
            setKonfirmasiId(null)
            setGalatHapus({ pesan: pesanGalat(galatApi), kode: galatApi.kode, id })
            if (galatApi.status === 409 || galatApi.status === 404) reload()
        } finally {
            hapusSedang.current = false
            setMenghapusId(null)
        }
    }

    function pindahHalaman(nomor: number) {
        setParams((sebelumnya) => {
            const berikutnya = new URLSearchParams(sebelumnya)
            berikutnya.set('halaman', String(nomor))
            return berikutnya
        })
    }

    const totalHalaman = data ? Math.max(1, Math.ceil(data.total / data.per_halaman)) : 1
    const inputCls = 'mt-1 w-full rounded border px-3 py-2'
    const errId = (f: Field) => `penugasan-${f}-error`

    return (
        <section aria-labelledby="judul-penugasan" className="mb-8">
            <h2 id="judul-penugasan" className="mb-3 text-lg font-semibold">Penugasan Penilai</h2>

            <form onSubmit={tambah} noValidate aria-label="Tambah penugasan" className="mb-4 rounded-lg border bg-white shadow-kartu p-4">
                <div className="grid gap-3 sm:grid-cols-3">
                    <div>
                        <label htmlFor="penugasan-penilai" className="block text-sm font-medium">Penilai (identitas)</label>
                        <input
                            id="penugasan-penilai" value={penilai} placeholder="mis. RWS"
                            onChange={(e) => setPenilai(e.target.value)} className={inputCls}
                            aria-invalid={!!errorField.penilai} aria-describedby={errorField.penilai ? errId('penilai') : undefined}
                        />
                        {errorField.penilai && <p id={errId('penilai')} className="mt-1 text-sm text-red-700">{errorField.penilai}</p>}
                    </div>
                    <div>
                        <label htmlFor="penugasan-kelompok" className="block text-sm font-medium">Kode kelompok</label>
                        <input
                            id="penugasan-kelompok" value={kodeKelompok} placeholder="mis. CP-2026-1-01"
                            onChange={(e) => setKodeKelompok(e.target.value)} className={inputCls}
                            aria-invalid={!!errorField.kode_kelompok} aria-describedby={errorField.kode_kelompok ? errId('kode_kelompok') : undefined}
                        />
                        {errorField.kode_kelompok && <p id={errId('kode_kelompok')} className="mt-1 text-sm text-red-700">{errorField.kode_kelompok}</p>}
                    </div>
                    <div>
                        <label htmlFor="penugasan-komponen" className="block text-sm font-medium">Komponen</label>
                        <select
                            id="penugasan-komponen" value={komponen} onChange={(e) => setKomponen(e.target.value)} className={inputCls}
                            aria-invalid={!!errorField.komponen} aria-describedby={errorField.komponen ? errId('komponen') : undefined}
                        >
                            <option value="">Pilih komponen</option>
                            {daftarKomponen?.data.map((k) => <option key={k.kode} value={k.kode}>{k.nama}</option>)}
                        </select>
                        {errorField.komponen && <p id={errId('komponen')} className="mt-1 text-sm text-red-700">{errorField.komponen}</p>}
                        {errorKomponen && (
                            <p role="alert" className="mt-1 text-sm text-red-700">Daftar komponen tidak dapat dimuat: {errorKomponen.message}</p>
                        )}
                    </div>
                </div>
                {galatForm && <p role="alert" className="mt-3 rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-900">{galatForm}</p>}
                <button type="submit" disabled={mengirim} className="mt-3 rounded-lg bg-blue-700 px-4 py-2 text-white disabled:opacity-50">
                    {mengirim ? 'Menyimpan…' : 'Tambah penugasan'}
                </button>
            </form>

            {sukses && <p role="status" className="mb-3 rounded-lg border border-green-300 bg-green-50 p-2 text-sm text-green-900">{sukses}</p>}
            {galatHapus && (
                <div role="alert" className="mb-3 rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-900">
                    {galatHapus.pesan}
                    {galatHapus.kode === 'SEDANG_DIPROSES' && (
                        <button onClick={() => hapus(galatHapus.id)} className="ml-3 rounded-lg border border-red-400 px-2 py-1">Coba lagi</button>
                    )}
                </div>
            )}

            {error && data && <Galat error={error} onRetry={reload} />}
            {!data ? (
                memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null
            ) : data.data.length === 0 ? (
                <p className="rounded-lg border bg-white shadow-kartu p-6 text-center text-gray-700">Belum ada penugasan</p>
            ) : (
                <>
                    <div className="overflow-x-auto rounded-lg border bg-white shadow-kartu">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b bg-gray-100">
                                <tr>
                                    <th scope="col" className="p-2">Kelompok</th>
                                    <th scope="col" className="p-2">Komponen</th>
                                    <th scope="col" className="p-2">Penilai</th>
                                    <th scope="col" className="p-2">Peran</th>
                                    <th scope="col" className="p-2">Status</th>
                                    <th scope="col" className="p-2">Aksi</th>
                                </tr>
                            </thead>
                            <tbody>
                                {data.data.map((p) => (
                                    <tr key={p.id} className="border-b last:border-0">
                                        <td className="whitespace-nowrap p-2">{p.kode_kelompok}</td>
                                        <td className="p-2">{p.komponen}</td>
                                        <td className="p-2">{p.nama_penilai ?? p.penilai} ({p.penilai})</td>
                                        <td className="p-2">{p.peran_penilai}</td>
                                        <td className="p-2">{p.status_penilaian.replace('_', ' ')}</td>
                                        <td className="p-2">
                                            {konfirmasiId === p.id ? (
                                                <span className="flex gap-2">
                                                    <button
                                                        onClick={() => hapus(p.id)} disabled={menghapusId === p.id}
                                                        aria-label={`Ya, cabut penugasan ${p.penilai} pada ${p.kode_kelompok}`}
                                                        className="rounded-lg bg-red-700 px-2 py-1 text-white disabled:opacity-50"
                                                    >
                                                        {menghapusId === p.id ? 'Mencabut…' : 'Ya, cabut'}
                                                    </button>
                                                    <button onClick={() => setKonfirmasiId(null)} disabled={menghapusId === p.id} className="rounded-lg border px-2 py-1">Batal</button>
                                                </span>
                                            ) : (
                                                <button
                                                    onClick={() => { setGalatHapus(null); setKonfirmasiId(p.id) }}
                                                    aria-label={`Cabut penugasan ${p.penilai} pada ${p.kode_kelompok}`}
                                                    className="rounded-lg border border-red-400 px-2 py-1 text-red-800"
                                                >
                                                    Cabut
                                                </button>
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    <nav aria-label="Paginasi penugasan" className="mt-4 flex items-center gap-3 text-sm">
                        <button disabled={halaman <= 1} onClick={() => pindahHalaman(halaman - 1)} className="rounded-lg border px-3 py-1 disabled:opacity-50">Sebelumnya</button>
                        <span>Halaman {data.halaman} dari {totalHalaman}</span>
                        <button disabled={halaman >= totalHalaman} onClick={() => pindahHalaman(halaman + 1)} className="rounded-lg border px-3 py-1 disabled:opacity-50">Berikutnya</button>
                    </nav>
                </>
            )}
        </section>
    )
}
