package repository

import (
	"context"
	"testing"
)

func TestPenggunaRepoGetByIdentitasMemuatKodeKelompokMahasiswa(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	kode := kodeUnik(t)
	nrp := "N-" + kode
	dosen := "D-" + kode

	for _, q := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO kelompok (kode_kelompok, nama) VALUES ($1, $2)`, []any{kode, "Kelompok " + kode}},
		{`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, $2, 'mahasiswa', 'x')`, []any{nrp, "Mahasiswa Uji"}},
		{`INSERT INTO anggota_kelompok (nrp, kode_kelompok) VALUES ($1, $2)`, []any{nrp, kode}},
		{`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, $2, 'dosen', 'x')`, []any{dosen, "Dosen Uji"}},
	} {
		if _, err := db.ExecContext(ctx, q.query, q.args...); err != nil {
			t.Fatal(err)
		}
	}

	repo := NewPenggunaRepo(db)
	mahasiswa, err := repo.GetByIdentitas(ctx, nrp)
	if err != nil {
		t.Fatal(err)
	}
	if mahasiswa == nil || mahasiswa.KodeKelompok == nil || *mahasiswa.KodeKelompok != kode {
		t.Fatalf("mahasiswa.KodeKelompok = %v, want %q", mahasiswa, kode)
	}

	penggunaNonMahasiswa, err := repo.GetByIdentitas(ctx, dosen)
	if err != nil {
		t.Fatal(err)
	}
	if penggunaNonMahasiswa == nil || penggunaNonMahasiswa.KodeKelompok != nil {
		t.Fatalf("dosen.KodeKelompok = %v, want nil", penggunaNonMahasiswa)
	}
}
