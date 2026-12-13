import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { api } from '../api/client'
import { ApiError } from '../api/errors'
import { useSession } from '../store/session'
import type { LoginResponse } from '../api/types'

const skema = z
    .object({
        password_baru: z
            .string()
            .min(8, 'Minimal 8 karakter')
            .refine((v) => new TextEncoder().encode(v).length <= 72, 'Maksimal 72 byte'),
        konfirmasi: z.string(),
    })
    .refine((d) => d.password_baru === d.konfirmasi, {
        message: 'Konfirmasi tidak sama',
        path: ['konfirmasi'],
    })
type FormGanti = z.infer<typeof skema>

export default function GantiPasswordPage() {
    const login = useSession((s) => s.login)
    const logout = useSession((s) => s.logout)
    const [galat, setGalat] = useState<string | null>(null)

    const {
        register,
        handleSubmit,
        setError,
        formState: { errors, isSubmitting },
    } = useForm<FormGanti>({ resolver: zodResolver(skema) })

    async function onSubmit(data: FormGanti) {
        setGalat(null)
        try {
            const res = await api<LoginResponse>('/auth/ganti-password', {
                method: 'POST',
                body: JSON.stringify({ password_baru: data.password_baru }),
            })
            login(res) // token baru; RequireAuth lalu mengarahkan ke beranda
        } catch (e) {
            if (!(e instanceof ApiError)) return setGalat('Terjadi kesalahan tak terduga.')
            if (e.status === 409) {
                // TIDAK_PERLU_GANTI: sesi sudah tidak sinkron, minta login ulang
                logout()
                return
            }
            if (e.status === 422) {
                setError('password_baru', { message: 'Password minimal 8 karakter dan maksimal 72 byte' })
                return
            }
            setGalat(e.status === 0 ? 'Tidak dapat terhubung ke server. Coba lagi.' : 'Terjadi kesalahan pada server. Coba lagi.')
        }
    }

    return (
        <main className="flex min-h-screen items-center justify-center bg-gradient-to-b from-blue-50 to-gray-50 p-4">
        <div className="w-full max-w-sm rounded-2xl border bg-white p-8 shadow-kartu">
            <h1 className="mb-2 text-2xl font-semibold">Ganti kata sandi</h1>
            <p className="mb-6 text-sm text-gray-700">Kamu wajib mengganti kata sandi awal sebelum memakai aplikasi.</p>
            <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-4">
                <div>
                    <label htmlFor="password_baru" className="block text-sm font-medium">Kata sandi baru</label>
                    <input id="password_baru" type="password" autoComplete="new-password"
                        aria-invalid={!!errors.password_baru} className="mt-1 w-full rounded-lg border px-3 py-2.5"
                        {...register('password_baru')} />
                    {errors.password_baru && <p role="alert" className="mt-1 text-sm text-red-700">{errors.password_baru.message}</p>}
                </div>
                <div>
                    <label htmlFor="konfirmasi" className="block text-sm font-medium">Ulangi kata sandi baru</label>
                    <input id="konfirmasi" type="password" autoComplete="new-password"
                        aria-invalid={!!errors.konfirmasi} className="mt-1 w-full rounded-lg border px-3 py-2.5"
                        {...register('konfirmasi')} />
                    {errors.konfirmasi && <p role="alert" className="mt-1 text-sm text-red-700">{errors.konfirmasi.message}</p>}
                </div>
                {galat && <p role="alert" className="rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-800">{galat}</p>}
                <button type="submit" disabled={isSubmitting}
                    className="w-full rounded-lg bg-blue-700 px-4 py-2.5 font-medium text-white disabled:opacity-50">
                    {isSubmitting ? 'Memproses…' : 'Simpan'}
                </button>
            </form>
        </div>
        </main>
    )
}