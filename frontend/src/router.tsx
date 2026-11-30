import { createHashRouter, type RouteObject } from 'react-router-dom'
import AppLayout from './components/AppLayout'
import HomeRedirect from './components/HomeRedirect'
import RequireAuth from './components/RequireAuth'
import RequireRole from './components/RequireRole'
import ErrorPage from './pages/ErrorPage'
import NotFoundPage from './pages/NotFoundPage'
import Placeholder from './pages/Placeholder'
import LoginPage from './pages/LoginPage'
import GantiPasswordPage from './pages/GantiPasswordPage'
import PenilaianPage from './pages/PenilaianPage'
import TugasPage from './pages/TugasPage'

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