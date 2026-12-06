import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { server } from '../mocks/server'
import { loginSebagaiKoordinator, loginSebagaiMahasiswa, renderApp } from '../test/helpers'
import { useSession } from '../store/session'

describe('Nilai Kelompok', () => {
    it('mahasiswa melihat nilai kelompoknya dari sesi', async () => {
        loginSebagaiMahasiswa()
        renderApp('/nilai')
        expect(await screen.findByText('80.40', { selector: 'strong' })).toBeInTheDocument()
        expect(screen.getByText('Pertahankan konsistensi desain.')).toBeInTheDocument()
        expect(screen.getByText(/CP-2026-1-01/)).toBeInTheDocument()
    })

    it('mahasiswa: belum dirilis (403) tampil sebagai informasi', async () => {
        useSession.getState().login({
            token: 't', identitas: 'MHS02', nama: 'Mhs', peran: 'mahasiswa', kode_kelompok: 'CP-2026-1-02', harus_ganti_password: false,
        })
        renderApp('/nilai')
        expect(await screen.findByText('Nilai belum tersedia')).toBeInTheDocument()
        expect(screen.getByText(/belum dirilis/)).toBeInTheDocument()
    })

    it('mahasiswa: komponen kosong tampil sebagai belum tersedia', async () => {
        server.use(http.get('*/api/v1/kelompok/:kode/nilai', () =>
            HttpResponse.json({ kode_kelompok: 'CP-2026-1-01', komponen: [] })))
        loginSebagaiMahasiswa()
        renderApp('/nilai')
        expect(await screen.findByText('Nilai belum tersedia')).toBeInTheDocument()
    })

    it('mahasiswa tanpa kelompok di sesi', async () => {
        useSession.getState().login({
            token: 't', identitas: 'MHS03', nama: 'Mhs', peran: 'mahasiswa', kode_kelompok: null, harus_ganti_password: false,
        })
        renderApp('/nilai')
        expect(await screen.findByText('Kelompok tidak diketahui')).toBeInTheDocument()
    })

    it('koordinator memilih kelompok, 404 untuk kelompok tak dikenal', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/nilai')
        expect(await screen.findByText('Pilih kelompok', { selector: 'p' })).toBeInTheDocument()

        await user.type(screen.getByLabelText('Kode kelompok'), 'CP-2026-1-01')
        await user.click(screen.getByRole('button', { name: 'Tampilkan' }))
        expect(await screen.findByText('80.40', { selector: 'strong' })).toBeInTheDocument()

        await user.clear(screen.getByLabelText('Kode kelompok'))
        await user.type(screen.getByLabelText('Kode kelompok'), 'CP-2026-1-99')
        await user.click(screen.getByRole('button', { name: 'Tampilkan' }))
        expect(await screen.findByRole('alert')).toHaveTextContent('Tidak ditemukan')
    })
})
