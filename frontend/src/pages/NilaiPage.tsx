import { useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { NilaiKelompok } from '../api/types'
import { Galat, Informasi, Memuat } from '../components/StateBox'
import { useFetch } from '../hooks/useFetch'
import { useSession } from '../store/session'

function NilaiKelompokView({ kode, mahasiswa }: { kode: string; mahasiswa: boolean }) {
    const { data, error, memuat, reload } = useFetch<NilaiKelompok>(`/kelompok/${encodeURIComponent(kode)}/nilai`)
    if (memuat && !data) return <Memuat />
    if (error?.status === 403) {
        return (
            <Informasi judul="Nilai belum tersedia">
                {mahasiswa ? 'Nilai kelompok Anda belum dirilis. Cek kembali setelah koordinator merilisnya.' : 'Anda tidak berhak melihat nilai kelompok ini.'}
            </Informasi>
        )
    }
    if (error) return <Galat error={error} onRetry={reload} />
    if (!data) return null
    if (data.komponen.length === 0) return <Informasi judul="Nilai belum tersedia">Belum ada komponen yang dirilis untuk {kode}.</Informasi>
    return (
        <div className="space-y-4">
            <h2 className="text-lg font-semibold">{data.nama_kelompok ?? data.kode_kelompok} ({data.kode_kelompok})</h2>
            {data.komponen.map((k) => (
                <section key={k.kode} aria-label={k.nama} className="rounded-lg border bg-white shadow-kartu p-4">
                    <h3 className="font-medium">{k.nama} <span className="text-sm text-gray-600">(bobot {k.bobot_komponen}%)</span></h3>
                    <p className="mt-1">Nilai: <strong>{k.nilai_gabungan}</strong></p>
                    <table className="mt-2 w-full text-left text-sm">
                        <thead className="border-b bg-gray-100">
                            <tr><th scope="col" className="p-2">Kriteria</th><th scope="col" className="p-2">CPMK</th><th scope="col" className="p-2">Bobot</th><th scope="col" className="p-2">Nilai</th></tr>
                        </thead>
                        <tbody>
                            {k.kriteria.map((r) => (
                                <tr key={r.nama} className="border-b last:border-0">
                                    <td className="p-2">{r.nama}</td><td className="p-2">{r.cpmk}</td><td className="p-2">{r.bobot}</td><td className="p-2">{r.nilai_gabungan}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                    {k.catatan && k.catatan.length > 0 && (
                        <div className="mt-2 text-sm">
                            <p className="font-medium">Catatan</p>
                            <ul className="list-disc pl-5">{k.catatan.map((c, i) => <li key={i}>{c}</li>)}</ul>
                        </div>
                    )}
                </section>
            ))}
        </div>
    )
}

export default function NilaiPage() {
    const peran = useSession((s) => s.peran)
    const kodeSesi = useSession((s) => s.kodeKelompok)
    const [params, setParams] = useSearchParams()
    const [isian, setIsian] = useState(params.get('kelompok') ?? '')
    const mahasiswa = peran === 'mahasiswa'
    const kode = mahasiswa ? kodeSesi : params.get('kelompok')

    function cari(event: FormEvent) {
        event.preventDefault()
        const v = isian.trim()
        setParams(v ? { kelompok: v } : {})
    }

    return (
        <section>
            <h1 className="mb-4 text-xl font-semibold">Nilai Kelompok</h1>
            {!mahasiswa && (
                <form onSubmit={cari} aria-label="Pilih kelompok" className="mb-4 flex items-end gap-2">
                    <div>
                        <label htmlFor="nilai-kelompok" className="block text-sm font-medium">Kode kelompok</label>
                        <input id="nilai-kelompok" value={isian} onChange={(e) => setIsian(e.target.value)} placeholder="mis. CP-2026-1-01" className="mt-1 rounded-lg border px-3 py-2" />
                    </div>
                    <button type="submit" className="rounded-lg bg-blue-700 px-4 py-2 text-white">Tampilkan</button>
                </form>
            )}
            {kode ? (
                <NilaiKelompokView key={kode} kode={kode} mahasiswa={mahasiswa} />
            ) : mahasiswa ? (
                <Informasi judul="Kelompok tidak diketahui">Akun Anda belum terdaftar pada kelompok mana pun. Hubungi koordinator.</Informasi>
            ) : (
                <Informasi judul="Pilih kelompok">Masukkan kode kelompok untuk melihat nilainya.</Informasi>
            )}
        </section>
    )
}
