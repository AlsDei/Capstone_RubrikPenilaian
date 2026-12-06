import { describe, expect, it } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { server } from '../mocks/server'
import { loginSebagaiKoordinator, renderApp } from '../test/helpers'

type User = ReturnType<typeof userEvent.setup>

async function isiForm(user: User, penilai: string, kelompok: string, komponen = 'user-requirement') {
    const pilih = await screen.findByLabelText('Komponen')
    await waitFor(() => expect(within(pilih).getAllByRole('option').length).toBeGreaterThan(1))
    if (penilai) await user.type(screen.getByLabelText('Penilai (identitas)'), penilai)
    if (kelompok) await user.type(screen.getByLabelText('Kode kelompok'), kelompok)
    if (komponen) await user.selectOptions(pilih, komponen)
}

const kirim = (user: User) => user.click(screen.getByRole('button', { name: 'Tambah penugasan' }))

describe('Kelola: Penugasan Penilai', () => {
    it('menampilkan daftar penugasan', async () => {
        loginSebagaiKoordinator()
        renderApp('/kelola')

        expect(await screen.findByRole('row', { name: /DSN01/ })).toBeInTheDocument()
        expect(screen.getByRole('row', { name: /MTR-001/ })).toBeInTheDocument()
    })

    it('menambah penugasan: sukses, daftar dimuat ulang, isian dikosongkan', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await isiForm(user, 'DSN02', 'CP-2026-1-01')
        await kirim(user)

        expect(await screen.findByText(/DSN02 ditugaskan ke CP-2026-1-01/)).toBeInTheDocument()
        expect(await screen.findByRole('row', { name: /Dosen Dua/ })).toBeInTheDocument()
        expect(screen.getByLabelText('Penilai (identitas)')).toHaveValue('')
    })

    it('422 dipetakan ke field masing-masing', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await isiForm(user, '', '', '')
        await kirim(user)

        const penilai = await screen.findByLabelText('Penilai (identitas)')
        expect(penilai).toHaveAttribute('aria-invalid', 'true')
        expect(penilai).toHaveAccessibleDescription('wajib diisi')
        expect(screen.getByLabelText('Kode kelompok')).toHaveAttribute('aria-invalid', 'true')
        expect(screen.getByLabelText('Komponen')).toHaveAttribute('aria-invalid', 'true')
    })

    it('404 penilai tidak dikenal tampil sebagai pesan form', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await isiForm(user, 'XXX99', 'CP-2026-1-01')
        await kirim(user)
        expect(await screen.findByRole('alert')).toHaveTextContent(/tidak ditemukan/)
    })

    it('409 PENUGASAN_DUPLIKAT', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await isiForm(user, 'DSN01', 'CP-2026-1-01')
        await kirim(user)
        expect(await screen.findByText(/sudah ditugaskan pada kelompok dan komponen tersebut/)).toBeInTheDocument()
    })

    it('409 PENILAI_MAKSIMAL setelah empat penilai', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        // awal: DSN01 dan MTR-001; tambah DSN02 dan DSN03 -> 4
        for (const id of ['DSN02', 'DSN03']) {
            await isiForm(user, id, 'CP-2026-1-01')
            await kirim(user)
            await screen.findByText(new RegExp(`${id} ditugaskan`))
        }
        await isiForm(user, 'DSN04', 'CP-2026-1-01')
        await kirim(user)
        expect(await screen.findByText(/sudah memiliki 4 penilai/)).toBeInTheDocument()
    })

    it('409 NILAI_TERKUNCI saat komponen sudah final', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await isiForm(user, 'DSN02', 'CP-2026-1-04')
        await kirim(user)
        expect(await screen.findByText(/sudah final atau dirilis/)).toBeInTheDocument()
    })

    it('kirim ganda hanya mengirim satu permintaan POST', async () => {
        const user = userEvent.setup()
        let jumlah = 0
        server.use(http.post('*/api/v1/penugasan', async () => {
            jumlah++
            await new Promise((r) => setTimeout(r, 100))
            return HttpResponse.json({
                id: 900, penilai: 'DSN02', peran_penilai: 'dosen', kode_kelompok: 'CP-2026-1-01',
                komponen: 'user-requirement', status_penilaian: 'belum_dinilai', dibuat_pada: '2026-12-01T00:00:00Z',
            }, { status: 201 })
        }))
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await isiForm(user, 'DSN02', 'CP-2026-1-01')
        const tombol = screen.getByRole('button', { name: 'Tambah penugasan' })
        await user.click(tombol)
        await user.click(tombol)
        await user.click(tombol)
        await screen.findByText(/DSN02 ditugaskan/)
        expect(jumlah).toBe(1)
    })

    it('mencabut penugasan harus dikonfirmasi lebih dulu', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await user.click(await screen.findByRole('button', { name: 'Cabut penugasan DSN01 pada CP-2026-1-01' }))
        expect(screen.getByRole('row', { name: /DSN01/ })).toBeInTheDocument()
        await user.click(screen.getByRole('button', { name: /Ya, cabut penugasan DSN01/ }))

        expect(await screen.findByText('Penugasan dicabut.')).toBeInTheDocument()
        await waitFor(() => expect(screen.queryByRole('row', { name: /DSN01/ })).not.toBeInTheDocument())
    })

    it('409 PENUGASAN_SUDAH_DINILAI saat mencabut penugasan yang sudah dikirim', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await user.click(await screen.findByRole('button', { name: 'Cabut penugasan MTR-001 pada CP-2026-1-01' }))
        await user.click(screen.getByRole('button', { name: /Ya, cabut penugasan MTR-001/ }))

        expect(await screen.findByText(/sudah mengirim penilaian/)).toBeInTheDocument()
        expect(screen.getByRole('row', { name: /MTR-001/ })).toBeInTheDocument()
    })

    it('409 SEDANG_DIPROSES saat mencabut menyediakan Coba lagi', async () => {
        const user = userEvent.setup()
        let panggilan = 0
        server.use(http.delete('*/api/v1/penugasan/:id', () => {
            panggilan++
            return panggilan === 1
                ? HttpResponse.json({ error: { kode: 'SEDANG_DIPROSES', pesan: 'sedang diproses' } }, { status: 409 })
                : new HttpResponse(null, { status: 204 })
        }))
        loginSebagaiKoordinator()
        renderApp('/kelola')

        await user.click(await screen.findByRole('button', { name: 'Cabut penugasan DSN01 pada CP-2026-1-01' }))
        await user.click(screen.getByRole('button', { name: /Ya, cabut penugasan DSN01/ }))
        await user.click(await screen.findByRole('button', { name: 'Coba lagi' }))
        expect(await screen.findByText('Penugasan dicabut.')).toBeInTheDocument()
    })
})
