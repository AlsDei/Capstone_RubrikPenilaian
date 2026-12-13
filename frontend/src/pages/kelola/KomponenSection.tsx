import { useRef, useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import type { KomponenItem, Paginated, RubrikRingkas } from '../../api/types'
import { Galat, Memuat } from '../../components/StateBox'
import { useFetch } from '../../hooks/useFetch'
import { bulat, detailString, inputCls, keApiError, type Galat422 } from './formUtil'

interface Baris { kode: string; nama: string; rubrik_id: string; bobot: string }

function validasi(b: Baris[]): Galat422 {
    const e: Galat422 = {}
    if (b.length < 1) e.komponen = 'minimal 1 komponen'
    let total = 0
    b.forEach((r, i) => {
        if (!r.kode.trim()) e[`komponen[${i}].kode`] = 'wajib diisi'
        if (!r.nama.trim()) e[`komponen[${i}].nama`] = 'wajib diisi'
        if (!r.rubrik_id) e[`komponen[${i}].rubrik_id`] = 'wajib diisi'
        const w = bulat(r.bobot)
        if (!(w >= 1 && w <= 100)) e[`komponen[${i}].bobot_komponen`] = 'harus bilangan bulat 1 sampai 100'
        else total += w
    })
    if (!e.komponen && b.length > 0 && total !== 100) e.komponen = `jumlah bobot_komponen harus tepat 100, saat ini ${total}`
    return e
}

function Editor({ awal, rubrik, onTersimpan }: { awal: KomponenItem[]; rubrik: RubrikRingkas[]; onTersimpan: () => void }) {
    const [baris, setBaris] = useState<Baris[]>(() =>
        awal.map((k) => ({ kode: k.kode, nama: k.nama, rubrik_id: String(k.rubrik_id), bobot: String(k.bobot_komponen) })))
    const [err, setErr] = useState<Galat422>({})
    const [galat, setGalat] = useState<string | null>(null)
    const [sukses, setSukses] = useState<string | null>(null)
    const [mengirim, setMengirim] = useState(false)
    const sedang = useRef(false)
    const total = baris.reduce((a, r) => a + (bulat(r.bobot) || 0), 0)

    const ubah = (i: number, k: keyof Baris, v: string) => setBaris((s) => s.map((r, j) => (j === i ? { ...r, [k]: v } : r)))
    const a11y = (k: string) => ({ 'aria-invalid': !!err[k], 'aria-describedby': err[k] ? `komp-err-${k}` : undefined })
    const pesan = (k: string) => err[k] ? <p id={`komp-err-${k}`} className="mt-1 text-sm text-red-700">{err[k]}</p> : null

    async function simpan(event: FormEvent) {
        event.preventDefault()
        if (sedang.current) return
        setSukses(null)
        setGalat(null)
        const lokal = validasi(baris)
        setErr(lokal)
        if (Object.keys(lokal).length > 0) return
        sedang.current = true
        setMengirim(true)
        try {
            await api<Paginated<KomponenItem>>('/komponen', {
                method: 'PUT',
                body: JSON.stringify({
                    komponen: baris.map((r) => ({ kode: r.kode.trim(), nama: r.nama.trim(), rubrik_id: Number(r.rubrik_id), bobot_komponen: bulat(r.bobot) })),
                }),
            })
            setSukses('Daftar komponen disimpan.')
            onTersimpan()
        } catch (e) {
            const g = keApiError(e)
            if (g.status === 422) {
                const d = detailString(g)
                setErr(d)
                if (Object.keys(d).length === 0) setGalat(g.message)
            } else if (g.status === 409 && g.kode === 'KOMPONEN_TERPAKAI') {
                setGalat('Ada komponen yang sudah dipakai penugasan atau penilaian sehingga tidak bisa dihapus, diganti rubriknya, atau diubah bobotnya.')
            } else if (g.status === 404) {
                setGalat('Rubrik yang dipilih tidak ditemukan.')
            } else {
                setGalat(g.status === 0 ? 'Tidak dapat terhubung ke server. Coba lagi.' : g.message)
            }
        } finally {
            sedang.current = false
            setMengirim(false)
        }
    }

    return (
        <form onSubmit={simpan} noValidate aria-label="Daftar komponen" className="rounded-lg border bg-white shadow-kartu p-4">
            {baris.map((r, i) => (
                <div key={i} className="mb-2 grid gap-2 rounded-lg border p-2 sm:grid-cols-[1fr_2fr_2fr_1fr_auto]">
                    <div>
                        <input aria-label={`Kode komponen ${i + 1}`} value={r.kode} onChange={(e) => ubah(i, 'kode', e.target.value)} className={inputCls} {...a11y(`komponen[${i}].kode`)} />
                        {pesan(`komponen[${i}].kode`)}
                    </div>
                    <div>
                        <input aria-label={`Nama komponen ${i + 1}`} value={r.nama} onChange={(e) => ubah(i, 'nama', e.target.value)} className={inputCls} {...a11y(`komponen[${i}].nama`)} />
                        {pesan(`komponen[${i}].nama`)}
                    </div>
                    <div>
                        <select aria-label={`Rubrik komponen ${i + 1}`} value={r.rubrik_id} onChange={(e) => ubah(i, 'rubrik_id', e.target.value)} className={inputCls} {...a11y(`komponen[${i}].rubrik_id`)}>
                            <option value="">Pilih rubrik</option>
                            {rubrik.map((x) => <option key={x.id} value={x.id}>{x.nama} (v{x.versi})</option>)}
                        </select>
                        {pesan(`komponen[${i}].rubrik_id`)}
                    </div>
                    <div>
                        <input aria-label={`Bobot komponen ${i + 1}`} inputMode="numeric" value={r.bobot} onChange={(e) => ubah(i, 'bobot', e.target.value)} className={inputCls} {...a11y(`komponen[${i}].bobot_komponen`)} />
                        {pesan(`komponen[${i}].bobot_komponen`)}
                    </div>
                    <button type="button" aria-label={`Hapus komponen ${i + 1}`} onClick={() => setBaris((s) => s.filter((_, j) => j !== i))} className="rounded-lg border px-2 py-1 text-sm">Hapus</button>
                </div>
            ))}
            <p className="text-sm">Jumlah bobot: {total} (harus 100)</p>
            {err.komponen && <p role="alert" className="mt-1 text-sm text-red-700">{err.komponen}</p>}
            {galat && <p role="alert" className="mt-2 rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-900">{galat}</p>}
            {sukses && <p role="status" className="mt-2 rounded-lg border border-green-300 bg-green-50 p-2 text-sm text-green-900">{sukses}</p>}
            <div className="mt-3 flex gap-2">
                <button type="button" onClick={() => setBaris((s) => [...s, { kode: '', nama: '', rubrik_id: '', bobot: '' }])} className="rounded-lg border px-3 py-1 text-sm">Tambah komponen</button>
                <button type="submit" disabled={mengirim} className="rounded-lg bg-blue-700 px-4 py-2 text-white disabled:opacity-50">{mengirim ? 'Menyimpan…' : 'Simpan komponen'}</button>
            </div>
        </form>
    )
}

export default function KomponenSection() {
    const komp = useFetch<Paginated<KomponenItem>>('/komponen?halaman=1&per_halaman=100')
    const rub = useFetch<Paginated<RubrikRingkas>>('/rubrik?halaman=1&per_halaman=100')
    const error = komp.error ?? rub.error
    return (
        <section aria-labelledby="judul-komponen" className="mb-8">
            <h2 id="judul-komponen" className="mb-3 text-lg font-semibold">Komponen dan Bobot</h2>
            {komp.data && rub.data ? (
                <Editor awal={komp.data.data} rubrik={rub.data.data} onTersimpan={komp.reload} />
            ) : error ? (
                <Galat error={error} onRetry={() => { komp.reload(); rub.reload() }} />
            ) : <Memuat />}
        </section>
    )
}
