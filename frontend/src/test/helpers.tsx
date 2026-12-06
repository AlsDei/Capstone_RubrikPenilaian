import { render } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { routes } from '../router'
import { useSession } from '../store/session'

export function renderApp(path: string) {
    const router = createMemoryRouter(routes, { initialEntries: [path] })
    return render(<RouterProvider router={router} />)
}

export function loginSebagaiDosen() {
    useSession.getState().login({
        token: 'token-uji', identitas: 'DSN01', nama: 'Dosen Uji', peran: 'dosen',
        kode_kelompok: null, harus_ganti_password: false,
    })
}

export function loginSebagaiKoordinator() {
    useSession.getState().login({
        token: 'token-uji', identitas: 'KOOR01', nama: 'Koordinator Uji', peran: 'koordinator',
        kode_kelompok: null, harus_ganti_password: false,
    })
}

export function loginSebagaiMahasiswa() {
    useSession.getState().login({
        token: 'token-uji', identitas: 'MHS01', nama: 'Mahasiswa Uji', peran: 'mahasiswa',
        kode_kelompok: 'CP-2026-1-01', harus_ganti_password: false,
    })
}