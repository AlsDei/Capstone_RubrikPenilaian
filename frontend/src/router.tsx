import { createHashRouter, type RouteObject } from 'react-router-dom'
import AppLayout from './components/appLayout'
import HomeRedirect from './components/homeRedirect'
import RequireAuth from './components/requireAuth'
import RequireRole from './components/requireRole'
import ErrorPage from './pages/errorPage'
import NotFoundPage from './pages/notfoundPage'
import Placeholder from './pages/placeholder'
import LoginPage from './pages/loginPage'
import GantiPasswordPage from './pages/gantipasswordPage'
import PenilaianPage from './pages/penilaianPage'
import TugasPage from './pages/tugasPage'

export const routes: RouteObject[] = [
    { path: '/login', element: <LoginPage />, errorElement: <ErrorPage /> },
    { path: '/ganti-password', element: <GantiPasswordPage /> },
    { path: '/tugas', element: <TugasPage /> },
    { path: '/penilaian/:penugasanId', element: <PenilaianPage /> },
    {
        element: <RequireAuth />,
        errorElement: <ErrorPage />,
        children: [
            { path: '/ganti-password', element: <Placeholder judul="Ganti Password" /> },
            {
                element: <AppLayout />,
                children: [
                    { index: true, element: <HomeRedirect /> },
                    {
                        element: <RequireRole peran={['dosen', 'mitra']} />,
                        children: [
                            { path: '/tugas', element: <Placeholder judul="Daftar Tugas" /> },
                            { path: '/penilaian/:penugasanId', element: <Placeholder judul="Pemasukan Nilai" /> },
                        ],
                    },
                    {
                        element: <RequireRole peran={['koordinator']} />,
                        children: [
                            { path: '/kelola', element: <Placeholder judul="Kelola Rubrik dan Penugasan" /> },
                            { path: '/status', element: <Placeholder judul="Status Komponen" /> },
                            { path: '/rekap', element: <Placeholder judul="Rekap Nilai" /> },
                        ],
                    },
                    {
                        element: <RequireRole peran={['mahasiswa', 'koordinator']} />,
                        children: [{ path: '/nilai', element: <Placeholder judul="Nilai Kelompok" /> }],
                    },
                    { path: '*', element: <NotFoundPage /> },
                ],
            },
        ],
    },
]

export const router = createHashRouter(routes)