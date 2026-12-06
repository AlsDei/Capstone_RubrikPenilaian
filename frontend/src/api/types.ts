// Ditulis dari components/schemas di openapi.yaml.
// kalau beda dengan respons nyata, laporkan ke PIC kontrak.

export type Peran = 'mahasiswa' | 'dosen' | 'mitra' | 'koordinator'
export type Penilai = 'dosen' | 'mitra'

/** String dua desimal dari server, mis. "85.50". Tampilkan apa adanya, jangan dihitung ulang dengan float. */
export type NilaiDesimal = string

export type StatusPenilaian = 'belum_dinilai' | 'draf' | 'dikirim'
export type StatusKomponen = 'berjalan' | 'final' | 'dirilis'

// ---------- Umum ----------
export interface ErrorBody {
    error: {
        kode: string
        pesan: string
        detail?: Record<string, unknown>
    }
}

export interface Paginated<T> {
    data: T[]
    halaman: number
    per_halaman: number
    total: number
}

// ---------- Auth ----------
export interface LoginRequest {
    identitas: string
    password: string
}

export interface LoginResponse {
    token: string
    peran: Peran
    identitas: string
    nama: string
    harus_ganti_password: boolean
    kode_kelompok: string | null
    kedaluwarsa?: string // belum dikirim backend saat ini
}

export interface GantiPasswordRequest {
    password_baru: string
}

// ---------- Rubrik ----------
export interface KriteriaInput {
    nama: string
    bobot: number
    cpmk: number
    deskripsi?: string
}

export interface Kriteria {
    id: number
    nama: string
    bobot: number
    cpmk: number
    deskripsi?: string
}

export interface RubrikInput {
    kode: string
    nama: string
    kriteria: KriteriaInput[]
}

export interface RubrikRingkas {
    id: number
    kode: string
    versi: number
    nama: string
    terkunci: boolean
    dibuat_pada: string
}

export interface Rubrik extends RubrikRingkas {
    kriteria: Kriteria[]
}

// ---------- Komponen ----------
export interface KomponenItem {
    kode: string
    nama: string
    rubrik_id: number
    bobot_komponen: number
    rubrik_nama?: string // readOnly
}

export interface KomponenInput {
    komponen: KomponenItem[]
}

// ---------- Penugasan ----------
export interface PenugasanInput {
    penilai: string
    kode_kelompok: string
    komponen: string
}

export interface Penugasan {
    id: number
    penilai: string
    nama_penilai?: string
    peran_penilai: Penilai
    kode_kelompok: string
    komponen: string
    status_penilaian: StatusPenilaian
    dibuat_pada: string
}

// ---------- Penilaian ----------
export interface TugasItem {
    penugasan_id: number
    kode_kelompok: string
    nama_kelompok?: string
    komponen: string
    nama_komponen?: string
    status_penilaian: StatusPenilaian
    status_komponen: StatusKomponen
    nilai_total?: NilaiDesimal | null
}

export interface SkorInput {
    kriteria_id: number
    nilai: number
}
export type Skor = SkorInput

export interface PenilaianInput {
    skor?: SkorInput[]
    catatan?: string
}

export interface Penilaian {
    penugasan_id: number
    kode_kelompok: string
    komponen: string
    status: StatusPenilaian
    status_komponen: StatusKomponen
    rubrik: Rubrik
    skor: Skor[]
    catatan?: string
    dikirim_pada?: string | null
    diubah_pada?: string | null
    nilai_total?: NilaiDesimal | null
}

// ---------- Hasil ----------
export interface HasilItem {
    kode_kelompok: string
    nama_kelompok?: string
    komponen: string
    nama_komponen?: string
    status: StatusKomponen
    nilai_gabungan?: NilaiDesimal | null
    perlu_kalibrasi: boolean
    jumlah_penugasan?: number
    jumlah_dikirim?: number
    diubah_pada?: string
}

export interface SkorPenilai {
    penilai: string
    nama_penilai?: string
    peran: Penilai
    nilai: number
}

export interface HasilKriteria {
    kriteria_id: number
    nama: string
    cpmk: number
    bobot: number
    nilai_gabungan?: NilaiDesimal | null
    selisih?: number
    perlu_kalibrasi?: boolean
    skor: SkorPenilai[]
}

export interface HasilPenilai {
    penugasan_id: number
    penilai: string
    nama_penilai?: string
    peran: Penilai
    status_penilaian: StatusPenilaian
    dikirim_pada?: string | null
    nilai_total?: NilaiDesimal | null
}

export interface HasilDetail extends HasilItem {
    kriteria: HasilKriteria[]
    penilai: HasilPenilai[]
}

export interface BukaKembaliRequest {
    alasan: string // 10-500 karakter setelah trim
}

// ---------- Mahasiswa ----------
export interface NilaiKelompok {
    kode_kelompok: string
    nama_kelompok?: string
    komponen: {
        kode: string
        nama: string
        bobot_komponen: number
        nilai_gabungan: NilaiDesimal
        kriteria: { nama: string; cpmk: number; bobot: number; nilai_gabungan: NilaiDesimal }[]
        catatan?: string[]
    }[]
}

// ---------- Rekap & audit ----------
export interface RekapItem {
    kode_kelompok: string
    nama_kelompok?: string
    nrp?: string | null
    nama_mahasiswa?: string | null
    komponen: { kode: string; nilai_gabungan: NilaiDesimal }[]
    nilai_akhir: NilaiDesimal
}

export type AksiAudit =
    | 'SKOR_DISIMPAN' | 'SKOR_DIKIRIM' | 'FINALISASI' | 'BUKA_KEMBALI'
    | 'RILIS' | 'PENUGASAN_DITAMBAH' | 'PENUGASAN_DIHAPUS'

export interface AuditItem {
    id: number
    waktu: string
    aktor: string
    aksi: AksiAudit
    kode_kelompok?: string | null
    komponen?: string | null
    nilai_lama?: Record<string, unknown> | null
    nilai_baru?: Record<string, unknown> | null
    alasan?: string | null
}