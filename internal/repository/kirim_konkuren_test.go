package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

// Empat penilai mengirim skor bersamaan pada satu kelompok x komponen, diulang 100 putaran.
// Di akhir SETIAP putaran, nilai_gabungan, perlu_kalibrasi, dan nilai_total tiap penilai
// dibandingkan dengan perhitungan acuan big.Rat dari skor putaran itu (target Proposal F:
// 100 dari 100 putaran sama dengan acuan, 0 deadlock, 0 galat).
func TestKirimParalel4Goroutine100Putaran(t *testing.T) {
	if testing.Short() {
		t.Skip("tes konkurensi panjang dilewati pada -short")
	}
	db := bukaDBTes(t)
	d := siapkanData(t, db, 4)

	const penilai, putaran = 4, 100
	// Skor 50..70 sehingga selisih antarpenilai tidak pernah melewati 20 (tidak perlu kalibrasi).
	skorPutaran := func(p, r int) []int {
		s := make([]int, 3)
		for i := range s {
			s[i] = 50 + (p*7+r*3+i*5)%21
		}
		return s
	}

	skorR := make([][]int, penilai)
	for r := 0; r < putaran; r++ {
		for p := 0; p < penilai; p++ {
			skorR[p] = skorPutaran(p, r)
		}

		galat := make([]error, penilai)
		mulai := make(chan struct{})
		var wg sync.WaitGroup
		for p := 0; p < penilai; p++ {
			wg.Add(1)
			go func(p int, s []int) {
				defer wg.Done()
				<-mulai
				if err := d.kirim(db, p, s...); err != nil {
					galat[p] = fmt.Errorf("putaran %d penilai %d: %w", r, p+1, err)
				}
			}(p, skorR[p])
		}
		close(mulai)
		wg.Wait()
		for _, err := range galat {
			if err != nil {
				t.Fatal(err)
			}
		}

		status, nilai := d.statusDB(t, db)
		if want := d.nilaiHarapan(skorR...); status != "berjalan" || !nilai.Valid || nilai.String != want {
			t.Fatalf("putaran %d: nilai_gabungan = %v (status %s), want %s", r, nilai, status, want)
		}
		var perlu bool
		if err := db.QueryRow(`SELECT perlu_kalibrasi FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`,
			d.kode, komponenUji).Scan(&perlu); err != nil {
			t.Fatal(err)
		}
		if perlu {
			t.Fatalf("putaran %d: perlu_kalibrasi menyala padahal selisih skor tidak pernah melewati 20", r)
		}
		for p := 0; p < penilai; p++ {
			var total string
			if err := db.QueryRow(`SELECT nilai_total::text FROM penugasan WHERE id = $1`, d.penugasan[p]).Scan(&total); err != nil {
				t.Fatal(err)
			}
			if want := d.nilaiHarapan(skorR[p]); total != want {
				t.Fatalf("putaran %d: nilai_total penilai %d = %s, want %s", r, p+1, total, want)
			}
		}
	}

	var dikirim int
	if err := db.QueryRow(`
		SELECT count(*) FROM penilaian pn JOIN penugasan p ON p.id = pn.penugasan_id
		WHERE p.kode_kelompok = $1 AND pn.status = 'dikirim'`, d.kode).Scan(&dikirim); err != nil {
		t.Fatal(err)
	}
	if dikirim != penilai {
		t.Fatalf("penilaian dikirim = %d, want %d", dikirim, penilai)
	}
	t.Logf("%d dari %d putaran sama persis dengan acuan big.Rat", putaran, putaran)
}

// Revisi skor dan finalisasi berlomba pada 200 kelompok. Hanya dua urutan yang sah:
// finalisasi lebih dulu (kirim ditolak ErrNilaiTerkunci, nilai memakai skor lama), atau
// kirim lebih dulu (nilai memakai skor revisi). Hasil campuran tidak boleh pernah terjadi.
func TestKirimLawanFinalisasi200Putaran(t *testing.T) {
	if testing.Short() {
		t.Skip("tes konkurensi panjang dilewati pada -short")
	}
	db := bukaDBTes(t)
	repo := NewFinalisasiRepo(db)
	ctx := context.Background()

	const putaran = 200
	lama0 := []int{80, 70, 90}
	skor1 := []int{90, 75, 80}
	revisi := []int{85, 72, 88} // selisih terhadap skor1 tetap di bawah 20

	kirimDulu, finalDulu := 0, 0
	for r := 0; r < putaran; r++ {
		d := siapFinal(t, db)

		var hasil *HasilItem
		var errFinal, errKirim error
		mulai := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-mulai
			hasil, errFinal = repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		}()
		go func() {
			defer wg.Done()
			<-mulai
			errKirim = d.kirim(db, 0, revisi...)
		}()
		close(mulai)
		wg.Wait()

		if errFinal != nil {
			t.Fatalf("putaran %d: finalisasi: %v", r, errFinal)
		}

		var wantNilai, wantTotal0 string
		switch {
		case errKirim == nil:
			kirimDulu++
			wantNilai = d.nilaiHarapan(revisi, skor1)
			wantTotal0 = d.nilaiHarapan(revisi)
		case errors.Is(errKirim, ErrNilaiTerkunci):
			finalDulu++
			wantNilai = d.harapan
			wantTotal0 = d.nilaiHarapan(lama0)
		default:
			t.Fatalf("putaran %d: kirim: galat tak terduga: %v", r, errKirim)
		}

		if hasil.Status != "final" || hasil.NilaiGabungan == nil || *hasil.NilaiGabungan != wantNilai {
			t.Fatalf("putaran %d: hasil = %+v nilai=%v, want final/%s (kirim err=%v)",
				r, hasil, hasil.NilaiGabungan, wantNilai, errKirim)
		}
		status, nilai := d.statusDB(t, db)
		if status != "final" || nilai.String != wantNilai {
			t.Fatalf("putaran %d: db status=%s nilai=%v, want final/%s", r, status, nilai, wantNilai)
		}
		var total0, total1 string
		if err := db.QueryRow(`SELECT nilai_total::text FROM penugasan WHERE id = $1`, d.penugasan[0]).Scan(&total0); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT nilai_total::text FROM penugasan WHERE id = $1`, d.penugasan[1]).Scan(&total1); err != nil {
			t.Fatal(err)
		}
		if total0 != wantTotal0 || total1 != d.nilaiHarapan(skor1) {
			t.Fatalf("putaran %d: nilai_total = %s/%s, want %s/%s", r, total0, total1, wantTotal0, d.nilaiHarapan(skor1))
		}
		if n := d.jumlahAudit(t, db, "FINALISASI"); n != 1 {
			t.Fatalf("putaran %d: audit FINALISASI = %d, want 1", r, n)
		}
	}
	t.Logf("kirim lebih dulu: %d putaran, finalisasi lebih dulu: %d putaran", kirimDulu, finalDulu)
}
