package repository

import (
	"context"
	"database/sql"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

// Nilai audit_log.aksi yang dipakai di berkas ini.
const (
	aksiFinalisasi  = "FINALISASI"
	aksiBukaKembali = "BUKA_KEMBALI"
	aksiRilis       = "RILIS"
)

type FinalisasiRepo interface {
	Finalisasi(ctx context.Context, aktor, kodeKelompok, komponen string) (*HasilItem, error)
	BukaKembali(ctx context.Context, aktor, kodeKelompok, komponen, alasan string) (*HasilItem, error)
	Rilis(ctx context.Context, aktor, kodeKelompok, komponen string) (*HasilItem, error)
}

// hookTes hanya diisi oleh tes (paket yang sama) untuk menahan transaksi atau
// menyisipkan galat. Pada produksi keduanya nil dan tidak berpengaruh.
type hookTes struct {
	setelahKunci    func()
	setelahBacaSkor func()
	sebelumCommit   func() error
}

type finalisasiRepo struct {
	db   *sql.DB
	hook hookTes
}

func NewFinalisasiRepo(db *sql.DB) FinalisasiRepo {
	return &finalisasiRepo{db: db}
}

// ubahStatus menjalankan kerangka transaksi yang sama untuk finalisasi, buka kembali,
// dan rilis: BEGIN (READ COMMITTED), kunci baris hasil lebih dulu (E4), jalankan aksi,
// lalu COMMIT. Galat di titik mana pun membatalkan seluruh transaksi (audit ikut batal).
func (r *finalisasiRepo) ubahStatus(ctx context.Context, kodeKelompok, komponen string,
	aksi func(tx *sql.Tx, lama *HasilItem) error) (*HasilItem, error) {

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Langkah pertama di semua jalur tulis: kunci baris hasil (404 bila tidak ada,
	// SEDANG_DIPROSES bila menunggu kunci lebih dari 5 detik).
	if _, err := kunciHasil(ctx, tx, kodeKelompok, komponen); err != nil {
		return nil, err
	}
	if r.hook.setelahKunci != nil {
		r.hook.setelahKunci()
	}

	// Pembacaan sesudah kunci: hanya melihat data yang sudah di-commit penulis sebelumnya.
	lama, err := ambilHasilItem(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	if err := aksi(tx, lama); err != nil {
		return nil, err
	}
	baru, err := ambilHasilItem(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}

	if r.hook.sebelumCommit != nil {
		if err := r.hook.sebelumCommit(); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return baru, nil
}

// Finalisasi (M5-07): hitung ulang nilai dari semua penilaian terkirim, kunci sebagai final.
func (r *finalisasiRepo) Finalisasi(ctx context.Context, aktor, kodeKelompok, komponen string) (*HasilItem, error) {
	return r.ubahStatus(ctx, kodeKelompok, komponen, func(tx *sql.Tx, lama *HasilItem) error {
		if err := domain.PeriksaFinalisasi(domain.Status(lama.Status)); err != nil {
			return err
		}
		if err := domain.PeriksaKelengkapan(lama.JumlahPenugasan, lama.JumlahDikirim); err != nil {
			return err
		}

		var rubrikID int64
		if err := tx.QueryRowContext(ctx,
			`SELECT rubrik_id FROM komponen WHERE kode = $1`, komponen).Scan(&rubrikID); err != nil {
			return err
		}
		kriteria, err := ambilKriteriaDomain(ctx, tx, rubrikID)
		if err != nil {
			return err
		}
		penilaian, err := ambilSemuaPenilaianTerkirim(ctx, tx, kodeKelompok, komponen)
		if err != nil {
			return err
		}
		if r.hook.setelahBacaSkor != nil {
			r.hook.setelahBacaSkor()
		}
		hasil, err := domain.HitungGabungan(kriteria, penilaian)
		if err != nil {
			return err
		}
		if hasil.PerluKalibrasi {
			return domain.ErrPerluKalibrasi
		}
		nilai := domain.BulatDuaDesimal(hasil.NilaiGabungan)

		// E4 langkah 5-6: nilai_total tiap penilai ikut dihitung ulang dan ditulis.
		for _, p := range penilaian {
			total, err := domain.HitungTotalPenilai(kriteria, p.Skor)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE penugasan SET nilai_total = $1::numeric
				WHERE penilai = $2 AND kode_kelompok = $3 AND komponen = $4`,
				domain.BulatDuaDesimal(total), p.Penilai, kodeKelompok, komponen); err != nil {
				return err
			}
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE hasil_komponen
			SET status = 'final', nilai_gabungan = $1::numeric, perlu_kalibrasi = FALSE, diubah_pada = now()
			WHERE kode_kelompok = $2 AND komponen = $3`,
			nilai, kodeKelompok, komponen); err != nil {
			return err
		}

		return CatatAudit(ctx, tx, EntriAudit{
			Aktor:        aktor,
			Aksi:         aksiFinalisasi,
			KodeKelompok: kodeKelompok,
			Komponen:     komponen,
			NilaiLama:    ringkasHasil(lama),
			NilaiBaru: map[string]any{
				"status": string(domain.StatusFinal), "nilai_gabungan": nilai, "perlu_kalibrasi": false,
			},
		})
	})
}

// BukaKembali (M5-08): final kembali ke berjalan. alasan sudah divalidasi dan dipangkas
// oleh service; CHECK di audit_log menjadi pengaman terakhir.
func (r *finalisasiRepo) BukaKembali(ctx context.Context, aktor, kodeKelompok, komponen, alasan string) (*HasilItem, error) {
	return r.ubahStatus(ctx, kodeKelompok, komponen, func(tx *sql.Tx, lama *HasilItem) error {
		if err := domain.PeriksaBukaKembali(domain.Status(lama.Status)); err != nil {
			return err
		}
		if err := tulisStatus(ctx, tx, kodeKelompok, komponen, domain.StatusBerjalan); err != nil {
			return err
		}
		baru := ringkasHasil(lama)
		baru["status"] = string(domain.StatusBerjalan)
		return CatatAudit(ctx, tx, EntriAudit{
			Aktor: aktor, Aksi: aksiBukaKembali, KodeKelompok: kodeKelompok, Komponen: komponen,
			NilaiLama: ringkasHasil(lama), NilaiBaru: baru, Alasan: alasan,
		})
	})
}

// Rilis (M5-09): final menjadi dirilis; mahasiswa baru bisa melihat nilainya.
func (r *finalisasiRepo) Rilis(ctx context.Context, aktor, kodeKelompok, komponen string) (*HasilItem, error) {
	return r.ubahStatus(ctx, kodeKelompok, komponen, func(tx *sql.Tx, lama *HasilItem) error {
		if err := domain.PeriksaRilis(domain.Status(lama.Status)); err != nil {
			return err
		}
		if err := tulisStatus(ctx, tx, kodeKelompok, komponen, domain.StatusDirilis); err != nil {
			return err
		}
		baru := ringkasHasil(lama)
		baru["status"] = string(domain.StatusDirilis)
		return CatatAudit(ctx, tx, EntriAudit{
			Aktor: aktor, Aksi: aksiRilis, KodeKelompok: kodeKelompok, Komponen: komponen,
			NilaiLama: ringkasHasil(lama), NilaiBaru: baru,
		})
	})
}

func tulisStatus(ctx context.Context, tx *sql.Tx, kodeKelompok, komponen string, status domain.Status) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE hasil_komponen SET status = $1, diubah_pada = now()
		WHERE kode_kelompok = $2 AND komponen = $3`,
		string(status), kodeKelompok, komponen)
	return err
}

// ringkasHasil adalah isi nilai_lama/nilai_baru pada audit: status, nilai, dan penanda kalibrasi.
func ringkasHasil(h *HasilItem) map[string]any {
	return map[string]any{
		"status":          h.Status,
		"nilai_gabungan":  h.NilaiGabungan,
		"perlu_kalibrasi": h.PerluKalibrasi,
	}
}
