# Laporan T3: Pengujian Konkurensi Backend

Tanggal uji: 11 Desember 2026. Basis kode: `main` pada `a868748` ditambah tes baru di cabang `test/bukti-backend`.

## 1. Tujuan

Membuktikan bahwa penilaian, finalisasi, dan penugasan tetap benar saat dipanggil bersamaan:
tidak ada pembaruan yang hilang (lost update), tidak ada hasil campuran, tepat satu finalisasi yang menang,
dan batas empat penilai per komponen tidak bisa dilampaui (AC-2, T3).

## 2. Lingkungan

| Hal | Nilai |
|---|---|
| Sistem operasi | Windows 11 |
| Go | go1.27.0 windows/amd64 |
| Database | PostgreSQL 18.4 lokal, instans sementara di port 5632 (`fsync=off`), basis data `capstone_m5b_test` |
| Skema | semua berkas `db/migrations/*.sql` berurutan, sama seperti langkah di `.github/workflows/ci.yml` |
| Variabel | `TEST_DATABASE_URL` mengarah ke basis data di atas |

Instans PostgreSQL dibuat khusus untuk uji ini dan terpisah dari layanan PostgreSQL lain di komputer.

## 3. Skenario dan hasil

Setiap tes dijalankan `-count=20` (20 kali ulang penuh, data baru tiap ulangan).

| Tes | Skenario | Hasil 20 ulangan |
|---|---|---|
| `TestFinalisasiParalel20Goroutine` | 20 koordinator memfinalisasi komponen yang sama bersamaan; tepat satu berhasil, sisanya ditolak karena sudah final, tidak ada `SEDANG_DIPROSES`, satu baris audit `FINALISASI` | 20 lulus |
| `TestKirimSaatFinalisasiBerjalan` | Penilai mengirim ulang skor saat finalisasi memegang kunci; kirim menunggu lalu ditolak, nilai final tidak berubah | 20 lulus |
| `TestFinalisasiGalatSebelumCommit` | Galat tepat sebelum COMMIT; status, `nilai_total`, dan audit tidak berubah, kunci terlepas | 20 lulus |
| `TestKirimParalel4Goroutine100Putaran` | 4 penilai mengirim dan merevisi skor bersamaan, 100 putaran; `nilai_gabungan` dan `nilai_total` sama persis dengan hitungan independen | 20 lulus |
| `TestKirimLawanFinalisasi200Putaran` | Revisi skor lawan finalisasi pada 200 kelompok; hanya dua urutan sah, tidak ada hasil campuran | 20 lulus |
| `TestPenugasanTambahBersamaan` | 8 koordinator menugaskan penilai berbeda ke kelompok dan komponen yang sama; tepat 4 berhasil, sisanya `ErrPenilaiMaksimal` | 20 lulus |

Total 120 eksekusi, 0 gagal, 0 dilewati. Pada `TestKirimLawanFinalisasi200Putaran` kedua urutan yang sah
benar-benar terjadi (contoh satu ulangan: 22 putaran kirim lebih dulu, 178 putaran finalisasi lebih dulu),
sehingga lomba itu memang terjadi dan bukan hanya berjalan berurutan.

Bukti mentah:

- `docs/bukti/t3-konkurensi-count20.txt` (lima tes finalisasi dan kirim, 100 eksekusi)
- `docs/bukti/t3-penugasan-count20.txt` (penugasan bersamaan, 20 eksekusi)
- `docs/bukti/go-test-semua-count3.txt` (`gofmt`, `go vet`, dan seluruh suite tiga kali ulang)

## 4. Race detector (`-race`): belum dijalankan di sini

`go test -race` membutuhkan cgo dan kompilator C (gcc). Komputer ini tidak memilikinya (`CGO_ENABLED=0`),
dan Docker Desktop tidak sedang berjalan, sehingga `-race` **tidak dijalankan secara lokal**.
Hasil di atas dengan demikian adalah uji ulang biasa, bukan uji dengan race detector.
CI di `.github/workflows/ci.yml` menjalankan `go test -race -count=1 ./...`; log lokal dengan `-race`
perlu dilengkapi setelah gcc terpasang (misalnya MinGW-w64) atau dari log CI.

## 5. Bukti tambahan yang ikut dibuat

Berkas `docs/bukti/ac3-ac9-matriks-e6-injeksi.txt` memuat 30 sub-tes lulus untuk:

- **AC-3, rumus nilai akhir**: `TestAC3_NilaiAkhirSesuaiRumusApendiks` membandingkan nilai akhir sistem (bobot seed dan fungsi domain
  yang dipakai server) dengan hitungan langsung menurut rumus Apendiks 2.1.2 (12 aspek, 4 asesmen x 25%, bobot
  8,7,10,8,7,10,10,10,5,5,10,10). Skor aspek adalah contoh dari tim penguji, bukan angka dari dosen.

- **AC-9, jejak audit**: `TestAC9_AuditSkorDisimpanDanDikirim` memeriksa baris `SKOR_DISIMPAN` dan `SKOR_DIKIRIM`
  (aktor, waktu, nilai lama ke nilai baru), bahwa simpan oleh bukan pemilik tidak menulis audit, dan bahwa
  `nilai_gabungan` sama dengan hitung ulang independen dari skor yang dikirim.
- **Matriks peran (E5/E9)**: `TestMatriksPeranSemuaRute` menguji 22 rute terhadap 4 peran dan tanpa token
  (401 tanpa token, 403 untuk peran yang tidak diizinkan); `TestMatriksPeranMencakupSemuaRute` gagal bila ada rute
  baru yang belum masuk matriks; `TestMatriksPeranSelSendiri` menguji sel "sendiri" (penilai hanya penugasannya,
  mahasiswa hanya kelompoknya).
- **E6**: catatan 2000 karakter lolos dan 2001 ditolak (422); alasan buka kembali 10 sampai 500 karakter
  setelah trim.
- **Injeksi SQL** pada filter `kode_kelompok` dan `komponen` di `/hasil`, `/penugasan`, `/audit`, serta parameter
  jalur: nilai jahat tidak cocok dengan baris mana pun, tidak ada galat server, tabel tetap utuh.

Tes baru diperiksa dengan mutasi: tes AC-9 gagal bila nama aksi audit diubah, tes matriks gagal bila peran
`dosen` ditambahkan ke `/rekap`, tes E6 gagal bila batas diubah (500 menjadi 600, 2000 menjadi 2100).

## 6. Temuan yang sudah diperbaiki

Karakter NUL (`%00`) pada `kode_kelompok` atau `komponen`, di query string maupun jalur, sebelumnya membuat server
membalas 500 karena PostgreSQL menolak byte NUL pada teks. Bukan injeksi (tidak ada data bocor atau berubah),
tetapi masukan jahat sebaiknya 4xx. Perbaikan terpisah: `tolakByteNUL` di `internal/http/router.go` menjawab 400
`PERMINTAAN_RUSAK`, dan payload NUL kini ada di tes injeksi. Escape `\u0000` di badan JSON (mis. `catatan`, `penilai`)
juga ditolak 400 di `bacaBodyOpsi` (`internal/http/rubrik_handler.go`); sebelumnya 500.
