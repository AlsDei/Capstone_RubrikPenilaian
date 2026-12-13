package repository

import (
	"context"
	"database/sql"
	"reflect"
	"testing"
)

func bacaNilaiTotal(t *testing.T, db *sql.DB, penugasanID int64) (nilai string, valid bool) {
	t.Helper()
	var ns sql.NullString
	if err := db.QueryRowContext(context.Background(),
		`SELECT nilai_total::text FROM penugasan WHERE id = $1`, penugasanID).Scan(&ns); err != nil {
		t.Fatal(err)
	}
	return ns.String, ns.Valid
}

func cekResponsNilaiTotal(t *testing.T, repo PenilaianRepo, penilai string, penugasanID int64, want *string) {
	t.Helper()
	ctx := context.Background()

	tugas, _, err := repo.ListTugasByPenilai(ctx, penilai, 20, 0)
	if err != nil {
		t.Fatalf("ListTugasByPenilai: %v", err)
	}
	if len(tugas) == 0 {
		t.Fatal("daftar tugas kosong")
	}
	gotTugas := tugas[0].NilaiTotal
	if (gotTugas == nil) != (want == nil) || (gotTugas != nil && *gotTugas != *want) {
		t.Fatalf("TugasItem.NilaiTotal = %v, want %v", gotTugas, want)
	}

	detail, err := repo.GetPenilaianDetail(ctx, penugasanID)
	if err != nil {
		t.Fatalf("GetPenilaianDetail: %v", err)
	}
	gotDetail := detail.NilaiTotal
	if (gotDetail == nil) != (want == nil) || (gotDetail != nil && *gotDetail != *want) {
		t.Fatalf("PenilaianDetail.NilaiTotal = %v, want %v", gotDetail, want)
	}
}

func TestPenilaianRepo_NilaiTotalDanHitungUlang(t *testing.T) {
	db := bukaDBTes(t)
	d := siapkanData(t, db, 2)
	repo := NewPenilaianRepo(db)
	ctx := context.Background()

	// Draf yang belum dikirim: nilai_total harus tetap NULL
	skorDraf := []SkorItem{
		{KriteriaID: d.kriteria[0], Nilai: 70},
		{KriteriaID: d.kriteria[1], Nilai: 80},
		{KriteriaID: d.kriteria[2], Nilai: 90},
	}
	if _, err := repo.SimpanDrafTx(ctx, d.penugasan[0], d.penilai[0], "draf awal", skorDraf); err != nil {
		t.Fatalf("SimpanDrafTx: %v", err)
	}
	if val, ok := bacaNilaiTotal(t, db, d.penugasan[0]); ok {
		t.Fatalf("draf belum dikirim seharusnya nilai_total NULL, dapat %q", val)
	}
	cekResponsNilaiTotal(t, repo, d.penilai[0], d.penugasan[0], nil)

	// Setelah KirimPenilaianTx: nilai_total harus terisi sesuai hitungan
	if _, err := repo.KirimPenilaianTx(ctx, d.penugasan[0], d.penilai[0], nil, nil); err != nil {
		t.Fatalf("KirimPenilaianTx: %v", err)
	}
	want1 := d.nilaiHarapan([]int{70, 80, 90})
	if val, ok := bacaNilaiTotal(t, db, d.penugasan[0]); !ok || val != want1 {
		t.Fatalf("nilai_total setelah kirim = (%q, %v), want (%q, true)", val, ok, want1)
	}
	cekResponsNilaiTotal(t, repo, d.penilai[0], d.penugasan[0], &want1)

	// Ubah skor pada penilaian yang sudah 'dikirim' lewat SimpanDrafTx: nilai_total dan hasil_komponen.nilai_gabungan harus ikut terhitung ulang
	skorRevisi := []SkorItem{
		{KriteriaID: d.kriteria[0], Nilai: 90},
		{KriteriaID: d.kriteria[1], Nilai: 90},
		{KriteriaID: d.kriteria[2], Nilai: 90},
	}
	if _, err := repo.SimpanDrafTx(ctx, d.penugasan[0], d.penilai[0], "revisi", skorRevisi); err != nil {
		t.Fatalf("SimpanDrafTx revisi: %v", err)
	}
	want2 := d.nilaiHarapan([]int{90, 90, 90})
	if val, ok := bacaNilaiTotal(t, db, d.penugasan[0]); !ok || val != want2 {
		t.Fatalf("nilai_total setelah revisi = (%q, %v), want (%q, true)", val, ok, want2)
	}
	cekResponsNilaiTotal(t, repo, d.penilai[0], d.penugasan[0], &want2)

	var gabungan string
	if err := db.QueryRowContext(ctx,
		`SELECT nilai_gabungan::text FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`,
		d.kode, komponenUji).Scan(&gabungan); err != nil {
		t.Fatal(err)
	}
	if gabungan != want2 {
		t.Fatalf("nilai_gabungan hasil_komponen = %q, want %q", gabungan, want2)
	}
}

// Kirim tanpa field catatan (nil) tidak boleh menghapus catatan draf; "" yang dikirim
// sengaja tetap mengosongkannya.
func TestPenilaianRepo_KirimTanpaCatatanMempertahankanCatatan(t *testing.T) {
	db := bukaDBTes(t)
	d := siapkanData(t, db, 2)
	repo := NewPenilaianRepo(db)
	ctx := context.Background()
	skor := []SkorItem{
		{KriteriaID: d.kriteria[0], Nilai: 70},
		{KriteriaID: d.kriteria[1], Nilai: 80},
		{KriteriaID: d.kriteria[2], Nilai: 90},
	}

	if _, err := repo.SimpanDrafTx(ctx, d.penugasan[0], d.penilai[0], "catatan draf", skor); err != nil {
		t.Fatal(err)
	}
	got, err := repo.KirimPenilaianTx(ctx, d.penugasan[0], d.penilai[0], nil, skor)
	if err != nil {
		t.Fatal(err)
	}
	if got.Catatan != "catatan draf" {
		t.Fatalf("catatan = %q, want %q", got.Catatan, "catatan draf")
	}

	kosong := ""
	got, err = repo.KirimPenilaianTx(ctx, d.penugasan[0], d.penilai[0], &kosong, skor)
	if err != nil {
		t.Fatal(err)
	}
	if got.Catatan != "" {
		t.Fatalf("catatan = %q, want kosong", got.Catatan)
	}

	// Kirim pertama tanpa draf dan tanpa catatan harus tetap berhasil.
	got, err = repo.KirimPenilaianTx(ctx, d.penugasan[1], d.penilai[1], nil, skor)
	if err != nil {
		t.Fatalf("kirim tanpa draf: %v", err)
	}
	if got.Catatan != "" {
		t.Fatalf("catatan = %q, want kosong", got.Catatan)
	}
}

// AC-9: menyimpan sebagian skor tetap mencatat seluruh skor pada nilai_baru.
func TestPenilaianRepo_AuditSimpanSebagianMencatatSemuaSkor(t *testing.T) {
	db := bukaDBTes(t)
	d := siapkanData(t, db, 1)
	repo := NewPenilaianRepo(db)
	ctx := context.Background()
	penuh := []SkorItem{
		{KriteriaID: d.kriteria[0], Nilai: 60},
		{KriteriaID: d.kriteria[1], Nilai: 70},
		{KriteriaID: d.kriteria[2], Nilai: 80},
	}
	sebagian := []SkorItem{{KriteriaID: d.kriteria[1], Nilai: 75}}

	for _, skor := range [][]SkorItem{penuh, sebagian} {
		if _, err := repo.SimpanDrafTx(ctx, d.penugasan[0], d.penilai[0], "", skor); err != nil {
			t.Fatal(err)
		}
	}

	log := bacaAuditSkor(t, db, d.kode)
	if len(log) != 2 {
		t.Fatalf("baris audit = %d, want 2", len(log))
	}
	want := []SkorItem{penuh[0], sebagian[0], penuh[2]}
	if got := sebagaiSkor(t, log[1].baru); !reflect.DeepEqual(got, want) {
		t.Fatalf("nilai_baru = %v, want %v", got, want)
	}
}
