import { http, HttpResponse } from 'msw'
import type {
    AuditItem, HasilDetail, HasilItem, HasilKriteria, Kriteria, KomponenItem, LoginResponse, NilaiKelompok, Paginated, Penilaian,
    Penugasan, PenugasanInput, PenilaianInput, RekapItem, Rubrik, RubrikInput, RubrikRingkas, Skor, StatusKomponen, StatusPenilaian, TugasItem,
} from '../api/types'

export function galat(status: number, kode: string, pesan: string, detail?: Record<string, unknown>) {
    return HttpResponse.json({ error: { kode, pesan, ...(detail ? { detail } : {}) } }, { status })
}

// ---------- Data tetap ----------
const auditAwal: AuditItem[] = [
    { id: 2, waktu: '2026-11-25T09:30:00Z', aktor: 'KOOR01', aksi: 'BUKA_KEMBALI', kode_kelompok: 'CP-2026-1-02', komponen: 'user-requirement', alasan: 'Koreksi nilai kriteria 2' },
    { id: 1, waktu: '2026-11-25T08:00:00Z', aktor: 'DSN01', aksi: 'SKOR_DIKIRIM', kode_kelompok: 'CP-2026-1-01', komponen: 'user-requirement', alasan: null },
]

const kriteria: Kriteria[] = [
    { id: 1, nama: 'Identifikasi masalah', bobot: 32, cpmk: 1, deskripsi: 'A: 85–100, B: 70–84, C: 55–69, D: 40–54, E: 0–39' },
    { id: 2, nama: 'User story', bobot: 28, cpmk: 1 },
    { id: 3, nama: 'Desain solusi', bobot: 40, cpmk: 2 },
]
const rubrik: Rubrik = {
    id: 1, kode: 'rubrik-user-requirement', versi: 1, nama: 'Rubrik Asesmen 1',
    terkunci: false, dibuat_pada: '2026-11-20T00:00:00Z', kriteria,
}

const komponenAwal = (): KomponenItem[] => [
    { kode: 'user-requirement', nama: 'User Requirement dan Desain', rubrik_id: 1, bobot_komponen: 100, rubrik_nama: rubrik.nama },
]
const komponen: KomponenItem[] = komponenAwal() // diubah PUT /komponen; dipulihkan mockDb.reset()

// Rubrik 2 sudah dipakai menilai (terkunci), rubrik 1 masih bisa diubah.
const rubrikAwal = (): Rubrik[] => [
    { ...rubrik, kriteria: kriteria.map((k) => ({ ...k })) },
    { id: 2, kode: 'rubrik-terkunci', versi: 1, nama: 'Rubrik Terkunci', terkunci: true, dibuat_pada: '2026-11-21T00:00:00Z', kriteria: [{ id: 9, nama: 'Isi', bobot: 100, cpmk: 1 }] },
]

function buatDetailHasil(
    kodeKelompok: string,
    status: StatusKomponen,
    perluKalibrasi: boolean,
    jumlahDikirim: number,
    nilai: [number, number][],
    nilaiGabungan: string,
    total: [string, string | null],
): HasilDetail {
    const kelompokKe = Number(kodeKelompok.slice(-2))
    const penilai: HasilDetail['penilai'] = [
        {
            penugasan_id: kelompokKe * 10 + 1,
            penilai: 'DSN01',
            nama_penilai: 'Dosen Uji',
            peran: 'dosen' as const,
            status_penilaian: 'dikirim' as const,
            dikirim_pada: '2026-12-01T10:00:00Z',
            nilai_total: total[0],
        },
        {
            penugasan_id: kelompokKe * 10 + 2,
            penilai: 'MTR01',
            nama_penilai: 'Mitra Uji',
            peran: 'mitra' as const,
            status_penilaian: jumlahDikirim === 2 ? 'dikirim' : 'belum_dinilai',
            dikirim_pada: jumlahDikirim === 2 ? '2026-12-01T11:00:00Z' : null,
            nilai_total: total[1],
        },
    ]
    const hasilKriteria: HasilKriteria[] = kriteria.map((item, index) => {
        const skor: HasilKriteria['skor'] = [
            { penilai: penilai[0].penilai, nama_penilai: penilai[0].nama_penilai, peran: penilai[0].peran, nilai: nilai[index][0] },
        ]
        if (jumlahDikirim === 2) {
            skor.push({
                penilai: penilai[1].penilai,
                nama_penilai: penilai[1].nama_penilai,
                peran: penilai[1].peran,
                nilai: nilai[index][1],
            })
        }
        const selisih = jumlahDikirim === 2 ? Math.abs(nilai[index][0] - nilai[index][1]) : 0
        return {
            kriteria_id: item.id,
            nama: item.nama,
            cpmk: item.cpmk,
            bobot: item.bobot,
            nilai_gabungan: jumlahDikirim === 2 ? ((nilai[index][0] + nilai[index][1]) / 2).toFixed(2) : null,
            selisih,
            perlu_kalibrasi: selisih > 10,
            skor,
        }
    })
    return {
        kode_kelompok: kodeKelompok,
        nama_kelompok: `Kelompok ${kodeKelompok}`,
        komponen: 'user-requirement',
        nama_komponen: 'User Requirement dan Desain',
        status,
        nilai_gabungan: nilaiGabungan,
        perlu_kalibrasi: perluKalibrasi,
        jumlah_penugasan: 2,
        jumlah_dikirim: jumlahDikirim,
        diubah_pada: '2026-12-01T12:00:00Z',
        kriteria: hasilKriteria,
        penilai,
    }
}

function hasilAwal(): HasilDetail[] {
    return [
        buatDetailHasil('CP-2026-1-01', 'berjalan', true, 2, [[90, 70], [85, 65], [95, 75]], '77.50', ['81.20', '73.20']),
        buatDetailHasil('CP-2026-1-02', 'berjalan', false, 2, [[82, 80], [75, 78], [90, 89]], '82.40', ['82.10', '81.80']),
        buatDetailHasil('CP-2026-1-03', 'berjalan', false, 1, [[70, 0], [75, 0], [80, 0]], '74.20', ['74.20', null]),
        buatDetailHasil('CP-2026-1-04', 'final', false, 2, [[90, 92], [85, 87], [88, 90]], '88.20', ['87.60', '89.10']),
        buatDetailHasil('CP-2026-1-05', 'dirilis', false, 2, [[70, 72], [80, 82], [75, 77]], '76.30', ['75.40', '77.20']),
    ]
}

const bobot = new Map(kriteria.map((k) => [k.id, k.bobot]))
function hitungTotal(skor: Skor[]): string {
    const c = skor.reduce((a, s) => a + s.nilai * (bobot.get(s.kriteria_id) ?? 0), 0)
    return `${Math.floor(c / 100)}.${String(c % 100).padStart(2, '0')}`
}

function penugasanAwal(): Penugasan[] {
    const dasar = { komponen: 'user-requirement', dibuat_pada: '2026-12-01T08:00:00Z' }
    return [
        { id: 101, penilai: 'DSN01', nama_penilai: 'Dosen Uji', peran_penilai: 'dosen', kode_kelompok: 'CP-2026-1-01', status_penilaian: 'belum_dinilai', ...dasar },
        { id: 102, penilai: 'MTR-001', nama_penilai: 'Mitra Uji', peran_penilai: 'mitra', kode_kelompok: 'CP-2026-1-01', status_penilaian: 'dikirim', ...dasar },
    ]
}

const PENILAI_DIKENAL: Record<string, { nama: string; peran: 'dosen' | 'mitra' }> = {
    DSN01: { nama: 'Dosen Uji', peran: 'dosen' },
    DSN02: { nama: 'Dosen Dua', peran: 'dosen' },
    DSN03: { nama: 'Dosen Tiga', peran: 'dosen' },
    DSN04: { nama: 'Dosen Empat', peran: 'dosen' },
    DSN05: { nama: 'Dosen Lima', peran: 'dosen' },
    'MTR-001': { nama: 'Mitra Uji', peran: 'mitra' },
}

const awal = () => ({
    final: new Set<number>([3]), // penugasan 3 sudah final
    status: new Map<number, StatusPenilaian>([[1, 'belum_dinilai'], [2, 'draf'], [3, 'dikirim']]),
    skor: new Map<number, Skor[]>([[2, [{ kriteria_id: 1, nilai: 80 }]]]),
    catatan: new Map<number, string>(),
    nilaiTotal: new Map<number, string | null>([[1, null], [2, null], [3, '73.20']]),
    hasil: hasilAwal(),
    penugasan: penugasanAwal(),
    rekapBelumLengkap: false,
    idPenugasanBerikut: 101,
    rubrik: rubrikAwal(),
})

/** Keadaan "server" tiruan. Tes memanggil reset() agar tidak saling mempengaruhi. */
export const mockDb = {
    state: awal(),
    reset() {
        this.state = awal()
        komponen.splice(0, komponen.length, ...komponenAwal())
    },
    finalkan(id: number) { this.state.final.add(id) },
    /** Memaksa GET /rekap membalas 409 BELUM_LENGKAP (ada kelompok yang belum final). */
    rekapBelumLengkap() { this.state.rekapBelumLengkap = true },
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

// ---------- Handler koordinator (juga dipakai di dev) ----------
function hasilItem(detail: HasilDetail): HasilItem {
    return {
        kode_kelompok: detail.kode_kelompok,
        nama_kelompok: detail.nama_kelompok,
        komponen: detail.komponen,
        nama_komponen: detail.nama_komponen,
        status: detail.status,
        nilai_gabungan: detail.nilai_gabungan,
        perlu_kalibrasi: detail.perlu_kalibrasi,
        jumlah_penugasan: detail.jumlah_penugasan,
        jumlah_dikirim: detail.jumlah_dikirim,
        diubah_pada: detail.diubah_pada,
    }
}

function cariHasil(kodeKelompok: string, kodeKomponen: string) {
    return mockDb.state.hasil.find((hasil) => hasil.kode_kelompok === kodeKelompok && hasil.komponen === kodeKomponen)
}

export const handlersKoordinator = [
    http.get('*/api/v1/komponen', ({ request }) => {
        const url = new URL(request.url)
        const halaman = Math.max(1, Number(url.searchParams.get('halaman')) || 1)
        const perHalaman = Math.max(1, Number(url.searchParams.get('per_halaman')) || 20)
        const mulai = (halaman - 1) * perHalaman
        const body: Paginated<KomponenItem> = {
            data: komponen.slice(mulai, mulai + perHalaman),
            halaman,
            per_halaman: perHalaman,
            total: komponen.length,
        }
        return HttpResponse.json(body)
    }),

    http.get('*/api/v1/audit', ({ request }) => {
        const url = new URL(request.url)
        const kodeKelompok = url.searchParams.get('kode_kelompok')
        const kodeKomponen = url.searchParams.get('komponen')
        const halaman = Math.max(1, Number(url.searchParams.get('halaman')) || 1)
        const perHalaman = Math.max(1, Number(url.searchParams.get('per_halaman')) || 20)
        const filtered = auditAwal.filter((a) =>
            (!kodeKelompok || a.kode_kelompok === kodeKelompok) && (!kodeKomponen || a.komponen === kodeKomponen),
        )
        const mulai = (halaman - 1) * perHalaman
        const body: Paginated<AuditItem> = {
            data: filtered.slice(mulai, mulai + perHalaman), halaman, per_halaman: perHalaman, total: filtered.length,
        }
        return HttpResponse.json(body)
    }),

    http.get('*/api/v1/hasil', ({ request }) => {
        const url = new URL(request.url)
        const kodeKelompok = url.searchParams.get('kode_kelompok')
        const kodeKomponen = url.searchParams.get('komponen')
        const halaman = Math.max(1, Number(url.searchParams.get('halaman')) || 1)
        const perHalaman = Math.max(1, Number(url.searchParams.get('per_halaman')) || 20)
        const filtered = mockDb.state.hasil.filter((hasil) =>
            (!kodeKelompok || hasil.kode_kelompok === kodeKelompok)
            && (!kodeKomponen || hasil.komponen === kodeKomponen),
        )
        const mulai = (halaman - 1) * perHalaman
        const body: Paginated<HasilItem> = {
            data: filtered.slice(mulai, mulai + perHalaman).map(hasilItem),
            halaman,
            per_halaman: perHalaman,
            total: filtered.length,
        }
        return HttpResponse.json(body)
    }),

    http.get('*/api/v1/hasil/:kodeKelompok/:komponen', ({ params }) => {
        const hasil = cariHasil(String(params.kodeKelompok), String(params.komponen))
        return hasil ? HttpResponse.json(hasil) : galat(404, 'TIDAK_DITEMUKAN', 'Hasil tidak ditemukan')
    }),

    http.post('*/api/v1/hasil/:kodeKelompok/:komponen/finalisasi', ({ params }) => {
        const hasil = cariHasil(String(params.kodeKelompok), String(params.komponen))
        if (!hasil) return galat(404, 'TIDAK_DITEMUKAN', 'Hasil tidak ditemukan')
        if (hasil.status !== 'berjalan') return galat(409, 'STATUS_TIDAK_VALID', 'Status komponen tidak valid untuk aksi ini')
        if ((hasil.jumlah_dikirim ?? 0) < 2 || (hasil.jumlah_dikirim ?? 0) < (hasil.jumlah_penugasan ?? 0)) {
            return galat(409, 'BELUM_LENGKAP', 'Penilai yang mengirim kurang dari minimum atau masih ada penugasan belum dikirim')
        }
        if (hasil.perlu_kalibrasi) return galat(409, 'PERLU_KALIBRASI', 'Masih ada kriteria yang perlu kalibrasi')
        hasil.status = 'final'
        hasil.nilai_gabungan = hasil.nilai_gabungan ?? '82.40'
        hasil.diubah_pada = new Date().toISOString()
        return HttpResponse.json(hasilItem(hasil))
    }),

    http.post('*/api/v1/hasil/:kodeKelompok/:komponen/buka-kembali', async ({ params, request }) => {
        const hasil = cariHasil(String(params.kodeKelompok), String(params.komponen))
        if (!hasil) return galat(404, 'TIDAK_DITEMUKAN', 'Hasil tidak ditemukan')
        const body = await request.json().catch(() => ({})) as { alasan?: unknown }
        const alasan = typeof body.alasan === 'string' ? body.alasan.trim() : ''
        const panjang = [...alasan].length
        if (panjang < 10 || panjang > 500) {
            return galat(422, 'VALIDASI_GAGAL', 'Alasan harus 10 sampai 500 karakter setelah trim', {
                alasan: 'Alasan harus 10 sampai 500 karakter setelah trim.',
            })
        }
        if (hasil.status !== 'final') return galat(409, 'STATUS_TIDAK_VALID', 'Status komponen tidak valid untuk aksi ini')
        hasil.status = 'berjalan'
        hasil.diubah_pada = new Date().toISOString()
        return HttpResponse.json(hasilItem(hasil))
    }),

    http.post('*/api/v1/hasil/:kodeKelompok/:komponen/rilis', ({ params }) => {
        const hasil = cariHasil(String(params.kodeKelompok), String(params.komponen))
        if (!hasil) return galat(404, 'TIDAK_DITEMUKAN', 'Hasil tidak ditemukan')
        if (hasil.status === 'berjalan') return galat(409, 'BELUM_FINAL', 'Komponen belum final')
        if (hasil.status !== 'final') return galat(409, 'STATUS_TIDAK_VALID', 'Status komponen tidak valid untuk aksi ini')
        hasil.status = 'dirilis'
        hasil.diubah_pada = new Date().toISOString()
        return HttpResponse.json(hasilItem(hasil))
    }),
]

// ---------- Handler penugasan & rekap (koordinator) ----------
const KODE_KELOMPOK_ADA = /^CP-2026-1-(0[1-9]|[12]\d|30)$/

function daftarPenugasan({ request }: { request: Request }) {
    const url = new URL(request.url)
    const kodeKelompok = url.searchParams.get('kode_kelompok')
    const kodeKomponen = url.searchParams.get('komponen')
    const halaman = Math.max(1, Number(url.searchParams.get('halaman')) || 1)
    const perHalaman = Math.max(1, Number(url.searchParams.get('per_halaman')) || 20)
    const filtered = mockDb.state.penugasan.filter((p) =>
        (!kodeKelompok || p.kode_kelompok === kodeKelompok) && (!kodeKomponen || p.komponen === kodeKomponen))
    const mulai = (halaman - 1) * perHalaman
    const body: Paginated<Penugasan> = {
        data: filtered.slice(mulai, mulai + perHalaman), halaman, per_halaman: perHalaman, total: filtered.length,
    }
    return HttpResponse.json(body)
}

async function tambahPenugasan({ request }: { request: Request }) {
    const body = (await request.json().catch(() => ({}))) as Partial<PenugasanInput>
    const penilai = (body.penilai ?? '').trim()
    const kodeKelompok = (body.kode_kelompok ?? '').trim()
    const kodeKomponen = (body.komponen ?? '').trim()
    const detail: Record<string, string> = {}
    if (!penilai) detail.penilai = 'wajib diisi'
    if (!kodeKelompok) detail.kode_kelompok = 'wajib diisi'
    if (!kodeKomponen) detail.komponen = 'wajib diisi'
    if (Object.keys(detail).length > 0) return galat(422, 'VALIDASI_GAGAL', 'input penugasan tidak valid', detail)

    const orang = PENILAI_DIKENAL[penilai]
    if (!orang) return galat(404, 'TIDAK_DITEMUKAN', 'data tidak ditemukan')
    if (!KODE_KELOMPOK_ADA.test(kodeKelompok) || !komponen.some((k) => k.kode === kodeKomponen)) {
        return galat(404, 'TIDAK_DITEMUKAN', 'data tidak ditemukan')
    }
    const s = mockDb.state
    const hasil = cariHasil(kodeKelompok, kodeKomponen)
    if (hasil && hasil.status !== 'berjalan') return galat(409, 'NILAI_TERKUNCI', 'nilai komponen sudah final atau dirilis')
    const sama = s.penugasan.filter((p) => p.kode_kelompok === kodeKelompok && p.komponen === kodeKomponen)
    if (sama.some((p) => p.penilai === penilai)) {
        return galat(409, 'PENUGASAN_DUPLIKAT', 'penilai sudah ditugaskan pada kelompok x komponen ini')
    }
    if (sama.length >= 4) return galat(409, 'PENILAI_MAKSIMAL', 'kelompok x komponen ini sudah memiliki 4 penilai')

    const baru: Penugasan = {
        id: s.idPenugasanBerikut++, penilai, nama_penilai: orang.nama, peran_penilai: orang.peran,
        kode_kelompok: kodeKelompok, komponen: kodeKomponen, status_penilaian: 'belum_dinilai',
        dibuat_pada: new Date().toISOString(),
    }
    s.penugasan.push(baru)
    return HttpResponse.json(baru, { status: 201 })
}

export const handlersPenugasanRekap = [
    http.get('*/api/v1/penugasan', daftarPenugasan),
    http.post('*/api/v1/penugasan', tambahPenugasan),

    http.delete('*/api/v1/penugasan/:id', ({ params }) => {
        const s = mockDb.state
        const idx = s.penugasan.findIndex((p) => p.id === Number(params.id))
        if (idx < 0) return galat(404, 'TIDAK_DITEMUKAN', 'data tidak ditemukan')
        const p = s.penugasan[idx]
        if (p.status_penilaian === 'dikirim') {
            return galat(409, 'PENUGASAN_SUDAH_DINILAI', 'penilai sudah mengirim penilaian, penugasan tidak dapat dicabut')
        }
        s.penugasan.splice(idx, 1)
        return new HttpResponse(null, { status: 204 })
    }),

    http.get('*/api/v1/rekap', ({ request }) => {
        const url = new URL(request.url)
        const tingkat = url.searchParams.get('tingkat') ?? 'kelompok'
        const format = url.searchParams.get('format') ?? 'json'
        if (mockDb.state.rekapBelumLengkap) {
            return galat(409, 'BELUM_LENGKAP', 'belum seluruh komponen berstatus final')
        }
        if (format === 'csv') {
            return new HttpResponse(`kode_kelompok,nama_kelompok,user-requirement,nilai_akhir\nCP-2026-1-01,Kelompok 1,80.00,80.00\n`, {
                headers: {
                    'Content-Type': 'text/csv; charset=utf-8',
                    'Content-Disposition': `attachment; filename="rekap-${tingkat}.csv"`,
                },
            })
        }
        const halaman = Math.max(1, Number(url.searchParams.get('halaman')) || 1)
        const perHalaman = Math.max(1, Number(url.searchParams.get('per_halaman')) || 20)
        const semua: RekapItem[] = tingkat === 'mahasiswa'
            ? [1, 2].map((i) => ({
                kode_kelompok: 'CP-2026-1-01', nama_kelompok: 'Kelompok CP-2026-1-01',
                nrp: `500024000${i}`, nama_mahasiswa: `Mahasiswa ${i}`,
                komponen: [{ kode: 'user-requirement', nilai_gabungan: '80.00' }], nilai_akhir: '80.00',
            }))
            : [1, 2, 3].map((i) => ({
                kode_kelompok: `CP-2026-1-0${i}`, nama_kelompok: `Kelompok CP-2026-1-0${i}`,
                komponen: [{ kode: 'user-requirement', nilai_gabungan: `8${i}.50` }], nilai_akhir: `8${i}.50`,
            }))
        const mulai = (halaman - 1) * perHalaman
        return HttpResponse.json({ data: semua.slice(mulai, mulai + perHalaman), halaman, per_halaman: perHalaman, total: semua.length })
    }),
]


// ---------- Rubrik, komponen (PUT), nilai kelompok ----------
const ringkas = (r: Rubrik): RubrikRingkas => ({ id: r.id, kode: r.kode, versi: r.versi, nama: r.nama, terkunci: r.terkunci, dibuat_pada: r.dibuat_pada })

function validasiRubrik(b: Partial<RubrikInput>): Record<string, string> {
    const d: Record<string, string> = {}
    if (!b.kode || !/^[a-z0-9-]{3,32}$/.test(b.kode)) d.kode = 'huruf kecil, angka, dan tanda hubung, 3 sampai 32 karakter'
    if (!b.nama?.trim()) d.nama = 'wajib diisi'
    const kr = b.kriteria ?? []
    if (kr.length < 1) d.kriteria = 'minimal 1 kriteria'
    kr.forEach((k, i) => {
        if (!k.nama?.trim()) d[`kriteria[${i}].nama`] = 'wajib diisi'
        if (!(Number.isInteger(k.cpmk) && k.cpmk >= 1)) d[`kriteria[${i}].cpmk`] = 'wajib diisi, bilangan bulat 1 sampai 1000'
    })
    const total = kr.reduce((a, k) => a + (k.bobot || 0), 0)
    if (!d.kriteria && total !== 100) d.kriteria = `jumlah bobot harus tepat 100, saat ini ${total}`
    return d
}

const nilaiKelompok = (kode: string): NilaiKelompok => ({
    kode_kelompok: kode,
    nama_kelompok: `Kelompok ${kode}`,
    komponen: [{
        kode: 'user-requirement', nama: 'User Requirement dan Desain', bobot_komponen: 100, nilai_gabungan: '80.40',
        kriteria: kriteria.map((k) => ({ nama: k.nama, cpmk: k.cpmk, bobot: k.bobot, nilai_gabungan: '80.40' })),
        catatan: ['Pertahankan konsistensi desain.'],
    }],
})

export const handlersRubrikNilai = [
    http.get('*/api/v1/rubrik', () => {
        const data = mockDb.state.rubrik.map(ringkas)
        return HttpResponse.json({ data, halaman: 1, per_halaman: 100, total: data.length })
    }),
    http.get('*/api/v1/rubrik/:id', ({ params }) => {
        const r = mockDb.state.rubrik.find((x) => x.id === Number(params.id))
        return r ? HttpResponse.json(r) : galat(404, 'TIDAK_DITEMUKAN', 'rubrik tidak ditemukan')
    }),
    http.post('*/api/v1/rubrik', async ({ request }) => {
        const b = (await request.json()) as RubrikInput
        const d = validasiRubrik(b)
        if (Object.keys(d).length > 0) return galat(422, 'VALIDASI_GAGAL', 'input rubrik tidak valid', d)
        if (mockDb.state.rubrik.some((r) => r.kode === b.kode)) return galat(409, 'KODE_SUDAH_ADA', 'kode rubrik sudah dipakai')
        const baru: Rubrik = {
            id: 100 + mockDb.state.rubrik.length, kode: b.kode, versi: 1, nama: b.nama, terkunci: false,
            dibuat_pada: '2026-12-02T00:00:00Z', kriteria: b.kriteria.map((k, i) => ({ id: 200 + i, ...k })),
        }
        mockDb.state.rubrik.push(baru)
        return HttpResponse.json(baru, { status: 201 })
    }),
    http.put('*/api/v1/rubrik/:id', async ({ params, request }) => {
        const r = mockDb.state.rubrik.find((x) => x.id === Number(params.id))
        if (!r) return galat(404, 'TIDAK_DITEMUKAN', 'rubrik tidak ditemukan')
        const b = (await request.json()) as RubrikInput
        const d = validasiRubrik(b)
        if (Object.keys(d).length > 0) return galat(422, 'VALIDASI_GAGAL', 'input rubrik tidak valid', d)
        if (r.terkunci) return galat(409, 'RUBRIK_TERKUNCI', 'rubrik sudah dipakai menilai; buat versi baru untuk mengubahnya')
        r.nama = b.nama
        r.kriteria = b.kriteria.map((k, i) => ({ id: 300 + i, ...k }))
        return HttpResponse.json(r)
    }),
    http.delete('*/api/v1/rubrik/:id', ({ params }) => {
        const idx = mockDb.state.rubrik.findIndex((x) => x.id === Number(params.id))
        if (idx < 0) return galat(404, 'TIDAK_DITEMUKAN', 'rubrik tidak ditemukan')
        const r = mockDb.state.rubrik[idx]
        if (r.terkunci) return galat(409, 'RUBRIK_TERKUNCI', 'rubrik sudah dipakai menilai')
        if (komponen.some((k) => k.rubrik_id === r.id)) return galat(409, 'RUBRIK_DIPAKAI', 'rubrik masih dipakai komponen')
        mockDb.state.rubrik.splice(idx, 1)
        return new HttpResponse(null, { status: 204 })
    }),
    http.post('*/api/v1/rubrik/:id/versi', ({ params }) => {
        const r = mockDb.state.rubrik.find((x) => x.id === Number(params.id))
        if (!r) return galat(404, 'TIDAK_DITEMUKAN', 'rubrik tidak ditemukan')
        const baru: Rubrik = { ...r, id: 100 + mockDb.state.rubrik.length, versi: r.versi + 1, terkunci: false }
        mockDb.state.rubrik.push(baru)
        return HttpResponse.json(baru, { status: 201 })
    }),
    http.put('*/api/v1/komponen', async ({ request }) => {
        const { komponen: baru } = (await request.json()) as { komponen: KomponenItem[] }
        const d: Record<string, string> = {}
        const total = baru.reduce((a, k) => a + (k.bobot_komponen || 0), 0)
        if (total !== 100) d.komponen = `jumlah bobot_komponen harus tepat 100, saat ini ${total}`
        if (Object.keys(d).length > 0) return galat(422, 'VALIDASI_GAGAL', 'input komponen tidak valid', d)
        if (baru.some((k) => !mockDb.state.rubrik.some((r) => r.id === k.rubrik_id))) return galat(404, 'TIDAK_DITEMUKAN', 'rubrik tidak ditemukan')
        // user-requirement sudah dipakai penugasan: tidak boleh hilang
        if (!baru.some((k) => k.kode === 'user-requirement')) return galat(409, 'KOMPONEN_TERPAKAI', 'komponen sudah dipakai penugasan atau penilaian')
        komponen.splice(0, komponen.length, ...baru)
        return HttpResponse.json({ data: komponen, halaman: 1, per_halaman: 100, total: komponen.length })
    }),
    http.get('*/api/v1/kelompok/:kode/nilai', ({ params }) => {
        const kode = String(params.kode)
        if (kode === 'CP-2026-1-99') return galat(404, 'TIDAK_DITEMUKAN', 'kelompok tidak ditemukan')
        if (kode !== 'CP-2026-1-01') return galat(403, 'DILARANG', 'anda tidak berhak melihat nilai kelompok ini')
        return HttpResponse.json(nilaiKelompok(kode))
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

export const handlers = [...handlersAuth, ...handlersPenilai, ...handlersKoordinator, ...handlersPenugasanRekap, ...handlersRubrikNilai]