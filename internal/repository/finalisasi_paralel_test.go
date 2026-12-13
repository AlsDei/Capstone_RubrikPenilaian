package repository

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

// 20 koordinator menekan finalisasi bersamaan: tepat satu berhasil, sisanya ditolak
// karena status sudah final. Tidak boleh ada yang kena SEDANG_DIPROSES (AC issue 4).
func TestFinalisasiParalel20Goroutine(t *testing.T) {
	db := bukaDBTes(t)
	d := siapFinal(t, db)
	repo := NewFinalisasiRepo(db)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const n = 20
	hasil := make([]*HasilItem, n)
	galat := make([]error, n)
	mulai := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-mulai
			hasil[i], galat[i] = repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		}(i)
	}
	close(mulai)
	wg.Wait()

	berhasil := 0
	for i := 0; i < n; i++ {
		switch {
		case galat[i] == nil:
			berhasil++
			h := hasil[i]
			if h.Status != "final" || h.NilaiGabungan == nil || *h.NilaiGabungan != d.harapan {
				t.Fatalf("goroutine %d: hasil salah: %+v", i, h)
			}
		case errors.Is(galat[i], ErrSedangDiproses):
			t.Fatalf("goroutine %d: ErrSedangDiproses, antrean kunci seharusnya selesai jauh sebelum 5 detik", i)
		case errors.Is(galat[i], domain.ErrStatusTidakValid):
			// yang kalah: membaca status final setelah kunci terlepas
		default:
			t.Fatalf("goroutine %d: galat tak terduga: %v", i, galat[i])
		}
	}
	if berhasil != 1 {
		t.Fatalf("yang berhasil = %d, want tepat 1", berhasil)
	}

	status, nilai := d.statusDB(t, db)
	if status != "final" || nilai.String != d.harapan {
		t.Fatalf("db: status=%s nilai=%v, want final/%s", status, nilai, d.harapan)
	}
	if n := d.jumlahAudit(t, db, "FINALISASI"); n != 1 {
		t.Fatalf("baris audit FINALISASI = %d, want 1", n)
	}
}

// Penilai mengirim ulang skor saat finalisasi memegang kunci: kirim harus menunggu,
// lalu ditolak karena nilai sudah terkunci, dan nilai final tidak berubah.
func TestKirimSaatFinalisasiBerjalan(t *testing.T) {
	db := bukaDBTes(t)
	d := siapFinal(t, db)

	terkunci := make(chan struct{})
	lepas := make(chan struct{})
	var lepasSekali sync.Once
	lepasFn := func() { lepasSekali.Do(func() { close(lepas) }) }
	defer lepasFn()

	repo := &finalisasiRepo{db: db, hook: hookTes{setelahKunci: func() {
		close(terkunci)
		<-lepas
	}}}

	finalCh := make(chan error, 1)
	go func() {
		_, err := repo.Finalisasi(context.Background(), d.koordinator, d.kode, komponenUji)
		finalCh <- err
	}()
	select {
	case <-terkunci:
	case <-time.After(10 * time.Second):
		t.Fatal("finalisasi tidak mencapai titik setelah kunci")
	}

	kirimCh := make(chan error, 1)
	go func() { kirimCh <- d.kirim(db, 0, 100, 100, 100) }()

	// Selama kunci ditahan, kirim tidak boleh selesai (kunci baris hasil di langkah pertama).
	select {
	case err := <-kirimCh:
		t.Fatalf("kirim selesai (err=%v) padahal finalisasi masih memegang kunci", err)
	case <-time.After(500 * time.Millisecond):
	}

	lepasFn()
	if err := <-finalCh; err != nil {
		t.Fatalf("finalisasi: %v", err)
	}
	select {
	case err := <-kirimCh:
		if !errors.Is(err, ErrNilaiTerkunci) {
			t.Fatalf("kirim setelah finalisasi: err = %v, want ErrNilaiTerkunci", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("kirim tidak selesai setelah kunci dilepas")
	}

	status, nilai := d.statusDB(t, db)
	if status != "final" || nilai.String != d.harapan {
		t.Fatalf("db: status=%s nilai=%v, want final/%s", status, nilai, d.harapan)
	}
	var total string
	if err := db.QueryRow(`SELECT nilai_total::text FROM penugasan WHERE id = $1`, d.penugasan[0]).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if want := d.nilaiHarapan([]int{80, 70, 90}); total != want {
		t.Fatalf("nilai_total penilai 1 = %s, want %s (skor 100 tidak boleh masuk)", total, want)
	}
}

// Jeda disisipkan di tengah finalisasi (sesudah membaca skor, sebelum menghitung dan UPDATE status).
// Selama jeda, penilai mencoba mengubah skor: perubahan harus tertahan sampai COMMIT, nilai final
// tidak tercampur data "setengah baru", dan kirim sesudahnya ditolak ErrNilaiTerkunci (Proposal F).
func TestKirimSaatFinalisasiDiTengah(t *testing.T) {
	db := bukaDBTes(t)
	d := siapFinal(t, db)

	setelahBaca := make(chan struct{})
	lepas := make(chan struct{})
	var lepasSekali sync.Once
	lepasFn := func() { lepasSekali.Do(func() { close(lepas) }) }
	defer lepasFn()

	repo := &finalisasiRepo{db: db, hook: hookTes{setelahBacaSkor: func() {
		close(setelahBaca)
		<-lepas
	}}}

	finalCh := make(chan error, 1)
	go func() {
		_, err := repo.Finalisasi(context.Background(), d.koordinator, d.kode, komponenUji)
		finalCh <- err
	}()
	select {
	case <-setelahBaca:
	case <-time.After(10 * time.Second):
		t.Fatal("finalisasi tidak mencapai titik setelah baca skor")
	}

	kirimCh := make(chan error, 1)
	go func() { kirimCh <- d.kirim(db, 0, 100, 100, 100) }()

	// Perubahan skor harus tertahan selama transaksi finalisasi belum COMMIT.
	select {
	case err := <-kirimCh:
		t.Fatalf("kirim selesai (err=%v) padahal finalisasi sedang berada di antara baca skor dan UPDATE status", err)
	case <-time.After(500 * time.Millisecond):
	}

	lepasFn()
	if err := <-finalCh; err != nil {
		t.Fatalf("finalisasi: %v", err)
	}
	select {
	case err := <-kirimCh:
		if !errors.Is(err, ErrNilaiTerkunci) {
			t.Fatalf("kirim setelah finalisasi: err = %v, want ErrNilaiTerkunci", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("kirim tidak selesai setelah kunci dilepas")
	}

	status, nilai := d.statusDB(t, db)
	if status != "final" || nilai.String != d.harapan {
		t.Fatalf("db: status=%s nilai=%v, want final/%s", status, nilai, d.harapan)
	}
	var total string
	if err := db.QueryRow(`SELECT nilai_total::text FROM penugasan WHERE id = $1`, d.penugasan[0]).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if want := d.nilaiHarapan([]int{80, 70, 90}); total != want {
		t.Fatalf("nilai_total penilai 1 = %s, want %s (skor 100 tidak boleh masuk)", total, want)
	}
	if n := d.jumlahAudit(t, db, "FINALISASI"); n != 1 {
		t.Fatalf("baris audit FINALISASI = %d, want 1", n)
	}
}

// Galat tepat sebelum COMMIT membatalkan semuanya: status, nilai_total, dan audit
// tidak berubah, dan kunci terlepas sehingga finalisasi berikutnya berhasil.
func TestFinalisasiGalatSebelumCommit(t *testing.T) {
	db := bukaDBTes(t)
	d := siapFinal(t, db)

	// nilai_total sengaja basi: bila transaksi bocor, finalisasi akan memperbaikinya jadi bukan 0.
	if _, err := db.Exec(`UPDATE penugasan SET nilai_total = 0 WHERE kode_kelompok = $1`, d.kode); err != nil {
		t.Fatal(err)
	}

	boom := errors.New("galat buatan sebelum commit")
	rusak := &finalisasiRepo{db: db, hook: hookTes{sebelumCommit: func() error { return boom }}}
	if _, err := rusak.Finalisasi(context.Background(), d.koordinator, d.kode, komponenUji); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want galat buatan", err)
	}

	status, nilai := d.statusDB(t, db)
	if status != "berjalan" || nilai.String != d.harapan {
		t.Fatalf("setelah rollback: status=%s nilai=%v, want berjalan/%s", status, nilai, d.harapan)
	}
	if n := d.jumlahAudit(t, db, "FINALISASI"); n != 0 {
		t.Fatalf("audit FINALISASI = %d, want 0 (audit harus ikut batal)", n)
	}
	var nol int
	if err := db.QueryRow(`SELECT count(*) FROM penugasan WHERE kode_kelompok = $1 AND nilai_total = 0`, d.kode).Scan(&nol); err != nil {
		t.Fatal(err)
	}
	if nol != 2 {
		t.Fatalf("penugasan dengan nilai_total 0 = %d, want 2 (update harus ikut batal)", nol)
	}

	// Kunci harus sudah lepas: finalisasi normal berhasil tanpa menunggu 5 detik.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	h, err := NewFinalisasiRepo(db).Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
	if err != nil || h.Status != "final" {
		t.Fatalf("finalisasi setelah rollback: h=%+v err=%v", h, err)
	}
}
