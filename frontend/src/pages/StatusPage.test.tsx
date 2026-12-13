import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { delay, http, HttpResponse } from 'msw'
import { api } from '../api/client'
import { galat, mockDb } from '../mocks/handlers'
import { server } from '../mocks/server'
import { loginSebagaiDosen, loginSebagaiKoordinator, loginSebagaiMahasiswa, renderApp } from '../test/helpers'

afterEach(() => vi.restoreAllMocks())

async function bukaDetail(user: ReturnType<typeof userEvent.setup>, kodeKelompok: string) {
    const row = await screen.findByRole('row', { name: new RegExp(kodeKelompok) })
    await user.click(within(row).getByRole('link', { name: 'Detail' }))
    return row
}

describe('Status komponen', () => {
    it('menampilkan lima kelompok dan hanya menandai kalibrasi pada kelompok 01', async () => {
        loginSebagaiKoordinator()
        renderApp('/status')

        expect(await screen.findAllByRole('row')).toHaveLength(6)
        expect(screen.getAllByText('Perlu')).toHaveLength(1)
        expect(screen.getByRole('row', { name: /CP-2026-1-01/ })).toBeInTheDocument()
        expect(screen.getByRole('row', { name: /CP-2026-1-05/ })).toBeInTheDocument()
    })

    it('membuka detail menggulir layar ke panel detail dan menandai barisnya', async () => {
        const user = userEvent.setup()
        const gulir = vi.fn()
        Element.prototype.scrollIntoView = gulir
        loginSebagaiKoordinator()
        renderApp('/status')

        const row = await bukaDetail(user, 'CP-2026-1-01')
        await screen.findByRole('heading', { name: /Detail CP-2026-1-01/ })
        await waitFor(() => expect(gulir).toHaveBeenCalled())
        expect(row).toHaveClass('bg-blue-50')
    })

    it('filter kelompok yang tidak cocok menampilkan keadaan kosong', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')

        await user.type(await screen.findByLabelText('Kode kelompok'), 'TIDAK-ADA')
        expect(await screen.findByText('Tidak ada data yang cocok')).toBeInTheDocument()
    })

    it('membuka detail tidak ikut menyaring daftar berdasarkan komponen', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')

        await bukaDetail(user, 'CP-2026-1-01')
        expect(await screen.findByRole('heading', { name: /Detail CP-2026-1-01/ })).toBeInTheDocument()
        expect(screen.getByLabelText('Komponen')).toHaveValue('')
    })

    it('detail menampilkan nilai total persis dan keterangan nilai gabungan', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')

        await bukaDetail(user, 'CP-2026-1-01')
        expect(await screen.findByText('Nilai total penilai')).toBeInTheDocument()
        expect(screen.getByText('73.20')).toBeInTheDocument()
        expect(screen.getByText(/bisa berbeda beberapa perseratus/)).toBeInTheDocument()
    })

    it('semua aksi pada kelompok yang sudah dirilis ditolak dengan STATUS_TIDAK_VALID', async () => {
        loginSebagaiKoordinator()
        const path = '/hasil/CP-2026-1-05/user-requirement'

        for (const [aksi, init] of [
            ['finalisasi', { method: 'POST' }],
            ['buka-kembali', { method: 'POST', body: JSON.stringify({ alasan: 'Alasan yang cukup panjang' }) }],
            ['rilis', { method: 'POST' }],
        ] as const) {
            await expect(api(`${path}/${aksi}`, init)).rejects.toMatchObject({
                status: 409,
                kode: 'STATUS_TIDAK_VALID',
            })
        }
    })

    it('finalisasi kelompok 02 berhasil dan status menjadi Final', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')

        await bukaDetail(user, 'CP-2026-1-02')
        await user.click(await screen.findByRole('button', { name: 'Finalisasi' }))

        expect(await screen.findByRole('status')).toHaveTextContent('Komponen berhasil difinalisasi.')
        expect(mockDb.state.hasil.find((hasil) => hasil.kode_kelompok === 'CP-2026-1-02')?.status).toBe('final')
        await waitFor(() => expect(within(screen.getByRole('row', { name: /CP-2026-1-02/ })).getByText('Final')).toBeInTheDocument())
    })

    it('buka kembali menolak alasan 9 karakter dan menerima alasan valid', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')

        await bukaDetail(user, 'CP-2026-1-04')
        const pemicu = screen.getByRole('button', { name: 'Buka kembali' })
        await user.click(pemicu)
        const dialog = screen.getByRole('dialog')
        const alasan = within(dialog).getByLabelText('Alasan')
        expect(alasan).toHaveFocus()

        await user.type(alasan, '123456789')
        await user.click(within(dialog).getByRole('button', { name: 'Buka kembali' }))
        expect(await within(dialog).findByText('Alasan minimal 10 karakter.')).toBeInTheDocument()
        expect(mockDb.state.hasil.find((hasil) => hasil.kode_kelompok === 'CP-2026-1-04')?.status).toBe('final')

        await user.clear(alasan)
        await user.type(alasan, 'Koreksi skor penilai')
        await user.click(within(dialog).getByRole('button', { name: 'Buka kembali' }))
        expect(await screen.findByRole('status')).toHaveTextContent('Komponen berhasil dibuka kembali.')
        await waitFor(() => expect(within(screen.getByRole('row', { name: /CP-2026-1-04/ })).getByText('Berjalan')).toBeInTheDocument())
    })

    it('Escape menutup dialog dan mengembalikan fokus ke tombol pemicu', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-04')
        const pemicu = screen.getByRole('button', { name: 'Buka kembali' })
        await user.click(pemicu)

        await user.keyboard('{Escape}')

        expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
        expect(pemicu).toHaveFocus()
    })

    it('rilis dari status Final berhasil setelah konfirmasi', async () => {
        const user = userEvent.setup()
        vi.spyOn(window, 'confirm').mockReturnValue(true)
        loginSebagaiKoordinator()
        renderApp('/status')

        await bukaDetail(user, 'CP-2026-1-04')
        await user.click(screen.getByRole('button', { name: 'Rilis' }))

        expect(await screen.findByRole('status')).toHaveTextContent('Nilai berhasil dirilis.')
        await waitFor(() => expect(within(screen.getByRole('row', { name: /CP-2026-1-04/ })).getByText('Dirilis')).toBeInTheDocument())
        expect(window.confirm).toHaveBeenCalledOnce()
    })

    it.each([
        ['mahasiswa', loginSebagaiMahasiswa],
        ['dosen', loginSebagaiDosen],
    ])('%s tidak berhak membuka /status', async (_peran, login) => {
        login()
        renderApp('/status')
        expect(await screen.findByRole('heading', { name: 'Tidak berhak' })).toBeInTheDocument()
    })

    it('PERLU_KALIBRASI ditampilkan dan status tetap Berjalan', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-01')

        await user.click(await screen.findByRole('button', { name: 'Finalisasi' }))

        expect(await screen.findByRole('alert')).toHaveTextContent('Masih ada kriteria yang perlu kalibrasi')
        expect(mockDb.state.hasil.find((hasil) => hasil.kode_kelompok === 'CP-2026-1-01')?.status).toBe('berjalan')
        expect(within(screen.getByRole('row', { name: /CP-2026-1-01/ })).getByText('Berjalan')).toBeInTheDocument()
    })

    it('BELUM_LENGKAP ditampilkan untuk kelompok 03', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-03')

        await user.click(await screen.findByRole('button', { name: 'Finalisasi' }))

        expect(await screen.findByRole('alert')).toHaveTextContent('Penilai yang mengirim kurang dari minimum')
        expect(mockDb.state.hasil.find((hasil) => hasil.kode_kelompok === 'CP-2026-1-03')?.status).toBe('berjalan')
        expect(within(screen.getByRole('row', { name: /CP-2026-1-03/ })).getByText('Berjalan')).toBeInTheDocument()
    })

    it('STATUS_TIDAK_VALID memuat ulang detail dan daftar setelah status berubah', async () => {
        const user = userEvent.setup()
        server.use(
            http.post('*/api/v1/hasil/:kodeKelompok/:komponen/finalisasi', ({ params }) => {
                const hasil = mockDb.state.hasil.find((item) =>
                    item.kode_kelompok === params.kodeKelompok && item.komponen === params.komponen,
                )
                if (hasil) hasil.status = 'final'
                return galat(409, 'STATUS_TIDAK_VALID', 'Status komponen tidak valid untuk aksi ini')
            }),
        )
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-02')

        await user.click(await screen.findByRole('button', { name: 'Finalisasi' }))

        expect(await screen.findByRole('alert')).toHaveTextContent('Status komponen tidak valid')
        await waitFor(() => expect(within(screen.getByRole('row', { name: /CP-2026-1-02/ })).getByText('Final')).toBeInTheDocument())
        expect(await screen.findByRole('button', { name: 'Rilis' })).toBeInTheDocument()
    })

    it('BELUM_FINAL ditampilkan saat rilis ditolak dan status dimuat ulang', async () => {
        const user = userEvent.setup()
        vi.spyOn(window, 'confirm').mockReturnValue(true)
        server.use(
            http.post('*/api/v1/hasil/:kodeKelompok/:komponen/rilis', ({ params }) => {
                const hasil = mockDb.state.hasil.find((item) =>
                    item.kode_kelompok === params.kodeKelompok && item.komponen === params.komponen,
                )
                if (hasil) hasil.status = 'berjalan'
                return galat(409, 'BELUM_FINAL', 'Komponen belum final')
            }),
        )
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-04')

        await user.click(screen.getByRole('button', { name: 'Rilis' }))

        expect(await screen.findByRole('alert')).toHaveTextContent('Komponen belum final')
        await waitFor(() => expect(within(screen.getByRole('row', { name: /CP-2026-1-04/ })).getByText('Berjalan')).toBeInTheDocument())
    })

    it('SEDANG_DIPROSES menampilkan coba lagi dan menjaga alasan tetap terisi', async () => {
        const user = userEvent.setup()
        server.use(
            http.post('*/api/v1/hasil/:kodeKelompok/:komponen/buka-kembali', () =>
                galat(409, 'SEDANG_DIPROSES', 'Komponen sedang diproses.')),
        )
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-04')

        await user.click(screen.getByRole('button', { name: 'Buka kembali' }))
        const dialog = screen.getByRole('dialog')
        const alasan = within(dialog).getByLabelText('Alasan')
        await user.type(alasan, 'Koreksi skor penilai')
        await user.click(within(dialog).getByRole('button', { name: 'Buka kembali' }))

        expect(await screen.findByRole('alert')).toHaveTextContent('Silakan coba lagi.')
        expect(alasan).toHaveValue('Koreksi skor penilai')
        expect(dialog).toBeInTheDocument()
    })

    it('422 dari server dipetakan ke isian alasan', async () => {
        const user = userEvent.setup()
        server.use(
            http.post('*/api/v1/hasil/:kodeKelompok/:komponen/buka-kembali', () =>
                galat(422, 'VALIDASI_GAGAL', 'Alasan ditolak.', { alasan: 'Alasan tidak memenuhi kebijakan.' })),
        )
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-04')
        await user.click(screen.getByRole('button', { name: 'Buka kembali' }))
        const dialog = screen.getByRole('dialog')
        const alasan = within(dialog).getByLabelText('Alasan')
        await user.type(alasan, 'Alasan yang cukup panjang')
        await user.click(within(dialog).getByRole('button', { name: 'Buka kembali' }))

        expect(await within(dialog).findByText('Alasan tidak memenuhi kebijakan.')).toBeInTheDocument()
        expect(alasan).toHaveValue('Alasan yang cukup panjang')
    })

    it('klik cepat lima kali pada Finalisasi hanya mengirim satu permintaan', async () => {
        const user = userEvent.setup()
        let jumlahPermintaan = 0
        server.use(
            http.post('*/api/v1/hasil/:kodeKelompok/:komponen/finalisasi', async ({ params }) => {
                jumlahPermintaan += 1
                await delay(50)
                const hasil = mockDb.state.hasil.find((item) =>
                    item.kode_kelompok === params.kodeKelompok && item.komponen === params.komponen,
                )
                if (!hasil) return galat(404, 'TIDAK_DITEMUKAN', 'Hasil tidak ditemukan')
                hasil.status = 'final'
                return HttpResponse.json(hasil)
            }),
        )
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-02')
        const tombol = await screen.findByRole('button', { name: 'Finalisasi' })

        for (let i = 0; i < 5; i += 1) fireEvent.click(tombol)

        await screen.findByRole('status')
        expect(jumlahPermintaan).toBe(1)
    })

    it('klik cepat lima kali pada Buka kembali hanya mengirim satu permintaan', async () => {
        const user = userEvent.setup()
        let jumlahPermintaan = 0
        server.use(
            http.post('*/api/v1/hasil/:kodeKelompok/:komponen/buka-kembali', async () => {
                jumlahPermintaan += 1
                await delay(50)
            }),
        )
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-04')
        await user.click(screen.getByRole('button', { name: 'Buka kembali' }))
        const dialog = screen.getByRole('dialog')
        await user.type(within(dialog).getByLabelText('Alasan'), 'Koreksi skor penilai')
        const tombol = within(dialog).getByRole('button', { name: 'Buka kembali' })

        for (let i = 0; i < 5; i += 1) fireEvent.click(tombol)

        await screen.findByRole('status')
        expect(jumlahPermintaan).toBe(1)
    })

    it('klik cepat lima kali pada Rilis hanya mengirim satu permintaan', async () => {
        const user = userEvent.setup()
        vi.spyOn(window, 'confirm').mockReturnValue(true)
        let jumlahPermintaan = 0
        server.use(
            http.post('*/api/v1/hasil/:kodeKelompok/:komponen/rilis', async () => {
                jumlahPermintaan += 1
                await delay(50)
            }),
        )
        loginSebagaiKoordinator()
        renderApp('/status')
        await bukaDetail(user, 'CP-2026-1-04')
        const tombol = screen.getByRole('button', { name: 'Rilis' })

        for (let i = 0; i < 5; i += 1) fireEvent.click(tombol)

        await screen.findByRole('status')
        expect(jumlahPermintaan).toBe(1)
    })

    it('detail pilihan terbaru menang atas respons lambat dari pilihan sebelumnya', async () => {
        const user = userEvent.setup()
        server.use(
            http.get('*/api/v1/hasil/:kodeKelompok/:komponen', async ({ params }) => {
                const hasil = mockDb.state.hasil.find((item) =>
                    item.kode_kelompok === params.kodeKelompok && item.komponen === params.komponen,
                )
                if (params.kodeKelompok === 'CP-2026-1-01') await delay(100)
                return hasil ? HttpResponse.json(hasil) : galat(404, 'TIDAK_DITEMUKAN', 'Hasil tidak ditemukan')
            }),
        )
        loginSebagaiKoordinator()
        renderApp('/status')

        const row01 = await screen.findByRole('row', { name: /CP-2026-1-01/ })
        await user.click(within(row01).getByRole('link', { name: 'Detail' }))
        const row02 = await screen.findByRole('row', { name: /CP-2026-1-02/ })
        await user.click(within(row02).getByRole('link', { name: 'Detail' }))

        expect(await screen.findByRole('heading', { name: /Detail CP-2026-1-02/ })).toBeInTheDocument()
        await new Promise((resolve) => window.setTimeout(resolve, 150))
        expect(screen.queryByRole('heading', { name: /Detail CP-2026-1-01/ })).not.toBeInTheDocument()
    })
})
