// frontend/src/store/session.ts
import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import type { Peran } from '../api/types'

interface Sesi {
    token: string | null
    identitas: string | null
    nama: string | null
    peran: Peran | null
    harusGantiPassword: boolean
}

interface SessionState extends Sesi {
    login: (data: {
        token: string
        identitas: string
        nama: string
        peran: Peran
        harus_ganti_password: boolean
    }) => void
    logout: () => void
}

const kosong: Sesi = {
    token: null,
    identitas: null,
    nama: null,
    peran: null,
    harusGantiPassword: false,
}

export const useSession = create<SessionState>()(
    persist(
        (set) => ({
            ...kosong,
            login: (d) =>
                set({
                    token: d.token,
                    identitas: d.identitas,
                    nama: d.nama,
                    peran: d.peran,
                    harusGantiPassword: d.harus_ganti_password,
                }),
            logout: () => set(kosong),
        }),
        {
            name: 'sesi',
            storage: createJSONStorage(() => sessionStorage),
        },
    ),
)