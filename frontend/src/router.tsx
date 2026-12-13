import { createHashRouter, type RouteObject } from 'react-router-dom'
import AppLayout from './components/AppLayout'
import HomeRedirect from './components/HomeRedirect'
import RequireAuth from './components/RequireAuth'
import RequireRole from './components/RequireRole'
import ErrorPage from './pages/ErrorPage'
import NotFoundPage from './pages/NotFoundPage'
import AuditPage from './pages/AuditPage'
import KelolaPage from './pages/KelolaPage'
import NilaiPage from './pages/NilaiPage'
import RekapPage from './pages/RekapPage'
import LoginPage from './pages/LoginPage'
import GantiPasswordPage from './pages/GantiPasswordPage'
import PenilaianPage from './pages/PenilaianPage'
import StatusPage from './pages/StatusPage'
import TugasPage from './pages/TugasPage'

export const routes: RouteObject[] = [
    { path: '/login', element: <LoginPage />, errorElement: <ErrorPage /> },
    {
        element: <RequireAuth />,
        errorElement: <ErrorPage />,
        children: [
            { path: '/ganti-password', element: <GantiPasswordPage /> },
            {
                element: <AppLayout />,
                children: [
                    { index: true, element: <HomeRedirect /> },
                    {
                        element: <RequireRole peran={['dosen', 'mitra']} />,
                        children: [
                            { path: '/tugas', element: <TugasPage /> },
                            { path: '/penilaian/:penugasanId', element: <PenilaianPage /> },
                        ],
                    },
                    {
                        element: <RequireRole peran={['koordinator']} />,
                        children: [
                            { path: '/kelola', element: <KelolaPage /> },
                            { path: '/status', element: <StatusPage /> },
                            { path: '/rekap', element: <RekapPage /> },
                            { path: '/audit', element: <AuditPage /> },
                        ],
                    },
                    {
                        element: <RequireRole peran={['mahasiswa', 'koordinator']} />,
                        children: [{ path: '/nilai', element: <NilaiPage /> }],
                    },
                    { path: '*', element: <NotFoundPage /> },
                ],
            },
        ],
    },
]

export const router = createHashRouter(routes)