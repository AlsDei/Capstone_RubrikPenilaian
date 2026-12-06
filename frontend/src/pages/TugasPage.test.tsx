import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { loginSebagaiDosen, renderApp } from '../test/helpers'

describe('Daftar tugas', () => {
    it('nilai_total tampil apa adanya; null menjadi tanda strip', async () => {
        loginSebagaiDosen()
        renderApp('/tugas')
        expect(await screen.findByText('73.20')).toBeInTheDocument()
        expect(screen.getAllByText('—')).toHaveLength(2)
    })

    it('tanpa login diarahkan ke halaman masuk (rute tidak bocor)', async () => {
        renderApp('/tugas')
        expect(await screen.findByRole('heading', { name: 'Masuk' })).toBeInTheDocument()
    })
})
