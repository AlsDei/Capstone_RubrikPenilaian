# Penilaian Multi-Penilai dan Rubrik (Tim 5-B, MyIF Capstone Modul 5)

Layanan backend (Go + PostgreSQL) dan antarmuka web (React + TypeScript) untuk penilaian kelompok capstone oleh banyak penilai.
Kontrak API: [`openapi.yaml`](openapi.yaml).

## Port tim 5-B
| Layanan | Port |
| --- | --- |
| API backend (`APP_PORT`) | 8110 |
| Frontend tersaji (`FE_PORT`) | 3110 |
| Database (`DB_PORT`) | 5510 |
| Database tes (`TEST_DB_PORT`) | 5610 |

## Alamat deploy
| Layanan | Alamat |
| --- | --- |
| Frontend | http://77.216.195.90:3110 |
| API backend | http://77.216.195.90:8110 |
| Health check | http://77.216.195.90:8110/healthz |

Akun uji dan kata sandinya tidak ditulis di repositori; mintalah ke koordinator tim. Semua akun seed wajib mengganti kata sandi pada login pertama.

Memperbarui server setelah ada perubahan di `main` (di folder aplikasi di server):
1. `git pull`
2. `docker compose up -d --build --wait`

Jangan menjalankan `seed` atau `docker compose down -v` pada server yang sudah berisi data. Bila frontend berubah, bangun ulang dengan `VITE_API_URL=http://77.216.195.90:8110` (alamat API tertanam saat build), lalu `docker compose --profile frontend up -d --force-recreate frontend`. `CORS_ALLOWED_ORIGINS` di server harus `http://77.216.195.90:3110`.

## Menjalankan backend
1. Salin berkas `.env` tim dari koordinator ke akar repo (contoh bentuknya ada di `.env.example`). Isi juga `SEED_PASSWORD` (kata sandi untuk semua akun seed, 8-72 byte). `GO_VERSION` tidak boleh lebih rendah daripada baris `go` di `go.mod` (1.23).
2. `docker compose up -d --build --wait`
3. Impor akun, kelompok, dan anggota: `docker compose run --rm app seed`
   (subperintah `seed` pada biner server; CSV dari `db/seed/` tersemat lewat `go:embed`. Idempoten, aman diulang. Isinya data seed bersama dari dosen apa adanya: `dosen.csv`, `mitra.csv`, `mahasiswa.csv`, `kelompok.csv`, `anggota_kelompok.csv`. Kolom dibaca menurut nama header; kolom lain seperti email, angkatan, ipk, dan pembimbing diabaikan, dan ipk tidak disimpan. Seed dosen tidak memuat koordinator, jadi `koordinator.csv` (`identitas,nama`) milik tim menambahkan akun `KOOR01`. Hasilnya 9 kelompok `CP-2026-1-01`-`CP-2026-1-09`, dosen `RWS`, `HPR`, `ANK`, `BSW`, `DLM`, `FAR`, `SHN`, `YGP`, mitra `MTR-001`-`MTR-012`, dan 42 mahasiswa (NRP `5025229205` sengaja belum berkelompok). Semua akun memakai `SEED_PASSWORD`.)
   Mengubah CSV berarti membangun ulang citra (`docker compose up -d --build app`). Untuk mencoba CSV lain tanpa build ulang, isi `SEED_DIR` ke folder di dalam container, misalnya folder data seed dosen; berkas yang tidak ada di folder itu, seperti `koordinator.csv`, diambil dari CSV yang tersemat.
   Seed hanya menambah baris baru. Database yang sudah berisi seed lama harus dikosongkan dulu (`docker compose down -v`) supaya nama kelompok dan anggota tidak tercampur.
4. Periksa: `curl http://localhost:8110/healthz`
5. (Hanya untuk demo) Isi penilaian contoh agar `GET /api/v1/rekap` menjawab 200: `docker compose run --rm app seed-demo`
   (setiap kelompok x komponen mendapat satu dosen dan satu mitra, dua penilaian terkirim, lalu difinalisasi lewat alur yang sama dengan API; `DEMO_RILIS`, bawaan 3, menentukan berapa kelompok pertama yang juga dirilis agar halaman nilai mahasiswa terisi. Idempoten, aman diulang. Jangan dijalankan pada data penilaian sungguhan. Pengaman: perintah menolak jalan kecuali `ALLOW_SEED_DEMO=1`, yaitu `docker compose run --rm -e ALLOW_SEED_DEMO=1 app seed-demo`.)

Mati: `docker compose down` (data tetap) atau `docker compose down -v` (data dihapus, migrasi dijalankan ulang).
Log: `docker compose logs -f app`.

Skrip di `db/migrations/` hanya berjalan saat volume database kosong. Setelah di-deploy ke server, perubahan skema harus lewat skrip baru (`006_...`), jangan menyunting skrip lama.

## Menjalankan frontend
Folder `frontend/`. Perintah dijalankan di folder itu.

**Dengan mock (tanpa backend)**
1. `npx @stoplight/prism-cli mock ../openapi.yaml` (mock di http://localhost:4010)
2. Biarkan `API_TARGET` kosong di `frontend/.env.local`, lalu `npm install` dan `npm run dev`.

**Dengan backend sungguhan**
1. Jalankan backend (bagian di atas).
2. Isi `API_TARGET=http://localhost:8110` di `frontend/.env.local` (tidak di-commit), lalu `npm run dev`.

**Hasil build tersaji di `FE_PORT`**
1. Isi `VITE_API_URL=http://localhost:8110` (atau alamat VPS port 8110). Nilai ini tertanam di bundel dan bukan rahasia.
2. `npm run build`
3. Di akar repositori: `docker compose --profile frontend up -d frontend`, lalu buka http://localhost:3110.

Pastikan `CORS_ALLOWED_ORIGINS` di `.env` memuat asal frontend (`http://localhost:3110`, dan alamat VPS port 3110 saat deploy).

## Tes
- Backend: `docker compose --profile test up -d --wait db_test`, lalu `go test ./...`
- Frontend: `npm test`, `npm run lint`, dan `npm run build` (di folder `frontend/`)
- Kontrak API (BASE-07): `go test ./internal/http -run Kontrak` memastikan rute di `openapi.yaml` dan rute yang terdaftar di kode sama persis, serta semua handler terdaftar di `cmd/server/main.go`.
