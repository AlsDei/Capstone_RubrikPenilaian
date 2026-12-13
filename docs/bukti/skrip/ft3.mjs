// FT3: 20 pergantian cepat (10 pindah layar + 10 ganti filter komponen) dengan jaringan Slow 4G (CDP).
// MODE=slow4g       : hanya Slow 4G (sesuai proposal).
// MODE=slow4g-acak  : Slow 4G + tambahan jeda acak-tetap per permintaan (0/0,9/1,8 dtk) agar respons tiba TIDAK berurutan.
// Keluaran: video .webm, log JSON, ringkasan. Stack LOKAL.
import { chromium } from 'playwright'
import { writeFileSync, mkdirSync, renameSync } from 'node:fs'
import { BARU, masuk, req } from './api.mjs'
const FE = process.env.FE ?? 'http://localhost:3210'
const MODE = process.env.MODE ?? 'slow4g'
const OUT = new URL('../ft3/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1')
mkdirSync(OUT, { recursive: true })
const SLOW4G = { offline: false, latency: 150, downloadThroughput: (1.6 * 1024 * 1024) / 8, uploadThroughput: (750 * 1024) / 8 }
const browser = await chromium.launch()
const ctx = await browser.newContext({ viewport: { width: 1280, height: 720 }, recordVideo: { dir: OUT + 'tmp-' + MODE, size: { width: 1280, height: 720 } } })
const page = await ctx.newPage()
// login tanpa throttle
await page.goto(FE + '/#/login'); await page.getByLabel(/identitas|nrp|kode/i).first().fill('KOOR01')
await page.locator('input[type=password]').first().fill(BARU); await page.locator('button[type=submit]').click()
await page.waitForURL(u => !u.hash.includes('login'))
await page.getByRole('link', { name: 'Status Komponen' }).click(); await page.getByRole('heading', { name: 'Status Komponen' }).waitFor()

const cdp = await ctx.newCDPSession(page)
await cdp.send('Network.enable'); await cdp.send('Network.emulateNetworkConditions', SLOW4G)

const stat = { dikirim: 0, dibatalkan: 0, selesai: 0 }
const api = r => r.url().includes('/api/v1/')
page.on('request', r => { if (api(r)) stat.dikirim++ })
page.on('requestfinished', r => { if (api(r)) stat.selesai++ })
page.on('requestfailed', r => { if (api(r) && /ERR_ABORTED/.test(r.failure()?.errorText ?? '')) stat.dibatalkan++ })
if (MODE === 'slow4g-acak') {
  let n = 0; const jeda = [0, 900, 1800]
  await page.route('**/api/v1/**', async route => { const d = jeda[n++ % 3]; if (d) await new Promise(s => setTimeout(s, d)); await route.continue().catch(() => {}) })
}

// penanda pada layar + pengambil sampel invarian setiap 20 ms (di dalam halaman)
await page.evaluate(({ MODE }) => {
  const o = document.createElement('div'); o.id = 'ft3-overlay'
  o.style.cssText = 'position:fixed;right:8px;bottom:8px;z-index:99999;background:#111;color:#fff;font:12px/1.4 monospace;padding:8px 10px;border-radius:6px;opacity:.92;white-space:pre'
  document.body.appendChild(o)
  window.__ft3 = { langkah: 0, label: '', stat: {}, pelanggaran: [], sampel: 0 }
  const NAMA = { '': '', 'user-requirement': 'User Requirement dan Desain', 'laporan-progress': 'Laporan Progress', 'laporan-akhir': 'Laporan Akhir', 'presentasi-akhir': 'Presentasi Akhir' }
  const H1 = { '/status': 'Status Komponen', '/rekap': 'Rekap Nilai', '/audit': 'Jejak Audit', '/kelola': 'Kelola Rubrik dan Penugasan' }
  const render = () => {
    const w = window.__ft3
    o.textContent = `FT3 | ${MODE === 'slow4g' ? 'Slow 4G' : 'Slow 4G + jeda acak'}\npergantian: ${w.langkah}/20  ${w.label}\npermintaan: ${w.stat.dikirim ?? 0} dikirim, ${w.stat.dibatalkan ?? 0} dibatalkan, ${w.stat.selesai ?? 0} selesai\nrespons usang tampil: ${w.pelanggaran.length}   (sampel: ${w.sampel})`
  }
  window.__ft3.render = render
  // Ketidakcocokan yang bertahan >= 5 sampel berturut (~100 ms) dihitung respons usang; yang lebih singkat
  // hanyalah jeda satu frame antara alamat (hash) berubah dan React merender ulang, dicatat sebagai "transien".
  let run = 0; const w0 = window.__ft3; w0.transien = 0
  setInterval(() => {
    const w = window.__ft3; w.sampel++
    const path = location.hash.replace(/^#/, '').split('?')[0]
    let salah = null
    const h1 = document.querySelector('h1')?.textContent?.trim()
    if (h1 && H1[path] && h1 !== H1[path]) salah = { jenis: 'layar-salah', path, h1 }
    if (!salah && path === '/status') {
      const q = new URLSearchParams(location.hash.split('?')[1] ?? ''); const aktif = q.get('komponen') ?? ''
      if (aktif) for (const tr of document.querySelectorAll('tbody tr')) {
        const sel = tr.querySelectorAll('td')[1]?.textContent?.trim()
        if (sel && sel !== NAMA[aktif]) { salah = { jenis: 'baris-filter-lain', aktif, tampil: sel }; break }
      }
    }
    if (salah) { run++; if (run === 5) w.pelanggaran.push({ t: Date.now(), ...salah }) } else { if (run > 0 && run < 5) w.transien++; run = 0 }
    render()
  }, 20)
}, { MODE })
const upd = async (langkah, label) => page.evaluate(([l, lb, s]) => { Object.assign(window.__ft3, { langkah: l, label: lb, stat: s }); window.__ft3.render() }, [langkah, label, { ...stat }])

const navs = ['Rekap Nilai', 'Jejak Audit', 'Kelola Rubrik', 'Status Komponen', 'Rekap Nilai', 'Jejak Audit', 'Kelola Rubrik', 'Status Komponen', 'Jejak Audit', 'Status Komponen']
const kodeKomp = ['user-requirement', 'laporan-progress', 'laporan-akhir', 'presentasi-akhir', 'user-requirement', 'laporan-akhir', 'laporan-progress', 'presentasi-akhir', 'laporan-akhir', 'user-requirement']
const log = []; let i = 0
for (const n of navs) { i++; await upd(i, `layar -> ${n}`); await page.getByRole('link', { name: n }).click(); log.push({ i, aksi: 'layar', n }); await page.waitForTimeout(120) }
await page.getByRole('heading', { name: 'Status Komponen' }).waitFor()
for (const k of kodeKomp) { i++; await upd(i, `filter -> ${k}`); await page.locator('#filter-komponen').selectOption(k); log.push({ i, aksi: 'filter', k }); await page.waitForTimeout(120) }
await upd(20, 'selesai, menunggu semua respons')
await page.waitForLoadState('networkidle'); await page.waitForTimeout(4000); await upd(20, 'selesai')
await page.waitForTimeout(1500)

// verifikasi akhir terhadap API langsung (tanpa throttle: memakai fetch Node)
const koor = await masuk('KOOR01'); const akhir = kodeKomp.at(-1)
const benar = (await req('GET', `/hasil?komponen=${akhir}&halaman=1&per_halaman=20`, null, koor.token)).body
const baris = await page.$$eval('tbody tr', trs => trs.map(t => [...t.querySelectorAll('td')].slice(0, 2).map(c => c.textContent.trim()).join(' | ')))
const harap = benar.data.map(h => `${h.nama_kelompok ?? h.kode_kelompok} | ${h.nama_komponen ?? h.komponen}`)
const sama = JSON.stringify([...baris].sort()) === JSON.stringify([...harap].sort())
const w = await page.evaluate(() => ({ pelanggaran: window.__ft3.pelanggaran, sampel: window.__ft3.sampel, transien: window.__ft3.transien }))
await page.screenshot({ path: OUT + `ft3-${MODE}-akhir.png` })
const ringkas = { mode: MODE, jaringan: SLOW4G, pergantian: i, permintaanApi: stat, sampelInvarian: w.sampel, transienSatuFrame: w.transien, responsUsangTampil: w.pelanggaran.length, pelanggaran: w.pelanggaran.slice(0, 10), tampilanAkhirCocokApi: sama, filterAkhir: akhir, barisTampil: baris, barisHarapApi: harap }
writeFileSync(OUT + `ft3-${MODE}-hasil.json`, JSON.stringify({ ...ringkas, log }, null, 1))
console.log(JSON.stringify({ ...ringkas, barisTampil: baris.length, barisHarapApi: harap.length, pelanggaran: w.pelanggaran.length }, null, 1))
const vid = page.video(); await ctx.close(); await vid.saveAs(OUT + `ft3-${MODE}.webm`).catch(() => {}); await browser.close()
