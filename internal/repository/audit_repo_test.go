package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// bukaDBTes membuka database tes dari TEST_DATABASE_URL; tes dilewati bila kosong.
func bukaDBTes(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; tes integrasi dilewati")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("database tes tidak terjangkau: %v", err)
	}
	_, err = db.Exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash)
		VALUES ('TEST-KOOR', 'Koordinator Tes', 'koordinator', 'x') ON CONFLICT DO NOTHING`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

// kodeUnik membuat kode kelompok unik per tes supaya tes tidak saling mengganggu.
func kodeUnik(t *testing.T) string {
	return fmt.Sprintf("T-%s-%d", strings.ReplaceAll(t.Name(), "/", "_"), time.Now().UnixNano())
}

func TestCatatAuditDanDaftar(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	kode := kodeUnik(t)

	err := CatatAudit(ctx, db, EntriAudit{
		Aktor: "TEST-KOOR", Aksi: "FINALISASI", KodeKelompok: kode, Komponen: "user-requirement",
		NilaiLama: map[string]any{"status": "berjalan"},
		NilaiBaru: map[string]any{"status": "final", "nilai_gabungan": "81.50"},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = CatatAudit(ctx, db, EntriAudit{
		Aktor: "TEST-KOOR", Aksi: "BUKA_KEMBALI", KodeKelompok: kode, Komponen: "user-requirement",
		Alasan: "koreksi skor penilai",
	})
	if err != nil {
		t.Fatal(err)
	}

	repo := NewAuditRepo(db)
	baris, total, err := repo.Daftar(ctx, FilterAudit{KodeKelompok: kode, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(baris) != 2 {
		t.Fatalf("total=%d len=%d, want 2 dan 2", total, len(baris))
	}
	// terbaru lebih dulu
	if baris[0].Aksi != "BUKA_KEMBALI" || baris[1].Aksi != "FINALISASI" {
		t.Fatalf("urutan salah: %s, %s", baris[0].Aksi, baris[1].Aksi)
	}
	if baris[0].NilaiLama != nil || baris[0].NilaiBaru != nil {
		t.Fatal("nilai_lama/nilai_baru seharusnya NULL pada BUKA_KEMBALI")
	}
	if baris[0].Alasan == nil || *baris[0].Alasan != "koreksi skor penilai" {
		t.Fatalf("alasan = %v", baris[0].Alasan)
	}
	var baru map[string]string
	if err := json.Unmarshal(baris[1].NilaiBaru, &baru); err != nil {
		t.Fatal(err)
	}
	if baru["nilai_gabungan"] != "81.50" {
		t.Fatalf("nilai_baru = %v", baru)
	}

	// paginasi dan filter komponen
	satu, total, err := repo.Daftar(ctx, FilterAudit{KodeKelompok: kode, Komponen: "user-requirement", Limit: 1, Offset: 1})
	if err != nil || total != 2 || len(satu) != 1 || satu[0].Aksi != "FINALISASI" {
		t.Fatalf("halaman 2: %v total=%d err=%v", satu, total, err)
	}
	kosong, total, err := repo.Daftar(ctx, FilterAudit{KodeKelompok: kode, Komponen: "tidak-ada", Limit: 10})
	if err != nil || total != 0 || kosong == nil || len(kosong) != 0 {
		t.Fatalf("filter kosong: %v total=%d err=%v", kosong, total, err)
	}
}

func TestCatatAuditRollbackBersamaTransaksi(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	kode := kodeUnik(t)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := CatatAudit(ctx, tx, EntriAudit{Aktor: "TEST-KOOR", Aksi: "RILIS", KodeKelompok: kode}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	_, total, err := NewAuditRepo(db).Daftar(ctx, FilterAudit{KodeKelompok: kode, Limit: 10})
	if err != nil || total != 0 {
		t.Fatalf("setelah rollback total=%d err=%v, want 0", total, err)
	}
}

func TestAuditAppendOnlyDanAlasanWajib(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	kode := kodeUnik(t)

	// BUKA_KEMBALI tanpa alasan (atau hanya spasi) ditolak CHECK database
	for _, alasan := range []string{"", "   "} {
		err := CatatAudit(ctx, db, EntriAudit{Aktor: "TEST-KOOR", Aksi: "BUKA_KEMBALI", KodeKelompok: kode, Alasan: alasan})
		if err == nil {
			t.Fatalf("BUKA_KEMBALI dengan alasan %q seharusnya ditolak", alasan)
		}
	}

	if err := CatatAudit(ctx, db, EntriAudit{Aktor: "TEST-KOOR", Aksi: "RILIS", KodeKelompok: kode}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE audit_log SET aktor = aktor WHERE kode_kelompok = $1`, kode); err == nil ||
		!strings.Contains(err.Error(), "append-only") {
		t.Fatalf("UPDATE seharusnya ditolak trigger, err = %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM audit_log WHERE kode_kelompok = $1`, kode); err == nil ||
		!strings.Contains(err.Error(), "append-only") {
		t.Fatalf("DELETE seharusnya ditolak trigger, err = %v", err)
	}
}
