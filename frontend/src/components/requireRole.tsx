import { Outlet } from 'react-router-dom'
import { useSession } from '../store/session'
import type { Peran } from '../api/types'
import ForbiddenPage from '../pages/forbiddenPage'

export default function RequireRole({ peran }: { peran: Peran[] }) {
    const peranSaya = useSession((s) => s.peran)
    if (!peranSaya || !peran.includes(peranSaya)) return <ForbiddenPage />
    return <Outlet />
}