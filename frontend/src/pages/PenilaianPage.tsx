import { useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useForm, type FieldPath } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { api } from '../api/client'
import { ApiError } from '../api/errors'
import RentangNilai from '../components/RentangNilai'
import { useFetch } from '../hooks/useFetch'
import { Galat, Memuat } from '../components/StateBox'
import type { Penilaian, PenilaianInput } from '../api/types'

const skema = z.object({
    nilai: z.array(
        z.string().trim().refine((v) => v === '' || (/^\d{1,3}$/.test(v) && Number(v) <= 100), 'Isi bilangan bulat 0–100'),
    ),
    catatan: z.string().max(2000, 'Maksimal 2000 karakter'),
})
const skemaDraf = z.object({ nilai: z.array(z.string()), catatan: z.string() })
type FormVals = z.infer<typeof skema>

function bacaDraf(key: string, fallback: FormVals): { values: FormVals; gagal: boolean } {
    try {
        const raw = sessionStorage.getItem(key)
        if (!raw) return { values: fallback, gagal: false }
        const parsed = skemaDraf.safeParse(JSON.parse(raw))
        if (parsed.success && parsed.data.nilai.length === fallback.nilai.length) {
            return { values: parsed.data, gagal: false }
        }
        sessionStorage.removeItem(key)
        return { values: fallback, gagal: false }
    } catch {
        return { values: fallback, gagal: true }
    }
}

export default function PenilaianPage() {
    const { penugasanId } = useParams()
    const { data, error, memuat, reload } = useFetch<Penilaian>(`/penugasan/${penugasanId}/penilaian`)

    if (!data) return memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null
    return <FormPenilaian key={penugasanId} data={data} penugasanId={penugasanId!} reload={reload} />
}

function FormPenilaian({ data, penugasanId, reload }: { data: Penilaian; penugasanId: string; reload: () => void }) {
    const kriteria = data.rubrik.kriteria
    const terkunci = data.status_komponen !== 'berjalan'
    const draftKey = `penilaian-draf:${penugasanId}`
    const nilaiServer: FormVals = {
        nilai: kriteria.map((k) => String(data.skor.find((s) => s.kriteria_id === k.id)?.nilai ?? '')),
        catatan: data.catatan ?? '',
    }
    const [drafAwal] = useState(() => bacaDraf(draftKey, nilaiServer))
    const [galat, setGalat] = useState<string | null>(
        drafAwal.gagal ? 'Draf lokal tidak dapat dibaca dari penyimpanan browser.' : null,
    )
    const [info, setInfo] = useState<string | null>(null)

    const {
        register, handleSubmit, setError, getValues,
        formState: { errors, isSubmitting },
    } = useForm<FormVals>({
        resolver: zodResolver(skema),
        defaultValues: drafAwal.values,
    })

    function simpanDrafLokal() {
        const parsed = skemaDraf.safeParse(getValues())
        if (!parsed.success) return
        try {
            sessionStorage.setItem(draftKey, JSON.stringify(parsed.data))
        } catch {
            setGalat('Draf lokal tidak dapat disimpan di penyimpanan browser.')
        }
    }

    function registerDenganDraf(name: FieldPath<FormVals>) {
        const field = register(name)
        return {
            ...field,
            onChange: (event: Parameters<typeof field.onChange>[0]) => {
                field.onChange(event)
                simpanDrafLokal()
            },
        }
    }

    async function proses(mode: 'draf' | 'kirim', v: FormVals) {
        setGalat(null)
        setInfo(null)
        const skor = kriteria.flatMap((k, i) => (v.nilai[i] === '' ? [] : [{ kriteria_id: k.id, nilai: Number(v.nilai[i]) }]))
        if (mode === 'kirim' && skor.length !== kriteria.length) {
            kriteria.forEach((_, i) => {
                if (v.nilai[i] === '') setError(`nilai.${i}`, { message: 'Wajib diisi sebelum dikirim' })
            })
            return
        }
        const body: PenilaianInput = { skor, catatan: v.catatan }
        try {
            await api<Penilaian>(
                mode === 'draf' ? `/penugasan/${penugasanId}/penilaian` : `/penugasan/${penugasanId}/penilaian/kirim`,
                { method: mode === 'draf' ? 'PUT' : 'POST', body: JSON.stringify(body) },
            )
            try {
                sessionStorage.removeItem(draftKey)
            } catch {
                setGalat('Tersimpan di server, tetapi draf lokal tidak dapat dihapus dari browser.')
            }
            setInfo(mode === 'draf' ? 'Draf tersimpan.' : 'Penilaian terkirim.')
            reload()
        } catch (e) {
            if (!(e instanceof ApiError)) return setGalat('Terjadi kesalahan tak terduga.')
            if (e.status === 409) {
                setGalat(e.kode === 'SEDANG_DIPROSES' ? `${e.message} Silakan coba lagi.` : e.message)
                if (e.kode === 'NILAI_TERKUNCI') reload() // status dimuat ulang, form jadi hanya-baca
                return
            }
            setGalat(e.status === 0 ? 'Tidak dapat terhubung ke server. Isianmu tidak hilang, coba lagi.' : e.message)
        }
    }

    return (
        <section>
            <Link to="/tugas" className="text-sm text-blue-700 underline">← Kembali ke daftar tugas</Link>
            <h1 className="mb-1 mt-2 text-xl font-semibold">Pemasukan Nilai</h1>
            <p className="mb-4 text-sm text-gray-700">
                Kelompok {data.kode_kelompok} · Komponen {data.komponen} · Penilaianku: {data.status} · Komponen: {data.status_komponen} · Nilai totalku: {data.nilai_total ?? '—'}
            </p>
            {terkunci && (
                <p role="status" className="mb-4 rounded-lg border border-amber-300 bg-amber-50 p-2 text-sm">
                    Komponen sudah final, nilai tidak dapat diubah.
                </p>
            )}
            <form noValidate className="space-y-4">
                <div className="overflow-x-auto rounded-lg border bg-white shadow-kartu">
                    <table className="w-full text-left text-sm">
                        <caption className="sr-only">Skor setiap kriteria</caption>
                        <thead className="border-b bg-gray-100">
                            <tr>
                                <th scope="col" className="p-2">Kriteria</th>
                                <th scope="col" className="p-2">Rentang</th>
                                <th scope="col" className="p-2">Nilai</th>
                            </tr>
                        </thead>
                        <tbody>
                            {kriteria.map((k, i) => (
                                <tr key={k.id} className="border-b align-top last:border-0">
                                    <td className="p-2 align-middle">
                                        <label htmlFor={`nilai-${k.id}`} className="block font-medium">{k.nama}</label>
                                        <span className="text-xs text-gray-600">CPMK {k.cpmk}, bobot {k.bobot}</span>
                                    </td>
                                    <td className="p-2 text-gray-700"><RentangNilai teks={k.deskripsi} /></td>
                                    <td className="p-2 align-middle">
                                        <input
                                            id={`nilai-${k.id}`} inputMode="numeric" disabled={terkunci}
                                            aria-invalid={!!errors.nilai?.[i]} aria-describedby={`err-${k.id}`}
                                            className="w-28 rounded-lg border px-3 py-2 disabled:bg-gray-100"
                                            {...registerDenganDraf(`nilai.${i}`)}
                                        />
                                        <p id={`err-${k.id}`} role="alert" className="mt-1 text-sm text-red-700">{errors.nilai?.[i]?.message}</p>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                <div>
                    <label htmlFor="catatan" className="block font-medium">Catatan (opsional)</label>
                    <textarea id="catatan" rows={4} disabled={terkunci}
                        className="mt-1 w-full rounded-lg border px-3 py-2 disabled:bg-gray-100" {...registerDenganDraf('catatan')} />
                    {errors.catatan && <p role="alert" className="text-sm text-red-700">{errors.catatan.message}</p>}
                </div>
                {galat && <p role="alert" className="rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-800">{galat}</p>}
                {info && <p role="status" className="rounded-lg border border-green-300 bg-green-50 p-2 text-sm text-green-800">{info}</p>}
                {!terkunci && (
                    <div className="flex flex-wrap gap-3">
                        <button type="button" disabled={isSubmitting}
                            onClick={handleSubmit((v) => proses('draf', v))}
                            className="rounded-lg border px-4 py-2 disabled:opacity-50">Simpan draf</button>
                        <button type="button" disabled={isSubmitting}
                            onClick={handleSubmit((v) => proses('kirim', v))}
                            className="rounded-lg bg-blue-700 px-4 py-2 text-white disabled:opacity-50">Kirim</button>
                    </div>
                )}
            </form>
        </section>
    )
}