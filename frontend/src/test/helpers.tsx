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