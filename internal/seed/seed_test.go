package seed

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"testing/fstest"

	seeddata "github.com/AlsDei/Capstone_RubrikPenilaian/db/seed"
)

type hasilSQL int64

func (hasilSQL) LastInsertId() (int64, error)   { return 0, nil }
func (h hasilSQL) RowsAffected() (int64, error) { return int64(h), nil }

// fakeDB meniru ON CONFLICT DO NOTHING dan pencarian peran/kelompok.
type fakeDB struct {
	ada    map[string]bool
	peran  map[string]string
	grup   map[string]string
	hashes []string
}

func (f *fakeDB) init() {
	if f.ada == nil {
		f.ada, f.peran, f.grup = map[string]bool{}, map[string]string{}, map[string]string{}
	}
}

func (f *fakeDB) ExecContext(_ context.Context, q string, args ...any) (sql.Result, error) {
	f.init()
	tabel := strings.Fields(q[strings.Index(q, "INTO")+4:])[0]
	k := tabel + "/" + args[0].(string)
	if f.ada[k] {
		return hasilSQL(0), nil
	}
	f.ada[k] = true
	switch tabel {
	case "pengguna":
		f.peran[args[0].(string)] = args[2].(string)
		f.hashes = append(f.hashes, args[3].(string))
	case "anggota_kelompok":
		f.grup[args[0].(string)] = args[1].(string)
	}
	return hasilSQL(1), nil
}

func (f *fakeDB) Cari(_ context.Context, q, arg string) (string, bool, error) {
	f.init()
	if strings.Contains(q, "FROM pengguna") {
		v, ok := f.peran[arg]
		return v, ok, nil
	}
	v, ok := f.grup[arg]
	return v, ok, nil
}

// fsBagus meniru bentuk berkas seed dosen: kolom tambahan dan urutan kolom berbeda harus diterima.
func fsBagus() fstest.MapFS {
	return fstest.MapFS{
		"koordinator.csv":      {Data: []byte("identitas,nama\nK1,Koor\n")},
		"dosen.csv":            {Data: []byte("kode_dosen,nama,email\nD1,\"Dr. Dosen, M.Kom.\",d1@x.test\n")},
		"mitra.csv":            {Data: []byte("kode_mitra,nama,kontak_email\nM1,Mitra,m1@x.test\n")},
		"mahasiswa.csv":        {Data: []byte("nrp,nama,email,angkatan,ipk\n111,Mhs,a@x.test,2023,3.50\n")},
		"kelompok.csv":         {Data: []byte("kode_kelompok,nama,pembimbing\nCP-01,Tim 01,D1\n")},
		"anggota_kelompok.csv": {Data: []byte("kode_kelompok,nrp,nama\nCP-01,111,Mhs\n")},
	}
}

func TestRunImporSemua(t *testing.T) {
	db := &fakeDB{}
	hs, err := Run(context.Background(), db, fsBagus(), "HASH")
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 6 {
		t.Fatalf("hasil %d berkas, want 6", len(hs))
	}
	for _, h := range hs {
		if h.Baru != 1 || len(h.Galat) != 0 {
			t.Errorf("%s: baru=%d galat=%v, want baru=1", h.Berkas, h.Baru, h.Galat)
		}
	}
	for id, want := range map[string]string{"K1": "koordinator", "D1": "dosen", "M1": "mitra", "111": "mahasiswa"} {
		if db.peran[id] != want {
			t.Errorf("peran %s = %q, want %q", id, db.peran[id], want)
		}
	}
	if db.grup["111"] != "CP-01" {
		t.Errorf("anggota 111 di %q, want CP-01", db.grup["111"])
	}
	for _, h := range db.hashes {
		if h != "HASH" {
			t.Fatalf("hash tidak diteruskan: %q", h)
		}
	}
}

// Data seed dosen yang tersemat harus masuk utuh: 8 dosen, 12 mitra, 42 mahasiswa, 9 kelompok, 41 anggota.
func TestSeedTersematMasukUtuh(t *testing.T) {
	hs, err := Run(context.Background(), &fakeDB{}, seeddata.FS, "H")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"koordinator.csv": 1, "dosen.csv": 8, "mitra.csv": 12, "mahasiswa.csv": 42, "kelompok.csv": 9, "anggota_kelompok.csv": 41}
	for _, h := range hs {
		if h.Baru != want[h.Berkas] || len(h.Galat) != 0 {
			t.Errorf("%s: baru=%d galat=%v, want baru=%d", h.Berkas, h.Baru, h.Galat, want[h.Berkas])
		}
	}
}

func TestRunIdempoten(t *testing.T) {
	db := &fakeDB{}
	if _, err := Run(context.Background(), db, fsBagus(), "H"); err != nil {
		t.Fatal(err)
	}
	hs, err := Run(context.Background(), db, fsBagus(), "H")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hs {
		if h.Baru != 0 || h.Dilewati == 0 {
			t.Errorf("%s: baru=%d dilewati=%d, want 0 baru", h.Berkas, h.Baru, h.Dilewati)
		}
	}
}

func TestBarisRusakDilaporkanBarisLainMasuk(t *testing.T) {
	fsys := fsBagus()
	fsys["mahasiswa.csv"] = &fstest.MapFile{Data: []byte(strings.Join([]string{
		"nrp,nama,email,angkatan,ipk",
		"111,Mhs,a@x.test,2023,3.50",
		",Tanpa Nrp,b@x.test,2023,3.00",                         // nrp kosong
		"112,Kurang Kolom",                                      // kolom kurang
		strings.Repeat("1", 65) + ",Panjang,c@x.test,2023,3.10", // nrp > 64
		"113,Mhs Tiga,d@x.test,2023,3.20",
	}, "\n") + "\n")}
	hs, err := Run(context.Background(), &fakeDB{}, fsys, "H")
	if err != nil {
		t.Fatal(err)
	}
	m := hs[3]
	if m.Berkas != "mahasiswa.csv" || m.Baru != 2 {
		t.Errorf("%s baru = %d, want mahasiswa.csv baru 2", m.Berkas, m.Baru)
	}
	if len(m.Galat) != 3 {
		t.Fatalf("galat = %d (%v), want 3", len(m.Galat), m.Galat)
	}
	if m.Galat[0].Baris != 3 {
		t.Errorf("nomor baris salah: %+v", m.Galat[0])
	}
}

func TestHeaderTanpaKolomWajibFatal(t *testing.T) {
	fsys := fsBagus()
	fsys["kelompok.csv"] = &fstest.MapFile{Data: []byte("kode,nama\nCP-01,x\n")}
	if _, err := Run(context.Background(), &fakeDB{}, fsys, "H"); err == nil {
		t.Fatal("header tanpa kode_kelompok seharusnya galat fatal")
	}
}

func TestBerkasHilangFatal(t *testing.T) {
	fsys := fsBagus()
	delete(fsys, "anggota_kelompok.csv")
	if _, err := Run(context.Background(), &fakeDB{}, fsys, "H"); err == nil {
		t.Fatal("berkas hilang seharusnya galat fatal")
	}
}

func TestBOMDiterima(t *testing.T) {
	fsys := fsBagus()
	fsys["kelompok.csv"] = &fstest.MapFile{Data: []byte("\ufeffkode_kelompok,nama,pembimbing\nCP-01,Tim 01,D1\n")}
	if _, err := Run(context.Background(), &fakeDB{}, fsys, "H"); err != nil {
		t.Fatal(err)
	}
}

func TestAnggotaBukanMahasiswaDanPindahKelompokDilaporkan(t *testing.T) {
	fsys := fsBagus()
	fsys["anggota_kelompok.csv"] = &fstest.MapFile{Data: []byte(strings.Join([]string{
		"kode_kelompok,nrp,nama",
		"CP-01,111,Mhs",
		"CP-01,111,Mhs",   // sama persis: dilewati, bukan galat
		"CP-02,111,Mhs",   // mahasiswa sama, kelompok lain: galat
		"CP-01,D1,Dosen",  // dosen: galat
		"CP-01,999,Hantu", // tidak ada di mahasiswa.csv: galat
	}, "\n") + "\n")}
	hs, err := Run(context.Background(), &fakeDB{}, fsys, "H")
	if err != nil {
		t.Fatal(err)
	}
	a := hs[5]
	if a.Baru != 1 || a.Dilewati != 1 || len(a.Galat) != 3 {
		t.Fatalf("baru=%d dilewati=%d galat=%v, want 1/1/3 galat", a.Baru, a.Dilewati, a.Galat)
	}
}
