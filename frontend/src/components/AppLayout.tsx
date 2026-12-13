import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useSession } from '../store/session'
import type { Peran } from '../api/types'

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
            <header className="border-b bg-white">
                <div className="mx-auto flex max-w-5xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3">
                    <span className="font-semibold">Penilaian Capstone</span>
                    <nav aria-label="Menu utama" className="flex flex-wrap gap-4">
                        {peran &&
                            MENU[peran].map((m) => (
                                <NavLink
                                    key={m.to}
                                    to={m.to}
                                    className={({ isActive }) =>
                                        isActive ? 'font-medium text-blue-700 underline' : 'text-gray-700 hover:underline'
                                    }
                                >
                                    {m.label}
                                </NavLink>
                            ))}
                    </nav>
                    <div className="ml-auto flex items-center gap-3 text-sm">
                        <span>{nama} ({peran})</span>
                        <button onClick={keluar} className="rounded border px-3 py-1 hover:bg-gray-100">
                            Keluar
                        </button>
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-5xl p-4">
                <Outlet />
            </main>
        </div>
    )
}