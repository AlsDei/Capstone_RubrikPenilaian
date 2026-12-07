// Package seed mengimpor CSV seed bersama dari dosen: akun, kelompok, dan anggota (BASE-01, BASE-04, E10).
//
// Berkas dosen.csv, mitra.csv, mahasiswa.csv, kelompok.csv, dan anggota_kelompok.csv dibaca apa adanya
// (Kamus Data bagian 6). Kolom dicari menurut nama header; kolom lain (email, angkatan, ipk, pembimbing)
// diabaikan dan ipk tidak pernah disimpan karena data sensitif. koordinator.csv milik tim, karena seed
// dosen tidak memuat akun koordinator.
//
// Sifat impor:
//   - idempoten: baris yang sudah ada dilewati (ON CONFLICT DO NOTHING), jadi aman dijalankan berulang;
//   - parsial: baris rusak dilaporkan dan dilewati, baris lain tetap masuk.
//
// Kata sandi tidak ada di CSV. Semua akun seed memakai satu kata sandi dari env SEED_PASSWORD
// (di-hash bcrypt sekali oleh pemanggil), supaya tidak ada rahasia di repositori.
package seed

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"unicode/utf8"
)

// DB adalah akses database yang dibutuhkan impor; dipisah agar mudah dites.
type DB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	// Cari menjalankan kueri satu kolom teks dengan satu argumen; found=false bila tidak ada baris.
	Cari(ctx context.Context, query, arg string) (nilai string, found bool, err error)
}

// Querier dipenuhi oleh *sql.DB dan *sql.Tx.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// NewDB membungkus *sql.DB (atau *sql.Tx) menjadi DB.
func NewDB(q Querier) DB { return sqlDB{q} }

type sqlDB struct{ Querier }

func (d sqlDB) Cari(ctx context.Context, query, arg string) (string, bool, error) {
	var v string
	err := d.QueryRowContext(ctx, query, arg).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, err
}

// Galat satu baris CSV yang gagal diimpor.
type Galat struct {
	Baris  int    `json:"baris"`
	Alasan string `json:"alasan"`
}

// Hasil ringkasan impor satu berkas.
type Hasil struct {
	Berkas   string
	Baru     int
	Dilewati int     // sudah ada (idempoten)
	Galat    []Galat // baris rusak (Kamus Data bagian 5)
}

type tabel struct {
	berkas string
	kolom  []string // kolom yang dibaca, dicari menurut nama header; urutan dan kolom lain bebas
	cek    func(rec []string) error
	// sisip mengembalikan baru=true bila baris benar-benar ditambahkan, false bila sudah ada.
	sisip func(ctx context.Context, db DB, rec []string, hash string) (baru bool, err error)
}

// akun membuat tabel impor pengguna dengan peran tetap per berkas.
func akun(berkas, kolomID, peran string) tabel {
	return tabel{
		berkas: berkas,
		kolom:  []string{kolomID, "nama"},
		cek: func(r []string) error {
			if err := wajib(r, kolomID, "nama"); err != nil {
				return err
			}
			if utf8.RuneCountInString(r[0]) > 64 {
				return fmt.Errorf("%s lebih dari 64 karakter", kolomID)
			}
			return nil
		},
		sisip: func(ctx context.Context, db DB, r []string, hash string) (bool, error) {
			return sisipBaru(ctx, db,
				`INSERT INTO pengguna (identitas, nama, peran, password_hash, harus_ganti_password) VALUES ($1, $2, $3, $4, TRUE)
				 ON CONFLICT (identitas) DO NOTHING`, r[0], r[1], peran, hash)
		},
	}
}

var urutan = []tabel{
	akun("koordinator.csv", "identitas", "koordinator"),
	akun("dosen.csv", "kode_dosen", "dosen"),
	akun("mitra.csv", "kode_mitra", "mitra"),
	akun("mahasiswa.csv", "nrp", "mahasiswa"),
	{
		berkas: "kelompok.csv",
		kolom:  []string{"kode_kelompok", "nama"},
		cek:    func(r []string) error { return wajib(r, "kode_kelompok", "nama") },
		sisip: func(ctx context.Context, db DB, r []string, _ string) (bool, error) {
			return sisipBaru(ctx, db,
				`INSERT INTO kelompok (kode_kelompok, nama) VALUES ($1, $2)
				 ON CONFLICT (kode_kelompok) DO NOTHING`, r[0], r[1])
		},
	},
	{
		berkas: "anggota_kelompok.csv",
		kolom:  []string{"nrp", "kode_kelompok"},
		cek:    func(r []string) error { return wajib(r, "nrp", "kode_kelompok") },
		sisip: func(ctx context.Context, db DB, r []string, _ string) (bool, error) {
			// Hanya mahasiswa yang boleh menjadi anggota kelompok (1 mahasiswa = 1 kelompok).
			peran, ada, err := db.Cari(ctx, `SELECT peran FROM pengguna WHERE identitas = $1`, r[0])
			if err != nil {
				return false, err
			}
			if !ada {
				return false, fmt.Errorf("nrp %s tidak ada di mahasiswa.csv", r[0])
			}
			if peran != "mahasiswa" {
				return false, fmt.Errorf("%s berperan %s, bukan mahasiswa", r[0], peran)
			}
			baru, err := sisipBaru(ctx, db,
				`INSERT INTO anggota_kelompok (nrp, kode_kelompok) VALUES ($1, $2)
				 ON CONFLICT (nrp) DO NOTHING`, r[0], r[1])
			if err != nil || baru {
				return baru, err
			}
			// Sudah terdaftar: aman bila kelompoknya sama, galat bila berbeda.
			kel, _, err := db.Cari(ctx, `SELECT kode_kelompok FROM anggota_kelompok WHERE nrp = $1`, r[0])
			if err != nil {
				return false, err
			}
			if kel != r[1] {
				return false, fmt.Errorf("nrp %s sudah ada di kelompok %s, bukan %s", r[0], kel, r[1])
			}
			return false, nil
		},
	},
}

// Run mengimpor berkas sesuai urutan dari fsys: akun, kelompok, lalu anggota (urutan penting karena FK).
// Galat dikembalikan hanya untuk kegagalan fatal (berkas hilang, header salah, database mati);
// baris rusak dicatat di Hasil.Galat.
func Run(ctx context.Context, db DB, fsys fs.FS, passwordHash string) ([]Hasil, error) {
	var semua []Hasil
	for _, t := range urutan {
		h, err := impor(ctx, db, fsys, t, passwordHash)
		if err != nil {
			return semua, fmt.Errorf("%s: %w", t.berkas, err)
		}
		semua = append(semua, h)
	}
	return semua, nil
}

func impor(ctx context.Context, db DB, fsys fs.FS, t tabel, hash string) (Hasil, error) {
	h := Hasil{Berkas: t.berkas}
	f, err := fsys.Open(t.berkas)
	if err != nil {
		return h, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // jumlah kolom diperiksa sendiri agar baris rusak bisa dilaporkan
	r.TrimLeadingSpace = true

	header, err := r.Read()
	if err != nil {
		return h, fmt.Errorf("header tidak terbaca: %w", err)
	}
	header[0] = strings.TrimPrefix(header[0], "\ufeff") // BOM dari Excel
	pos, err := posisiKolom(header, t.kolom)
	if err != nil {
		return h, err
	}

	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return h, nil
		}
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			h.Galat = append(h.Galat, Galat{pe.Line, pe.Err.Error()})
			continue
		}
		if err != nil {
			return h, err
		}
		baris, _ := r.FieldPos(0)

		if len(rec) != len(header) {
			h.Galat = append(h.Galat, Galat{baris, fmt.Sprintf("butuh %d kolom, ditemukan %d", len(header), len(rec))})
			continue
		}
		nilai := make([]string, len(pos))
		for i, p := range pos {
			nilai[i] = strings.TrimSpace(rec[p])
		}
		rec = nilai
		if err := t.cek(rec); err != nil {
			h.Galat = append(h.Galat, Galat{baris, err.Error()})
			continue
		}
		baru, err := t.sisip(ctx, db, rec, hash)
		if err != nil {
			if ctx.Err() != nil {
				return h, ctx.Err()
			}
			h.Galat = append(h.Galat, Galat{baris, err.Error()})
			continue
		}
		if baru {
			h.Baru++
		} else {
			h.Dilewati++
		}
	}
}

func sisipBaru(ctx context.Context, db DB, query string, args ...any) (bool, error) {
	res, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func wajib(rec []string, nama ...string) error {
	for i, n := range nama {
		if rec[i] == "" {
			return fmt.Errorf("kolom %s kosong", n)
		}
	}
	return nil
}

// posisiKolom mencari indeks tiap kolom yang dibutuhkan di header; kolom lain diabaikan.
func posisiKolom(header, butuh []string) ([]int, error) {
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.TrimSpace(h)] = i
	}
	pos := make([]int, len(butuh))
	for i, k := range butuh {
		p, ada := idx[k]
		if !ada {
			return nil, fmt.Errorf("header harus memuat %v, ditemukan %v", butuh, header)
		}
		pos[i] = p
	}
	return pos, nil
}
