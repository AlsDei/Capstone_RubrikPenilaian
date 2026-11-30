import { describe, expect, it } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http } from 'msw'
import { server } from '../mocks/server'
import { galat, mockDb } from '../mocks/handlers'
import { loginSebagaiDosen, renderApp } from '../test/helpers'

describe('Pemasukan nilai', () => {
    it('alur inti: simpan draf lalu kirim', async () => {
        const user = userEvent.setup()
        loginSebagaiDosen()
        renderApp('/penilaian/1')

        await user.type(await screen.findByLabelText(/Identifikasi masalah/), '80')
        await user.type(screen.getByLabelText(/User story/), '75')
        await user.type(screen.getByLabelText(/Desain solusi/), '90')

        await user.click(screen.getByRole('button', { name: 'Simpan draf' }))
        expect(await screen.findByText('Draf tersimpan.')).toBeInTheDocument()

        await user.click(screen.getByRole('button', { name: 'Kirim' }))
        expect(await screen.findByText('Penilaian terkirim.')).toBeInTheDocument()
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