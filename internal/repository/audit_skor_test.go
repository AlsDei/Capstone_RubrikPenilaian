package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/big"
	"reflect"
	"testing"
	"time"
)

// auditSkor adalah satu baris audit_log untuk kelompok uji, urut waktu naik.
type auditSkor struct {
	aktor, aksi string
	waktu       time.Time
	lama, baru  []byte
}

func bacaAuditSkor(t *testing.T, db *sql.DB, kode string) []auditSkor {
	t.Helper()
	rows, err := db.Query(`SELECT aktor, aksi, waktu, nilai_lama, nilai_baru FROM audit_log
		WHERE kode_kelompok = $1 AND aksi IN ('SKOR_DISIMPAN','SKOR_DIKIRIM') ORDER BY id`, kode)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []auditSkor
	for rows.Next() {
		var a auditSkor
		if err := rows.Scan(&a.aktor, &a.aksi, &a.waktu, &a.lama, &a.baru); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

func sebagaiSkor(t *testing.T, mentah []byte) []SkorItem {
	t.Helper()
	var s []SkorItem
	if err := json.Unmarshal(mentah, &s); err != nil {
		t.Fatalf("nilai audit bukan daftar skor: %q: %v", mentah, err)
	}
	return s
}

// AC-9: simpan dan kirim skor meninggalkan jejak audit (aktor, waktu, nilai lama -> baru),
// dan nilai gabungan akhir sama dengan hitung ulang dari skor yang dikirim.
func TestAC9_AuditSkorDisimpanDanDikirim(t *testing.T) {
	db := bukaDBTes(t)
	d := siapkanData(t, db, 2)
	repo := NewPenilaianRepo(db)
	ctx := context.Background()
	mulai := time.Now().Add(-time.Minute)

	skor := func(n ...int) []SkorItem {
		out := make([]SkorItem, len(n))
		for i, v := range n {
			out[i] = SkorItem{KriteriaID: d.kriteria[i], Nilai: v}
		}
		return out
	}
	draf1, draf2 := skor(60, 70, 80), skor(65, 75, 85)

	// 1) Simpan pertama: tidak ada nilai lama.
	if _, err := repo.SimpanDrafTx(ctx, d.penugasan[0], d.penilai[0], "c1", draf1); err != nil {
		t.Fatal(err)
	}
	// 2) Simpan kedua: nilai lama = draf1, nilai baru = draf2.
	if _, err := repo.SimpanDrafTx(ctx, d.penugasan[0], d.penilai[0], "c2", draf2); err != nil {
		t.Fatal(err)
	}
	// 3) Penyimpanan oleh bukan pemilik gagal dan tidak boleh menulis audit.
	if _, err := repo.SimpanDrafTx(ctx, d.penugasan[0], d.penilai[1], "x", draf1); !errors.Is(err, ErrBukanMilik) {
		t.Fatalf("err = %v, want ErrBukanMilik", err)
	}
	// 4) Dua penilai mengirim.
	if err := d.kirim(db, 0, 60, 70, 80); err != nil {
		t.Fatal(err)
	}
	if err := d.kirim(db, 1, 90, 80, 70); err != nil {
		t.Fatal(err)
	}

	log := bacaAuditSkor(t, db, d.kode)
	wantAksi := []string{"SKOR_DISIMPAN", "SKOR_DISIMPAN", "SKOR_DIKIRIM", "SKOR_DIKIRIM"}
	if len(log) != len(wantAksi) {
		t.Fatalf("jumlah baris audit = %d, want %d (gagal simpan tidak boleh mencatat)", len(log), len(wantAksi))
	}
	for i, a := range log {
		if a.aksi != wantAksi[i] {
			t.Errorf("baris %d aksi = %s, want %s", i, a.aksi, wantAksi[i])
		}
		if a.waktu.Before(mulai) || a.waktu.After(time.Now().Add(time.Minute)) {
			t.Errorf("baris %d waktu %v di luar jendela tes", i, a.waktu)
		}
		if i > 0 && a.waktu.Before(log[i-1].waktu) {
			t.Errorf("baris %d waktu mundur", i)
		}
	}
	if log[0].aktor != d.penilai[0] || log[1].aktor != d.penilai[0] ||
		log[2].aktor != d.penilai[0] || log[3].aktor != d.penilai[1] {
		t.Errorf("aktor audit salah: %s %s %s %s", log[0].aktor, log[1].aktor, log[2].aktor, log[3].aktor)
	}

	if log[0].lama != nil {
		t.Errorf("simpan pertama: nilai_lama = %s, want NULL", log[0].lama)
	}
	if got := sebagaiSkor(t, log[0].baru); !reflect.DeepEqual(got, draf1) {
		t.Errorf("simpan pertama: nilai_baru = %v, want %v", got, draf1)
	}
	if got := sebagaiSkor(t, log[1].lama); !reflect.DeepEqual(got, draf1) {
		t.Errorf("simpan kedua: nilai_lama = %v, want %v", got, draf1)
	}
	if got := sebagaiSkor(t, log[1].baru); !reflect.DeepEqual(got, draf2) {
		t.Errorf("simpan kedua: nilai_baru = %v, want %v", got, draf2)
	}
	// Kirim penilai 0: nilai lama = draf2 (tersimpan), nilai baru = skor yang dikirim.
	if got := sebagaiSkor(t, log[2].lama); !reflect.DeepEqual(got, draf2) {
		t.Errorf("kirim penilai 0: nilai_lama = %v, want %v", got, draf2)
	}
	if got := sebagaiSkor(t, log[2].baru); !reflect.DeepEqual(got, skor(60, 70, 80)) {
		t.Errorf("kirim penilai 0: nilai_baru = %v", got)
	}
	if log[3].lama != nil {
		t.Errorf("kirim penilai 1 (belum pernah menyimpan): nilai_lama = %s, want NULL", log[3].lama)
	}
	if got := sebagaiSkor(t, log[3].baru); !reflect.DeepEqual(got, skor(90, 80, 70)) {
		t.Errorf("kirim penilai 1: nilai_baru = %v", got)
	}

	// Nilai akhir = hitung ulang independen dari skor berstatus dikirim di database.
	rows, err := db.Query(`
		SELECT pg.penilai, s.kriteria_id, s.nilai FROM skor s
		JOIN penilaian pn ON pn.id = s.penilaian_id AND pn.status = 'dikirim'
		JOIN penugasan pg ON pg.id = pn.penugasan_id
		WHERE pg.kode_kelompok = $1 AND pg.komponen = $2`, d.kode, komponenUji)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	jumlah := map[int64]int{}
	banyak := map[string]bool{}
	for rows.Next() {
		var p string
		var k int64
		var n int
		if err := rows.Scan(&p, &k, &n); err != nil {
			t.Fatal(err)
		}
		jumlah[k] += n
		banyak[p] = true
	}
	total := new(big.Rat)
	for i, k := range d.kriteria {
		rata := big.NewRat(int64(jumlah[k]), int64(len(banyak)))
		total.Add(total, new(big.Rat).Mul(rata, big.NewRat(int64(d.bobot[i]), 100)))
	}
	want := total.FloatString(2)
	if want != d.nilaiHarapan([]int{60, 70, 80}, []int{90, 80, 70}) {
		t.Fatalf("hitung ulang %s tidak sama dengan pembanding tes", want)
	}
	_, gabungan := d.statusDB(t, db)
	if !gabungan.Valid || gabungan.String != want {
		t.Errorf("nilai_gabungan = %v, hitung ulang dari skor terkirim = %s", gabungan, want)
	}
}
