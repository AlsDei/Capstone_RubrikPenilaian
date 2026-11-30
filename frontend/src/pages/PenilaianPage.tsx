import { useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { api } from '../api/client'
import { ApiError } from '../api/errors'
import { useFetch } from '../hooks/useFetch'
import { Galat, Memuat } from '../components/StateBox'
import type { Penilaian, PenilaianInput } from '../api/types'

const skema = z.object({
    nilai: z.array(
        z.string().trim().refine((v) => v === '' || (/^\d{1,3}$/.test(v) && Number(v) <= 100), 'Isi bilangan bulat 0–100'),
    ),
    catatan: z.string().max(2000, 'Maksimal 2000 karakter'),
})
type FormVals = z.infer<typeof skema>

export default function PenilaianPage() {
    const { penugasanId } = useParams()
    const { data, error, memuat, reload } = useFetch<Penilaian>(`/penugasan/${penugasanId}/penilaian`)

    if (!data) return memuat ? <Memuat /> : error ? <Galat error={error} onRetry={reload} /> : null
    return <FormPenilaian data={data} penugasanId={penugasanId!} reload={reload} />
}

function FormPenilaian({ data, penugasanId, reload }: { data: Penilaian; penugasanId: string; reload: () => void }) {
    const kriteria = data.rubrik.kriteria
    const terkunci = data.status_komponen !== 'berjalan'
    const [galat, setGalat] = useState<string | null>(null)
    const [info, setInfo] = useState<string | null>(null)

    const {
        register, handleSubmit, setError,
        formState: { errors, isSubmitting },
    } = useForm<FormVals>({
        resolver: zodResolver(skema),
        defaultValues: {
            nilai: kriteria.map((k) => String(data.skor.find((s) => s.kriteria_id === k.id)?.nilai ?? '')),
            catatan: data.catatan ?? '',
        },
    })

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
                Kelompok {data.kode_kelompok} · Komponen {data.komponen} · Penilaianku: {data.status} · Komponen: {data.status_komponen}
            </p>
            {terkunci && (
                <p role="status" className="mb-4 rounded border border-amber-300 bg-amber-50 p-2 text-sm">
                    Komponen sudah final, nilai tidak dapat diubah.
                </p>
            )}
            <form noValidate className="space-y-4">
                {kriteria.map((k, i) => (
                    <div key={k.id} className="rounded border bg-white p-3">
                        <label htmlFor={`nilai-${k.id}`} className="block font-medium">
                            {k.nama} <span className="text-sm font-normal text-gray-600">(CPMK {k.cpmk}, bobot {k.bobot})</span>
                        </label>
                        <input
                            id={`nilai-${k.id}`} inputMode="numeric" disabled={terkunci}
                            aria-invalid={!!errors.nilai?.[i]} aria-describedby={`err-${k.id}`}
                            className="mt-2 w-28 rounded border px-3 py-2 disabled:bg-gray-100"
                            {...register(`nilai.${i}`)}
                        />
                        <p id={`err-${k.id}`} role="alert" className="mt-1 text-sm text-red-700">{errors.nilai?.[i]?.message}</p>
                    </div>
                ))}
                <div>
                    <label htmlFor="catatan" className="block font-medium">Catatan (opsional)</label>
                    <textarea id="catatan" rows={4} disabled={terkunci}
                        className="mt-1 w-full rounded border px-3 py-2 disabled:bg-gray-100" {...register('catatan')} />
                    {errors.catatan && <p role="alert" className="text-sm text-red-700">{errors.catatan.message}</p>}
                </div>
                {galat && <p role="alert" className="rounded border border-red-300 bg-red-50 p-2 text-sm text-red-800">{galat}</p>}
                {info && <p role="status" className="rounded border border-green-300 bg-green-50 p-2 text-sm text-green-800">{info}</p>}
                {!terkunci && (
                    <div className="flex flex-wrap gap-3">
                        <button type="button" disabled={isSubmitting}
                            onClick={handleSubmit((v) => proses('draf', v))}
                            className="rounded border px-4 py-2 disabled:opacity-50">Simpan draf</button>
                        <button type="button" disabled={isSubmitting}
                            onClick={handleSubmit((v) => proses('kirim', v))}
                            className="rounded bg-blue-700 px-4 py-2 text-white disabled:opacity-50">Kirim</button>
                    </div>
                )}
            </form>
        </section>
    )
}