import { describe, expect, it } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { loginSebagaiKoordinator, renderApp } from '../test/helpers'

type User = ReturnType<typeof userEvent.setup>

async function isiRubrik(user: User, kode: string, bobot: string, cpmk = '1') {
    await user.click(await screen.findByRole('button', { name: 'Rubrik baru' }))
    await user.type(screen.getByLabelText('Kode rubrik'), kode)
    await user.type(screen.getByLabelText('Nama rubrik'), 'Rubrik Uji')
    await user.type(screen.getByLabelText('Nama kriteria 1'), 'Isi')
    await user.type(screen.getByLabelText('Bobot kriteria 1'), bobot)
    await user.type(screen.getByLabelText('CPMK kriteria 1'), cpmk)
}
const simpanRubrik = (user: User) => user.click(screen.getByRole('button', { name: 'Simpan rubrik' }))

describe('Kelola: Rubrik', () => {
    it('membuat rubrik baru dan muncul di daftar', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await isiRubrik(user, 'rubrik-baru', '100')
        await simpanRubrik(user)
        expect(await screen.findByText(/Rubrik Uji \(versi 1\) disimpan/)).toBeInTheDocument()
        expect(await screen.findByRole('row', { name: /rubrik-baru/ })).toBeInTheDocument()
    })

    it('bobot bukan 100 ditolak di klien tanpa memanggil server', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await isiRubrik(user, 'rubrik-baru', '90')
        await simpanRubrik(user)
        expect(await screen.findByText('jumlah bobot harus tepat 100, saat ini 90')).toBeInTheDocument()
    })

    it('CPMK kosong ditolak di klien dan dipetakan ke field', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await isiRubrik(user, 'rubrik-baru', '100', '0')
        await simpanRubrik(user)
        const cpmk = await screen.findByLabelText('CPMK kriteria 1')
        expect(cpmk).toHaveAttribute('aria-invalid', 'true')
    })

    it('422 dari server dipetakan per field (kode tidak valid)', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await isiRubrik(user, 'AB', '100')
        await simpanRubrik(user)
        const kode = await screen.findByLabelText('Kode rubrik')
        await waitFor(() => expect(kode).toHaveAttribute('aria-invalid', 'true'))
        expect(kode).toHaveAccessibleDescription(/huruf kecil/)
    })

    it('409 KODE_SUDAH_ADA tampil di field kode', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await isiRubrik(user, 'rubrik-terkunci', '100')
        await simpanRubrik(user)
        expect(await screen.findByText('kode rubrik sudah dipakai')).toBeInTheDocument()
    })

    it('409 RUBRIK_TERKUNCI saat mengubah, lalu buat versi baru', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await user.click(await screen.findByRole('button', { name: 'Ubah rubrik rubrik-terkunci versi 1' }))
        await user.type(await screen.findByLabelText('Nama rubrik'), ' ubah')
        await simpanRubrik(user)
        expect(await screen.findByRole('alert')).toHaveTextContent(/sudah dipakai menilai/)

        await user.click(screen.getByRole('button', { name: 'Buat versi baru' }))
        expect(await screen.findByText(/Versi 2 dari Rubrik Terkunci dibuat/)).toBeInTheDocument()
        expect(await screen.findByRole('row', { name: /rubrik-terkunci.*2/ })).toBeInTheDocument()
    })

    it('menghapus rubrik yang bebas setelah konfirmasi', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await isiRubrik(user, 'rubrik-hapus', '100')
        await simpanRubrik(user)
        await user.click(await screen.findByRole('button', { name: 'Hapus rubrik rubrik-hapus versi 1' }))
        await user.click(screen.getByRole('button', { name: 'Ya, hapus' }))
        expect(await screen.findByText(/Rubrik Uji \(versi 1\) dihapus/)).toBeInTheDocument()
        await waitFor(() => expect(screen.queryByRole('row', { name: /rubrik-hapus/ })).not.toBeInTheDocument())
    })

    it('batal konfirmasi tidak menghapus; rubrik terkunci tidak bisa dihapus', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        expect(await screen.findByRole('button', { name: 'Hapus rubrik rubrik-terkunci versi 1' })).toBeDisabled()
        await user.click(screen.getByRole('button', { name: 'Hapus rubrik rubrik-user-requirement versi 1' }))
        await user.click(screen.getByRole('button', { name: 'Batal' }))
        expect(screen.queryByRole('button', { name: 'Ya, hapus' })).not.toBeInTheDocument()
        expect(screen.getByRole('row', { name: /rubrik-user-requirement/ })).toBeInTheDocument()
    })

    it('rubrik yang masih dipakai komponen ditolak dengan pesan jelas', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await user.click(await screen.findByRole('button', { name: 'Hapus rubrik rubrik-user-requirement versi 1' }))
        await user.click(screen.getByRole('button', { name: 'Ya, hapus' }))
        expect(await screen.findByText(/masih dipakai komponen/)).toBeInTheDocument()
        expect(screen.getByRole('row', { name: /rubrik-user-requirement/ })).toBeInTheDocument()
    })

    it('Versi baru dari daftar', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await user.click(await screen.findByRole('button', { name: 'Buat versi baru dari rubrik-user-requirement versi 1' }))
        expect(await screen.findByText(/Versi 2 dari Rubrik Asesmen 1 dibuat/)).toBeInTheDocument()
    })
})

describe('Kelola: Komponen', () => {
    async function tunggu() {
        const bobot = await screen.findByLabelText('Bobot komponen 1')
        await waitFor(() => expect(within(screen.getByLabelText('Rubrik komponen 1')).getAllByRole('option').length).toBeGreaterThan(1))
        return bobot
    }

    it('menampilkan komponen dan total bobot', async () => {
        loginSebagaiKoordinator()
        renderApp('/kelola')
        expect(await tunggu()).toHaveValue('100')
        expect(screen.getByText('Jumlah bobot: 100 (harus 100)')).toBeInTheDocument()
    })

    it('menyimpan dua komponen dengan total 100', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        const bobot1 = await tunggu()
        await user.clear(bobot1)
        await user.type(bobot1, '60')
        await user.click(screen.getByRole('button', { name: 'Tambah komponen' }))
        await user.type(screen.getByLabelText('Kode komponen 2'), 'laporan')
        await user.type(screen.getByLabelText('Nama komponen 2'), 'Laporan')
        await user.selectOptions(screen.getByLabelText('Rubrik komponen 2'), '1')
        await user.type(screen.getByLabelText('Bobot komponen 2'), '40')
        await user.click(screen.getByRole('button', { name: 'Simpan komponen' }))
        expect(await screen.findByText('Daftar komponen disimpan.')).toBeInTheDocument()
    })

    it('total bukan 100 ditolak di klien', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        const bobot1 = await tunggu()
        await user.clear(bobot1)
        await user.type(bobot1, '70')
        await user.click(screen.getByRole('button', { name: 'Simpan komponen' }))
        expect(await screen.findByText('jumlah bobot_komponen harus tepat 100, saat ini 70')).toBeInTheDocument()
    })

    it('409 KOMPONEN_TERPAKAI saat komponen terpakai diganti kodenya', async () => {
        const user = userEvent.setup()
        loginSebagaiKoordinator()
        renderApp('/kelola')
        await tunggu()
        const kode = screen.getByLabelText('Kode komponen 1')
        await user.clear(kode)
        await user.type(kode, 'kode-lain')
        await user.click(screen.getByRole('button', { name: 'Simpan komponen' }))
        expect(await screen.findByText(/sudah dipakai penugasan atau penilaian/)).toBeInTheDocument()
    })
})
