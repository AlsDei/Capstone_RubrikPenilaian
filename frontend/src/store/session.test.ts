import { describe, expect, it } from 'vitest'
import { useSession } from './session'

describe('sesi autentikasi', () => {
    it('menyimpan kode_kelompok dari respons autentikasi dan menghapusnya saat logout', () => {
        useSession.getState().login({
            token: 'token-uji',
            identitas: 'MHS01',
            nama: 'Mahasiswa Uji',
            peran: 'mahasiswa',
            kode_kelompok: 'CP-2026-1-01',
            harus_ganti_password: false,
        })

        expect(useSession.getState().kodeKelompok).toBe('CP-2026-1-01')

        useSession.getState().logout()
        expect(useSession.getState().kodeKelompok).toBeNull()
    })
})
