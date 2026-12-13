import { Fragment, useRef, useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import { ApiError } from '../../api/errors'
import type { KriteriaInput, Paginated, Rubrik, RubrikRingkas } from '../../api/types'
import { Galat, Memuat } from '../../components/StateBox'
import { useFetch } from '../../hooks/useFetch'
import { bulat, detailString, inputCls, keApiError, type Galat422 } from './formUtil'

interface BarisKriteria { nama: string; bobot: string; cpmk: string; deskripsi: string }
interface IsiForm { id?: number; kode: string; nama: string; kriteria: BarisKriteria[] }

const barisKosong = (): BarisKriteria => ({ nama: '', bobot: '', cpmk: '', deskripsi: '' })

function validasi(f: IsiForm): Galat422 {
    const e: Galat422 = {}
    if (!f.kode.trim()) e.kode = 'wajib diisi'
    if (!f.nama.trim()) e.nama = 'wajib diisi'
    if (f.kriteria.length < 1) e.kriteria = 'minimal 1 kriteria'
    let total = 0
    f.kriteria.forEach((k, i) => {
        if (!k.nama.trim()) e[`kriteria[${i}].nama`] = 'wajib diisi'
        const b = bulat(k.bobot)
        if (!(b >= 1 && b <= 100)) e[`kriteria[${i}].bobot`] = 'harus bilangan bulat 1 sampai 100'
        else total += b
        const c = bulat(k.cpmk)
        if (!(c >= 1)) e[`kriteria[${i}].cpmk`] = 'wajib diisi, bilangan bulat minimal 1'
    })
    if (!e.kriteria && f.kriteria.length > 0 && total !== 100) e.kriteria = `jumlah bobot harus tepat 100, saat ini ${total}`
    return e
}

function FormRubrik({ awal, onSelesai, onBatal }: { awal: IsiForm; onSelesai: (pesan: string) => void; onBatal: () => void }) {
    const [f, setF] = useState<IsiForm>(awal)
    const [err, setErr] = useState<Galat422>({})
    const [galat, setGalat] = useState<ApiError | null>(null)
    const [mengirim, setMengirim] = useState(false)
    const sedang = useRef(false)
    const edit = awal.id !== undefined
    const total = f.kriteria.reduce((a, k) => a + (bulat(k.bobot) || 0), 0)

    function ubahBaris(i: number, kunci: keyof BarisKriteria, nilai: string) {
        setF((s) => ({ ...s, kriteria: s.kriteria.map((k, j) => (j === i ? { ...k, [kunci]: nilai } : k)) }))
    }

    async function kirim(event: FormEvent) {
        event.preventDefault()
        if (sedang.current) return
        const lokal = validasi(f)
        setErr(lokal)
        setGalat(null)
        if (Object.keys(lokal).length > 0) return
        sedang.current = true
        setMengirim(true)
        const body: { kode: string; nama: string; kriteria: KriteriaInput[] } = {
            kode: f.kode.trim(),
            nama: f.nama.trim(),
            kriteria: f.kriteria.map((k) => ({
                nama: k.nama.trim(), bobot: bulat(k.bobot), cpmk: bulat(k.cpmk),
                ...(k.deskripsi.trim() ? { deskripsi: k.deskripsi.trim() } : {}),
            })),
        }
        try {
            const hasil = edit
                ? await api<Rubrik>(`/rubrik/${awal.id}`, { method: 'PUT', body: JSON.stringify(body) })
                : await api<Rubrik>('/rubrik', { method: 'POST', body: JSON.stringify(body) })
            onSelesai(`Rubrik ${hasil.nama} (versi ${hasil.versi}) disimpan.`)
        } catch (e) {
            const g = keApiError(e)
            if (g.status === 422) {
                const d = detailString(g)
                setErr(d)
                if (Object.keys(d).length === 0) setGalat(g)
            } else if (g.status === 409 && g.kode === 'KODE_SUDAH_ADA') {
                setErr({ kode: 'kode rubrik sudah dipakai' })
            } else {
                setGalat(g)
            }
        } finally {
            sedang.current = false
            setMengirim(false)
        }
    }

    async function buatVersiBaru() {
        try {
            const baru = await api<Rubrik>(`/rubrik/${awal.id}/versi`, { method: 'POST' })
            onSelesai(`Versi ${baru.versi} dari ${baru.nama} dibuat.`)
        } catch (e) {
            setGalat(keApiError(e))
        }
    }

    const pesanGalat = galat?.status === 409 && galat.kode === 'RUBRIK_TERKUNCI'
        ? 'Rubrik ini sudah dipakai menilai sehingga tidak bisa diubah. Buat versi baru untuk mengubahnya.'
        : galat?.status === 404 ? 'Rubrik tidak ditemukan.'
            : galat?.status === 0 ? 'Tidak dapat terhubung ke server. Coba lagi.' : galat?.message
    const pesan = (k: string) => err[k] ? <p id={`rubrik-err-${k}`} className="mt-1 text-sm text-red-700">{err[k]}</p> : null
    const a11y = (k: string) => ({ 'aria-invalid': !!err[k], 'aria-describedby': err[k] ? `rubrik-err-${k}` : undefined })

    return (
        <form onSubmit={kirim} noValidate aria-label={edit ? 'Ubah rubrik' : 'Rubrik baru'} className="mb-4 rounded-lg border bg-white shadow-kartu p-4">
            <div className="grid gap-3 sm:grid-cols-2">
                <div>
                    <label htmlFor="rubrik-kode" className="block text-sm font-medium">Kode rubrik</label>
                    <input id="rubrik-kode" value={f.kode} disabled={edit} placeholder="mis. rubrik-laporan-akhir"
                        onChange={(e) => setF({ ...f, kode: e.target.value })} className={inputCls} {...a11y('kode')} />
                    {pesan('kode')}
                </div>
                <div>
                    <label htmlFor="rubrik-nama" className="block text-sm font-medium">Nama rubrik</label>
                    <input id="rubrik-nama" value={f.nama} onChange={(e) => setF({ ...f, nama: e.target.value })} className={inputCls} {...a11y('nama')} />
                    {pesan('nama')}
                </div>
            </div>

            <fieldset className="mt-4">
                <legend className="text-sm font-medium">Kriteria (jumlah bobot harus 100; saat ini {total})</legend>
                {f.kriteria.map((k, i) => (
                    <div key={i} className="mt-2 grid gap-2 rounded-lg border p-2 sm:grid-cols-[2fr_1fr_1fr_2fr_auto]">
                        <div>
                            <input aria-label={`Nama kriteria ${i + 1}`} value={k.nama} placeholder="Nama" onChange={(e) => ubahBaris(i, 'nama', e.target.value)} className={inputCls} {...a11y(`kriteria[${i}].nama`)} />
                            {pesan(`kriteria[${i}].nama`)}
                        </div>
                        <div>
                            <input aria-label={`Bobot kriteria ${i + 1}`} inputMode="numeric" value={k.bobot} placeholder="Bobot" onChange={(e) => ubahBaris(i, 'bobot', e.target.value)} className={inputCls} {...a11y(`kriteria[${i}].bobot`)} />
                            {pesan(`kriteria[${i}].bobot`)}
                        </div>
                        <div>
                            <input aria-label={`CPMK kriteria ${i + 1}`} inputMode="numeric" value={k.cpmk} placeholder="CPMK" onChange={(e) => ubahBaris(i, 'cpmk', e.target.value)} className={inputCls} {...a11y(`kriteria[${i}].cpmk`)} />
                            {pesan(`kriteria[${i}].cpmk`)}
                        </div>
                        <div>
                            <input aria-label={`Deskripsi kriteria ${i + 1}`} value={k.deskripsi} placeholder="Deskripsi (opsional)" onChange={(e) => ubahBaris(i, 'deskripsi', e.target.value)} className={inputCls} {...a11y(`kriteria[${i}].deskripsi`)} />
                            {pesan(`kriteria[${i}].deskripsi`)}
                        </div>
                        <button type="button" aria-label={`Hapus kriteria ${i + 1}`} onClick={() => setF((s) => ({ ...s, kriteria: s.kriteria.filter((_, j) => j !== i) }))} className="rounded-lg border px-2 py-1 text-sm">Hapus</button>
                    </div>
                ))}
                {err.kriteria && <p role="alert" className="mt-2 text-sm text-red-700">{err.kriteria}</p>}
                <button type="button" onClick={() => setF((s) => ({ ...s, kriteria: [...s.kriteria, barisKosong()] }))} className="mt-2 rounded-lg border px-3 py-1 text-sm">Tambah kriteria</button>
            </fieldset>

            {pesanGalat && (
                <p role="alert" className="mt-3 rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-900">
                    {pesanGalat}
                    {galat?.kode === 'RUBRIK_TERKUNCI' && (
                        <button type="button" onClick={buatVersiBaru} className="ml-3 rounded-lg border border-red-400 px-2 py-1">Buat versi baru</button>
                    )}
                </p>
            )}
            <div className="mt-3 flex gap-2">
                <button type="submit" disabled={mengirim} className="rounded-lg bg-blue-700 px-4 py-2 text-white disabled:opacity-50">{mengirim ? 'Menyimpan…' : 'Simpan rubrik'}</button>
                <button type="button" onClick={onBatal} className="rounded-lg border px-4 py-2">Batal</button>
            </div>
        </form>
    )
}

export default function RubrikSection() {
    const { data, error, memuat, reload } = useFetch<Paginated<RubrikRingkas>>('/rubrik?halaman=1&per_halaman=100')
    const [form, setForm] = useState<IsiForm | null>(null)
    const [sukses, setSukses] = useState<string | null>(null)
    const [galat, setGalat] = useState<string | null>(null)
    const [hapusId, setHapusId] = useState<number | null>(null)
    const [menghapus, setMenghapus] = useState(false)

    async function buka(id: number) {
        setGalat(null)
        try {
            const r = await api<Rubrik>(`/rubrik/${id}`)
            setForm({
                id: r.id, kode: r.kode, nama: r.nama,
                kriteria: r.kriteria.map((k) => ({ nama: k.nama, bobot: String(k.bobot), cpmk: String(k.cpmk), deskripsi: k.deskripsi ?? '' })),
            })
        } catch (e) {
            setGalat(keApiError(e).message)
        }
    }

    async function versiBaru(id: number) {
        setGalat(null)
        setSukses(null)
        try {
            const r = await api<Rubrik>(`/rubrik/${id}/versi`, { method: 'POST' })
            setSukses(`Versi ${r.versi} dari ${r.nama} dibuat.`)
            reload()
        } catch (e) {
            setGalat(keApiError(e).message)
        }
    }

    async function hapus(r: RubrikRingkas) {
        setGalat(null)
        setSukses(null)
        setMenghapus(true)
        try {
            await api<void>(`/rubrik/${r.id}`, { method: 'DELETE' })
            setSukses(`Rubrik ${r.nama} (versi ${r.versi}) dihapus.`)
            setHapusId(null)
            reload()
        } catch (e) {
            const g = keApiError(e)
            setHapusId(null)
            setGalat(
                g.kode === 'RUBRIK_TERKUNCI' ? 'Rubrik ini sudah dipakai menilai sehingga tidak bisa dihapus.'
                    : g.kode === 'RUBRIK_DIPAKAI' ? 'Rubrik ini masih dipakai komponen. Ganti rubrik pada komponen itu lebih dulu.'
                        : g.status === 404 ? 'Rubrik tidak ditemukan.'
                            : g.status === 0 ? 'Tidak dapat terhubung ke server. Coba lagi.' : g.message,
            )
            if (g.status === 404) reload()
        } finally {
            setMenghapus(false)
        }
    }

    function selesai(pesan: string) {
        setForm(null)
        setSukses(pesan)
        reload()
    }

    return (
        <section aria-labelledby="judul-rubrik" className="mb-8">
            <h2 id="judul-rubrik" className="mb-3 text-lg font-semibold">Rubrik</h2>
            {sukses && <p role="status" className="mb-3 rounded-lg border border-green-300 bg-green-50 p-2 text-sm text-green-900">{sukses}</p>}
            {galat && <p role="alert" className="mb-3 rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-900">{galat}</p>}
            {form ? (
                <FormRubrik key={form.id ?? 'baru'} awal={form} onSelesai={selesai} onBatal={() => setForm(null)} />
            ) : (
                <button onClick={() => { setSukses(null); setForm({ kode: '', nama: '', kriteria: [barisKosong()] }) }} className="mb-3 rounded-lg bg-blue-700 px-4 py-2 text-white">Rubrik baru</button>
            )}
            {!data ? (
                memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null
            ) : data.data.length === 0 ? (
                <p className="rounded-lg border bg-white shadow-kartu p-6 text-center text-gray-700">Belum ada rubrik</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border bg-white shadow-kartu">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b bg-gray-100">
                            <tr><th scope="col" className="p-2">Kode</th><th scope="col" className="p-2">Nama</th><th scope="col" className="p-2">Versi</th><th scope="col" className="p-2">Status</th><th scope="col" className="p-2">Aksi</th></tr>
                        </thead>
                        <tbody>
                            {data.data.map((r) => (
                                <Fragment key={r.id}>
                                <tr className="border-b last:border-0">
                                    <td className="p-2">{r.kode}</td>
                                    <td className="p-2">{r.nama}</td>
                                    <td className="p-2">{r.versi}</td>
                                    <td className="p-2">{r.terkunci ? 'Terkunci' : 'Dapat diubah'}</td>
                                    <td className="flex gap-2 p-2">
                                        <button onClick={() => buka(r.id)} aria-label={`Ubah rubrik ${r.kode} versi ${r.versi}`} className="rounded-lg border px-2 py-1">Ubah</button>
                                        <button onClick={() => versiBaru(r.id)} aria-label={`Buat versi baru dari ${r.kode} versi ${r.versi}`} className="rounded-lg border px-2 py-1">Versi baru</button>
                                        <button
                                            onClick={() => setHapusId(r.id)} disabled={r.terkunci}
                                            aria-label={`Hapus rubrik ${r.kode} versi ${r.versi}`}
                                            title={r.terkunci ? 'Rubrik terkunci tidak bisa dihapus' : undefined}
                                            className="rounded-lg border border-red-300 px-2 py-1 text-red-800 disabled:opacity-50"
                                        >Hapus</button>
                                    </td>
                                </tr>
                                {hapusId === r.id && (
                                    <tr className="border-b bg-red-50 last:border-0">
                                        <td colSpan={5} className="p-3">
                                            <div role="group" aria-label={`Konfirmasi hapus ${r.kode} versi ${r.versi}`} className="flex flex-wrap items-center gap-3 text-red-900">
                                                <span>Hapus rubrik {r.nama} (versi {r.versi})? Tindakan ini tidak dapat dibatalkan.</span>
                                                <button onClick={() => hapus(r)} disabled={menghapus} className="rounded-lg bg-red-700 px-3 py-1 text-white disabled:opacity-50">Ya, hapus</button>
                                                <button onClick={() => setHapusId(null)} disabled={menghapus} className="rounded-lg border border-red-400 px-3 py-1">Batal</button>
                                            </div>
                                        </td>
                                    </tr>
                                )}
                                </Fragment>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    )
}
