import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useSession } from '../store/session'

export default function RequireAuth() {
    const token = useSession((s) => s.token)
    const harusGanti = useSession((s) => s.harusGantiPassword)
    const location = useLocation()

    if (!token) {
        // simpan halaman asal supaya setelah login bisa kembali ke sana
        return <Navigate to="/login" replace state={{ from: location }} />
    }
    if (harusGanti && location.pathname !== '/ganti-password') {
        return <Navigate to="/ganti-password" replace />
    }
    if (!harusGanti && location.pathname === '/ganti-password') {
        return <Navigate to="/" replace /> // server akan menjawab 409 kalau tetap dipanggil
    }
    return <Outlet />
}