import { Navigate } from 'react-router-dom'
import { useSession } from '../store/session'

const BERANDA = { dosen: '/tugas', mitra: '/tugas', koordinator: '/status', mahasiswa: '/nilai' } as const

export default function HomeRedirect() {
    const peran = useSession((s) => s.peran)
    return <Navigate to={peran ? BERANDA[peran] : '/login'} replace />
}