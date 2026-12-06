import type { StatusKomponen } from '../api/types'

const LABEL: Record<StatusKomponen, string> = {
    berjalan: 'Berjalan',
    final: 'Final',
    dirilis: 'Dirilis',
}

const WARNA: Record<StatusKomponen, string> = {
    berjalan: 'bg-blue-100 text-blue-800',
    final: 'bg-amber-100 text-amber-900',
    dirilis: 'bg-green-100 text-green-800',
}

export default function StatusBadge({ status }: { status: StatusKomponen }) {
    return (
        <span className={`inline-flex rounded-full px-2 py-1 text-xs font-medium ${WARNA[status]}`}>
            {LABEL[status]}
        </span>
    )
}
