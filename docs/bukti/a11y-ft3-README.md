# Bukti proposal FE bagian G (aksesibilitas) dan tantangan FT3

Semua diambil otomatis pada stack **lokal** (docker compose project `capstone-ft3`, FE `http://localhost:3210`, API `:8210`,
data dari `seed` + `skrip/siapkan-data.mjs`). VPS tidak disentuh. Kode FE = `origin/main` (setelah PR #66), build dengan `VITE_API_URL=http://localhost:8210`.

## Aksesibilitas: /login, /penilaian/:id, /status (target: 0 pelanggaran serius dan kritis)
- `a11y/axe-*.json`: axe-core 4.x lewat `@axe-core/playwright`, tag wcag2a/2aa/21a/21aa/22aa + best-practice, lebar 1280 dan 360 px, halaman sudah login (penilai RWS untuk /penilaian/1, koordinator untuk /status). Ringkasan: `a11y/axe-ringkasan.json`. **Hasil: 0 kritis, 0 serius, 0 sedang, 0 ringan pada ketiga halaman di kedua lebar.**
- `a11y/lighthouse-*-desktop.html`: Lighthouse mode snapshot (DOM halaman yang sedang login), kategori Accessibility, desktop (laporan HTML) dan mobile (hanya skor di `lighthouse-ringkasan.json`; laporan penuhnya dibuang agar PR kecil, bisa dibuat ulang dengan `skrip/lighthouse.mjs`). **Skor 100, tanpa audit gagal** (`a11y/lighthouse-ringkasan.json`).
- `a11y/layar-*.png`: tangkapan layar halaman yang dipindai (membuktikan halaman yang dipindai adalah halaman sebenarnya, bukan redirect ke login).
- Catatan: pemindaian otomatis tidak menggantikan uji keyboard dan kontras manual untuk alur penilai.

## FT3: 20 pergantian cepat dengan Slow 4G
Skenario `skrip/ft3.mjs` (koordinator): 10 pindah layar lewat menu (Rekap, Audit, Kelola, Status) + 10 ganti filter Komponen di /status,
selang 120 ms (lebih cepat daripada satu RTT Slow 4G). Jaringan dibatasi lewat CDP `Network.emulateNetworkConditions`
(latensi 150 ms, unduh 1,6 Mbps, unggah 750 Kbps = preset Slow 4G Chrome DevTools). Di layar ada penghitung permintaan.
Detektor respons usang mengambil sampel DOM tiap 20 ms: layar tidak cocok dengan rute, atau baris tabel milik komponen lain dari filter aktif
yang bertahan >= 100 ms. Ketidakcocokan <100 ms (satu frame antara alamat berubah dan React merender) dicatat terpisah sebagai "transien".

| Berkas | Mode | Permintaan API (dikirim / dibatalkan / selesai) | Respons usang tampil | Tampilan akhir = API |
|---|---|---|---|---|
| `ft3/ft3-slow4g.mp4` (`.webm`, `-hasil.json`) | Slow 4G (sesuai proposal) | 34 / 15 / 19 | **0** | ya |
| `ft3/ft3-slow4g-acak.mp4` | Slow 4G + jeda tambahan 0/0,9/1,8 dtk bergilir per permintaan (respons sengaja tiba tidak berurutan) | 34 / 28 / 6 | **0** | ya |
| `ft3/kontrol-negatif/*` | Kontrol negatif: `useFetch` tanpa AbortController dan tanpa pengaman path (hanya sementara, tidak dikomit) | 34 / 0 / 34 | **4** | tidak |

Permintaan "dibatalkan" (net::ERR_ABORTED) adalah mekanisme yang diharapkan: AbortController membatalkan permintaan usang saat pengguna berpindah, bukan kegagalan.
Kontrol negatif membuktikan detektor memang bisa menangkap respons usang bila pengaman dilepas.
Angka tepat berubah sedikit antarjalan (waktu jaringan); bukti yang dilampirkan adalah hasil satu jalan per berkas.

## Mengulang
```
docker compose up -d --build --wait && docker compose run --rm app seed   # .env lokal, port 8210/3210
node docs/bukti/skrip/siapkan-data.mjs
cd frontend && VITE_API_URL=http://localhost:8210 npm run build && cd .. && docker compose --profile frontend up -d frontend
cd docs/bukti/skrip && npm i && npx playwright install chromium
node axe.mjs; node lighthouse.mjs; MODE=slow4g node ft3.mjs; MODE=slow4g-acak node ft3.mjs
```
