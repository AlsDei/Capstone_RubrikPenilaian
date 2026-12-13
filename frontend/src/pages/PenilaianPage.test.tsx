import { describe, expect, it } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { delay, http } from 'msw'
import { server } from '../mocks/server'
import { galat, mockDb } from '../mocks/handlers'
import { loginSebagaiDosen, renderApp } from '../test/helpers'

describe('Pemasukan nilai', () => {
    it('menampilkan deskriptor rentang A–E pada kolom Rentang', async () => {
        loginSebagaiDosen()
        renderApp('/penilaian/1')

        expect(await screen.findByRole('columnheader', { name: 'Rentang' })).toBeInTheDocument()
        expect(screen.getByText(/A: 85–100, B: 70–84/)).toBeInTheDocument()
    })

    it('memulihkan isian setelah sesi berakhir dengan 401', async () => {
        const user = userEvent.setup()
        loginSebagaiDosen()
        const app = renderApp('/penilaian/1')

        await user.type(await screen.findByLabelText(/Identifikasi masalah/), '80')
        await user.type(screen.getByLabelText(/User story/), '75')
        server.use(
            http.put('*/api/v1/penugasan/1/penilaian', () => galat(401, 'TIDAK_TERAUTENTIKASI', 'Sesi berakhir.')),
        )
        await user.click(screen.getByRole('button', { name: 'Simpan draf' }))

        expect(await screen.findByRole('heading', { name: 'Masuk' })).toBeInTheDocument()
        expect(sessionStorage.getItem('penilaian-draf:1')).toContain('"80"')

        loginSebagaiDosen()
        app.unmount()
        renderApp('/penilaian/1')
        expect(await screen.findByLabelText(/Identifikasi masalah/)).toHaveValue('80')
        expect(screen.getByLabelText(/User story/)).toHaveValue('75')
    })

    it('nilai_total: kosong sebelum kirim, tampil persis setelah kirim', async () => {
        const user = userEvent.setup()
        loginSebagaiDosen()
        renderApp('/penilaian/1')

        expect(await screen.findByText(/Nilai totalku: —/)).toBeInTheDocument()
        await user.type(screen.getByLabelText(/Identifikasi masalah/), '80')
        await user.type(screen.getByLabelText(/User story/), '75')
        await user.type(screen.getByLabelText(/Desain solusi/), '90')
        await user.click(screen.getByRole('button', { name: 'Kirim' }))

        expect(await screen.findByText(/Nilai totalku: 82\.60/)).toBeInTheDocument()
        expect(sessionStorage.getItem('penilaian-draf:1')).toBeNull()
    })

    it('alur inti: simpan draf lalu kirim', async () => {
        const user = userEvent.setup()
        loginSebagaiDosen()
        renderApp('/penilaian/1')

        await user.type(await screen.findByLabelText(/Identifikasi masalah/), '80')
        await user.type(screen.getByLabelText(/User story/), '75')
        await user.type(screen.getByLabelText(/Desain solusi/), '90')

        await user.click(screen.getByRole('button', { name: 'Simpan draf' }))
        expect(await screen.findByText('Draf tersimpan.')).toBeInTheDocument()
        expect(sessionStorage.getItem('penilaian-draf:1')).toBeNull()

        await user.click(screen.getByRole('button', { name: 'Kirim' }))
        expect(await screen.findByText('Penilaian terkirim.')).toBeInTheDocument()
    })

    it('klik cepat lima kali pada Kirim hanya mengirim satu permintaan', async () => {
        const user = userEvent.setup()
        let jumlahPermintaan = 0
        server.use(
            http.post('*/api/v1/penugasan/1/penilaian/kirim', async () => {
                jumlahPermintaan += 1
                await delay(50)
            }),
        )
        loginSebagaiDosen()
        renderApp('/penilaian/1')
        await user.type(await screen.findByLabelText(/Identifikasi masalah/), '80')
        await user.type(screen.getByLabelText(/User story/), '75')
        await user.type(screen.getByLabelText(/Desain solusi/), '90')
        const tombol = screen.getByRole('button', { name: 'Kirim' })

        for (let i = 0; i < 5; i += 1) fireEvent.click(tombol)

        expect(await screen.findByText('Penilaian terkirim.')).toBeInTheDocument()
        expect(jumlahPermintaan).toBe(1)
    })

    it('kasus galat 409 NILAI_TERKUNCI: pesan tampil, status dimuat ulang, isian hanya-baca', async () => {
        const user = userEvent.setup()
        loginSebagaiDosen()
        renderApp('/penilaian/1')

        // Finalisasi "menang" tepat sebelum penilai menyimpan.
        server.use(
            http.put('*/api/v1/penugasan/1/penilaian', () => {
                mockDb.finalkan(1)
                return galat(409, 'NILAI_TERKUNCI', 'Nilai sudah dikunci oleh finalisasi.')
            }),
        )

        const input = await screen.findByLabelText(/Identifikasi masalah/)
        await user.type(input, '70')
        await user.click(screen.getByRole('button', { name: 'Simpan draf' }))

        expect(await screen.findByText('Nilai sudah dikunci oleh finalisasi.')).toBeInTheDocument()
        await waitFor(() => expect(screen.getByLabelText(/Identifikasi masalah/)).toBeDisabled())
        expect(screen.getByText(/Komponen sudah final/)).toBeInTheDocument()
        expect(screen.queryByRole('button', { name: 'Kirim' })).not.toBeInTheDocument()
    })
})