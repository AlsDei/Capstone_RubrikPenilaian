import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Navigate, useLocation } from 'react-router-dom'
import { api } from '../api/client'
import { ApiError } from '../api/errors'
import { useSession } from '../store/session'
import type { LoginResponse } from '../api/types'
import logo from '../assets/logo-lengkap.png'

const skema = z.object({
  identitas: z.string().trim().min(1, 'Identitas wajib diisi').max(64, 'Maksimal 64 karakter'),
  password: z
    .string()
    .min(1, 'Kata sandi wajib diisi')
    .refine((v) => new TextEncoder().encode(v).length <= 72, 'Maksimal 72 byte'),
})
type FormLogin = z.infer<typeof skema>

export default function LoginPage() {
  const token = useSession((s) => s.token)
  const harusGanti = useSession((s) => s.harusGantiPassword)
  const login = useSession((s) => s.login)
  const location = useLocation()
  const [galat, setGalat] = useState<string | null>(null)
  const [jeda, setJeda] = useState(false)

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<FormLogin>({ resolver: zodResolver(skema) })

  // Sudah login: arahkan ke halaman asal (atau beranda). Ini juga yang
  // memindahkan pengguna setelah login() berhasil.
  if (token) {
    const asal = (location.state as { from?: { pathname: string } } | null)?.from?.pathname
    return <Navigate to={harusGanti ? '/ganti-password' : (asal ?? '/')} replace />
  }

  async function onSubmit(data: FormLogin) {
    setGalat(null)
    try {
      const res = await api<LoginResponse>('/auth/login', {
        method: 'POST',
        body: JSON.stringify(data),
      })
      login(res)
    } catch (e) {
      if (!(e instanceof ApiError)) return setGalat('Terjadi kesalahan tak terduga.')
      if (e.status === 401) return setGalat('Identitas atau kata sandi salah.')
      if (e.status === 429) {
        setGalat('Terlalu banyak percobaan. Coba lagi beberapa saat lagi.')
        setJeda(true)
        setTimeout(() => setJeda(false), 15000)
        return
      }
      if (e.status === 422 && e.detail) {
        for (const [f, msg] of Object.entries(e.detail)) {
          if (f === 'identitas' || f === 'password') setError(f, { message: String(msg) })
        }
        return
      }
      setGalat(e.status === 0 ? 'Tidak dapat terhubung ke server. Coba lagi.' : 'Terjadi kesalahan pada server. Coba lagi.')
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-gradient-to-b from-blue-50 to-gray-50 p-4">
      <div className="w-full max-w-sm rounded-2xl border bg-white p-8 shadow-kartu">
        <img src={logo} alt="" className="mx-auto mb-4 h-24 w-auto" />
        <h1 className="mb-6 text-center text-2xl font-semibold">Masuk</h1>
        <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-4">
        <div>
          <label htmlFor="identitas" className="block text-sm font-medium">Identitas</label>
          <input
            id="identitas"
            autoComplete="username"
            aria-invalid={!!errors.identitas}
            className="mt-1 w-full rounded-lg border px-3 py-2.5"
            {...register('identitas')}
          />
          {errors.identitas && <p role="alert" className="mt-1 text-sm text-red-700">{errors.identitas.message}</p>}
        </div>
        <div>
          <label htmlFor="password" className="block text-sm font-medium">Kata sandi</label>
          <input
            id="password"
            type="password"
            autoComplete="current-password"
            aria-invalid={!!errors.password}
            className="mt-1 w-full rounded-lg border px-3 py-2.5"
            {...register('password')}
          />
          {errors.password && <p role="alert" className="mt-1 text-sm text-red-700">{errors.password.message}</p>}
        </div>
        {galat && <p role="alert" className="rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-800">{galat}</p>}
        <button
          type="submit"
          disabled={isSubmitting || jeda}
          className="w-full rounded-lg bg-blue-700 px-4 py-2.5 font-medium text-white shadow-sm disabled:opacity-50"
        >
          {isSubmitting ? 'Memproses…' : 'Masuk'}
        </button>
      </form>
      </div>
    </main>
  )
}