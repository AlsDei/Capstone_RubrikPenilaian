import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useSession } from '../store/session'
import type { Peran } from '../api/types'
import logoMark from '../assets/logo-mark.png'

const MENU: Record<Peran, { to: string; label: string }[]> = {
    dosen: [{ to: '/tugas', label: 'Tugas Saya' }],
    mitra: [{ to: '/tugas', label: 'Tugas Saya' }],
    koordinator: [
        { to: '/kelola', label: 'Kelola Rubrik' },
        { to: '/status', label: 'Status Komponen' },
        { to: '/rekap', label: 'Rekap Nilai' },
        { to: '/audit', label: 'Jejak Audit' },
        { to: '/nilai', label: 'Nilai Kelompok' },
    ],
    mahasiswa: [{ to: '/nilai', label: 'Nilai Kelompok' }],
}

export default function AppLayout() {
    const { nama, peran, logout } = useSession()
    const navigate = useNavigate()

    function keluar() {
        logout()
        navigate('/login', { replace: true })
    }

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900">
            <header className="sticky top-0 z-40 border-b bg-white/95 shadow-kartu backdrop-blur">
                <div className="h-1 bg-gradient-to-r from-blue-900 via-blue-500 to-amber-400" aria-hidden="true" />
                <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-2.5">
                    <span className="flex items-center gap-2.5 font-semibold text-blue-900">
                        <img src={logoMark} alt="" className="h-8 w-auto" />
                        Penilaian Capstone
                    </span>
                    <nav aria-label="Menu utama" className="flex flex-wrap gap-1">
                        {peran &&
                            MENU[peran].map((m) => (
                                <NavLink
                                    key={m.to}
                                    to={m.to}
                                    className={({ isActive }) =>
                                        `rounded-lg px-3 py-1.5 text-sm transition-colors ${
                                            isActive
                                                ? 'bg-blue-50 font-semibold text-blue-800'
                                                : 'text-gray-700 hover:bg-gray-100 hover:text-blue-900'
                                        }`
                                    }
                                >
                                    {m.label}
                                </NavLink>
                            ))}
                    </nav>
                    <div className="ml-auto flex items-center gap-3 text-sm">
                        <span className="text-gray-700">{nama} ({peran})</span>
                        <button onClick={keluar} className="rounded-lg border border-gray-300 px-3 py-1.5 font-medium text-blue-900">
                            Keluar
                        </button>
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-6xl px-4 py-6">
                <Outlet />
            </main>
        </div>
    )
}
