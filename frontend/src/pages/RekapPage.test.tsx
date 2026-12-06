import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { mockDb } from '../mocks/handlers'
import { server } from '../mocks/server'
import { loginSebagaiKoordinator, loginSebagaiDosen, renderApp } from '../test/helpers'

afterEach(() => {
    vi.restoreAllMocks()
    Reflect.deleteProperty(URL, 'createObjectURL')
    Reflect.deleteProperty(URL, 'revokeObjectURL')
})

describe('Rekap nilai', () => {
    it('menampilkan rekap per kelompok tanpa kolom NRP', async () => {
        loginSebagaiKoordinator()
        renderApp('/rekap')

        expect(await screen.findByText('Kelompok CP-2026-1-02')).toBeInTheDocument()
        expect(screen.getAllByRole('row')).toHaveLength(4)
        expect(screen.getAllByText('82.50')).toHaveLength(2)
        expect(screen.getByRole('columnheader', { name: 'user-requirement' })).toBeInTheDocument()
        expect(screen.queryByRole('columnheader', { name: 'NRP' })).not.toBeInTheDocument()
    })

    it('berpindah ke tingkat mahasiswa menampilkan kolom NRP dan nama', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/rekap')

        await screen.findByText('Kelompok CP-2026-1-02')
        await user.selectOptions(screen.getByLabelText('Tingkat'), 'mahasiswa')

        expect(await screen.findByRole('columnheader', { name: 'NRP' })).toBeInTheDocument()
        expect(screen.getByText('5000240001')).toBeInTheDocument()
        expect(screen.getByText('Mahasiswa 2')).toBeInTheDocument()
    })

    it('409 BELUM_LENGKAP tampil sebagai informasi yang jelas, bukan galat umum', async () => {
        mockDb.rekapBelumLengkap()
        loginSebagaiKoordinator()
        renderApp('/rekap')

        expect(await screen.findByText('Rekap belum dapat ditampilkan')).toBeInTheDocument()
        expect(screen.getByText(/semua kelompok dan semua komponen berstatus final/)).toBeInTheDocument()
        expect(within(screen.getByRole('status')).getByRole('link', { name: 'Status Komponen' })).toHaveAttribute('href', '/status')
        expect(screen.queryByRole('button', { name: 'Coba lagi' })).not.toBeInTheDocument()
        expect(screen.queryByText('Terjadi kesalahan')).not.toBeInTheDocument()
        expect(screen.getByRole('button', { name: 'Unduh CSV' })).toBeDisabled()
    })

    it('BELUM_FINAL diperlakukan sama dengan BELUM_LENGKAP', async () => {
        server.use(http.get('*/api/v1/rekap', () =>
            HttpResponse.json({ error: { kode: 'BELUM_FINAL', pesan: 'belum final' } }, { status: 409 })))
        loginSebagaiKoordinator()
        renderApp('/rekap')

        expect(await screen.findByText('Rekap belum dapat ditampilkan')).toBeInTheDocument()
    })

    it('Unduh CSV meminta format=csv sesuai tingkat dan kirim ganda hanya sekali', async () => {
        const urlDiminta: string[] = []
        server.use(http.get('*/api/v1/rekap', ({ request }) => {
            const url = new URL(request.url)
            if (url.searchParams.get('format') !== 'csv') {
                return HttpResponse.json({ data: [], halaman: 1, per_halaman: 20, total: 0 })
            }
            urlDiminta.push(request.url)
            return new HttpResponse('a,b\n1,2\n', {
                headers: { 'Content-Type': 'text/csv', 'Content-Disposition': 'attachment; filename="rekap-mahasiswa.csv"' },
            })
        }))
        const buat = vi.fn(() => 'blob:uji')
        const cabut = vi.fn()
        Object.defineProperty(URL, 'createObjectURL', { configurable: true, value: buat })
        Object.defineProperty(URL, 'revokeObjectURL', { configurable: true, value: cabut })
        vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

        loginSebagaiKoordinator()
        renderApp('/rekap?tingkat=mahasiswa')

        const tombol = await screen.findByRole('button', { name: 'Unduh CSV' })
        fireEvent.click(tombol)
        fireEvent.click(tombol)
        fireEvent.click(tombol)

        await waitFor(() => expect(buat).toHaveBeenCalled())
        expect(urlDiminta).toHaveLength(1)
        expect(urlDiminta[0]).toContain('tingkat=mahasiswa')
        expect(urlDiminta[0]).toContain('format=csv')
    })

    it('409 saat mengunduh menampilkan pesan belum lengkap', async () => {
        const user = userEvent.setup()
        server.use(http.get('*/api/v1/rekap', ({ request }) => {
            if (new URL(request.url).searchParams.get('format') === 'csv') {
                return HttpResponse.json({ error: { kode: 'BELUM_LENGKAP', pesan: 'belum' } }, { status: 409 })
            }
            return HttpResponse.json({ data: [], halaman: 1, per_halaman: 20, total: 0 })
        }))
        loginSebagaiKoordinator()
        renderApp('/rekap')

        await user.click(await screen.findByRole('button', { name: 'Unduh CSV' }))
        expect(await screen.findByText('Rekap belum dapat ditampilkan')).toBeInTheDocument()
    })

    it('dosen tidak boleh membuka /rekap', async () => {
        loginSebagaiDosen()
        renderApp('/rekap')
        expect(screen.queryByRole('heading', { name: 'Rekap Nilai' })).not.toBeInTheDocument()
    })
})
