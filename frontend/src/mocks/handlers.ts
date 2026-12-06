import { http, HttpResponse } from 'msw'
import type {
    Kriteria, LoginResponse, Paginated, Penilaian, PenilaianInput, Rubrik, Skor, StatusPenilaian, TugasItem,
} from '../api/types'

export function galat(status: number, kode: string, pesan: string) {
    return HttpResponse.json({ error: { kode, pesan } }, { status })
}

// ---------- Data tetap ----------
const kriteria: Kriteria[] = [
    { id: 1, nama: 'Identifikasi masalah', bobot: 32, cpmk: 1 },
    { id: 2, nama: 'User story', bobot: 28, cpmk: 1 },
    { id: 3, nama: 'Desain solusi', bobot: 40, cpmk: 2 },
]
const rubrik: Rubrik = {
    id: 1, kode: 'rubrik-user-requirement', versi: 1, nama: 'Rubrik Asesmen 1',
    terkunci: false, dibuat_pada: '2026-11-20T00:00:00Z', kriteria,
}

const bobot = new Map(kriteria.map((k) => [k.id, k.bobot]))
function hitungTotal(skor: Skor[]): string {
    const c = skor.reduce((a, s) => a + s.nilai * (bobot.get(s.kriteria_id) ?? 0), 0)
    return `${Math.floor(c / 100)}.${String(c % 100).padStart(2, '0')}`
}

const awal = () => ({
    final: new Set<number>([3]), // penugasan 3 sudah final
    status: new Map<number, StatusPenilaian>([[1, 'belum_dinilai'], [2, 'draf'], [3, 'dikirim']]),
    skor: new Map<number, Skor[]>([[2, [{ kriteria_id: 1, nilai: 80 }]]]),
    catatan: new Map<number, string>(),
    nilaiTotal: new Map<number, string | null>([[1, null], [2, null], [3, '73.20']]),
})

/** Keadaan "server" tiruan. Tes memanggil reset() agar tidak saling mempengaruhi. */
export const mockDb = {
    state: awal(),
    reset() { this.state = awal() },
    finalkan(id: number) { this.state.final.add(id) },
}

const ID_ADA = [1, 2, 3]

function penilaianDari(id: number): Penilaian | null {
    if (!ID_ADA.includes(id)) return null
    const s = mockDb.state
    return {
        penugasan_id: id,
        kode_kelompok: `CP-2026-1-0${id}`,
        komponen: 'user-requirement',
        status: s.status.get(id)!,
        status_komponen: s.final.has(id) ? 'final' : 'berjalan',
        rubrik,
        skor: s.skor.get(id) ?? [],
        catatan: s.catatan.get(id) ?? '',
        dikirim_pada: null,
        diubah_pada: null,
        nilai_total: s.nilaiTotal.get(id) ?? null,
    }
}

function skorValid(skor: Skor[]) {
    return skor.every((s) => Number.isInteger(s.nilai) && s.nilai >= 0 && s.nilai <= 100)
}

// ---------- Handler penilai (juga dipakai di dev) ----------
export const handlersPenilai = [
    http.get('*/api/v1/penilai/tugas', () => {
        const s = mockDb.state
        const data: TugasItem[] = ID_ADA.map((id) => ({
            penugasan_id: id,
            kode_kelompok: `CP-2026-1-0${id}`,
            nama_kelompok: `Kelompok CP-2026-1-0${id}`,
            komponen: 'user-requirement',
            nama_komponen: 'User Requirement dan Desain',
            status_penilaian: s.status.get(id)!,
            status_komponen: s.final.has(id) ? 'final' : 'berjalan',
            nilai_total: s.nilaiTotal.get(id) ?? null,
        }))
        const body: Paginated<TugasItem> = { data, halaman: 1, per_halaman: 20, total: data.length }
        return HttpResponse.json(body)
    }),

    http.get('*/api/v1/penugasan/:id/penilaian', ({ params }) => {
        const p = penilaianDari(Number(params.id))
        return p ? HttpResponse.json(p) : galat(404, 'TIDAK_DITEMUKAN', 'Penugasan tidak ditemukan')
    }),

    http.put('*/api/v1/penugasan/:id/penilaian', async ({ params, request }) => {
        const id = Number(params.id)
        if (!ID_ADA.includes(id)) return galat(404, 'TIDAK_DITEMUKAN', 'Penugasan tidak ditemukan')
        const s = mockDb.state
        if (s.final.has(id)) return galat(409, 'NILAI_TERKUNCI', 'Komponen sudah final, nilai tidak dapat diubah.')
        const body = (await request.json()) as PenilaianInput
        if (!skorValid(body.skor ?? [])) return galat(422, 'VALIDASI_GAGAL', 'Skor harus integer 0-100')
        s.skor.set(id, body.skor ?? [])
        s.catatan.set(id, body.catatan ?? '')
        if (s.status.get(id) === 'dikirim') s.nilaiTotal.set(id, hitungTotal(body.skor ?? [])) // revisi dihitung ulang
        if (s.status.get(id) === 'belum_dinilai') s.status.set(id, 'draf')
        return HttpResponse.json(penilaianDari(id))
    }),

    http.post('*/api/v1/penugasan/:id/penilaian/kirim', async ({ params, request }) => {
        const id = Number(params.id)
        if (!ID_ADA.includes(id)) return galat(404, 'TIDAK_DITEMUKAN', 'Penugasan tidak ditemukan')
        const s = mockDb.state
        if (s.final.has(id)) return galat(409, 'NILAI_TERKUNCI', 'Komponen sudah final, nilai tidak dapat diubah.')
        const body = (await request.json().catch(() => ({}))) as PenilaianInput
        const skor = body.skor ?? s.skor.get(id) ?? []
        if (!skorValid(skor) || skor.length !== kriteria.length) {
            return galat(422, 'VALIDASI_GAGAL', 'Semua kriteria harus terisi dengan skor 0-100')
        }
        s.skor.set(id, skor)
        if (body.catatan !== undefined) s.catatan.set(id, body.catatan)
        s.status.set(id, 'dikirim')
        s.nilaiTotal.set(id, hitungTotal(skor))
        return HttpResponse.json(penilaianDari(id))
    }),
]

// ---------- Handler auth (hanya untuk tes) ----------
const akun: Record<string, { password: string; res: Omit<LoginResponse, 'token'> }> = {
    DSN01: { password: 'rahasia123', res: { identitas: 'DSN01', nama: 'Dosen Uji', peran: 'dosen', harus_ganti_password: false, kode_kelompok: null } },
    DSN02: { password: 'seedpass1', res: { identitas: 'DSN02', nama: 'Dosen Baru', peran: 'dosen', harus_ganti_password: true, kode_kelompok: null } },
}

export const handlersAuth = [
    http.post('*/api/v1/auth/login', async ({ request }) => {
        const { identitas, password } = (await request.json()) as { identitas: string; password: string }
        const a = akun[identitas]
        if (!a || a.password !== password) return galat(401, 'KREDENSIAL_SALAH', 'identitas atau kata sandi salah')
        return HttpResponse.json({ token: 'token-uji', ...a.res })
    }),
]

export const handlers = [...handlersAuth, ...handlersPenilai]