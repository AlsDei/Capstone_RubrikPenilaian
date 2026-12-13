import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { loginSebagaiDosen, loginSebagaiKoordinator, renderApp } from '../test/helpers'

describe('Jejak audit', () => {
    it('koordinator melihat daftar jejak audit', async () => {
        loginSebagaiKoordinator()
        renderApp('/audit')

        expect(await screen.findByRole('heading', { name: 'Jejak Audit' })).toBeInTheDocument()
        expect(await screen.findByText('BUKA_KEMBALI')).toBeInTheDocument()
        expect(screen.getByText('Koreksi nilai kriteria 2')).toBeInTheDocument()
        expect(screen.getAllByRole('row')).toHaveLength(3)
    })

    it('filter kode kelompok menyaring daftar dan keadaan kosong tampil', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/audit')

        await screen.findByText('BUKA_KEMBALI')
        await user.type(screen.getByLabelText('Kode kelompok'), 'CP-2026-1-01')
        expect(await screen.findByText('SKOR_DIKIRIM')).toBeInTheDocument()
        expect(screen.queryByText('BUKA_KEMBALI')).not.toBeInTheDocument()

        await user.clear(screen.getByLabelText('Kode kelompok'))
        await user.type(screen.getByLabelText('Kode kelompok'), 'TIDAK-ADA')
        expect(await screen.findByText('Tidak ada data yang cocok')).toBeInTheDocument()
    })

    it('peran selain koordinator ditolak', async () => {
        loginSebagaiDosen()
        renderApp('/audit')
        expect(screen.queryByRole('heading', { name: 'Jejak Audit' })).not.toBeInTheDocument()
    })
})
