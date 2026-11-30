import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderApp } from '../test/helpers'

describe('Login', () => {
    it('berhasil: masuk lalu tampil daftar tugas', async () => {
        const user = userEvent.setup()
        renderApp('/login')
        await user.type(screen.getByLabelText('Identitas'), 'DSN01')
        await user.type(screen.getByLabelText('Kata sandi'), 'rahasia123')
        await user.click(screen.getByRole('button', { name: 'Masuk' }))
        expect(await screen.findByRole('heading', { name: 'Daftar Tugas Penilaian' })).toBeInTheDocument()
    })

    it('gagal 401 KREDENSIAL_SALAH: satu pesan umum tampil', async () => {
        const user = userEvent.setup()
        renderApp('/login')
        await user.type(screen.getByLabelText('Identitas'), 'DSN01')
        await user.type(screen.getByLabelText('Kata sandi'), 'salahsalah')
        await user.click(screen.getByRole('button', { name: 'Masuk' }))
        expect(await screen.findByText('Identitas atau kata sandi salah.')).toBeInTheDocument()
    })
})