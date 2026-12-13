// axe-core (via @axe-core/playwright) pada /login, /penilaian/:id, /status. Stack LOKAL.
import { chromium } from 'playwright'
import AxeBuilder from '@axe-core/playwright'
import { writeFileSync, mkdirSync } from 'node:fs'
import { BARU } from './api.mjs'
const FE = process.env.FE ?? 'http://localhost:3210'
const OUT = new URL('../a11y/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1')
mkdirSync(OUT, { recursive: true })
const browser = await chromium.launch()
const ringkas = []
async function pindai(page, nama, lebar) {
  await page.waitForLoadState('networkidle'); await page.waitForTimeout(600)
  const r = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze()
  const f = `${nama}-${lebar}px`
  writeFileSync(OUT + `axe-${f}.json`, JSON.stringify({ url: r.url, waktu: r.timestamp, axe: r.testEngine, pelanggaran: r.violations, lulus: r.passes.length, tidakBerlaku: r.inapplicable.length }, null, 1))
  await page.screenshot({ path: OUT + `layar-${f}.png`, fullPage: true })
  const hit = (i) => r.violations.filter(v => v.impact === i).length
  ringkas.push({ halaman: nama, lebar, kritis: hit('critical'), serius: hit('serious'), sedang: hit('moderate'), ringan: hit('minor'), aturanLulus: r.passes.length, detail: r.violations.map(v => `${v.impact}:${v.id}(${v.nodes.length})`) })
}
async function masuk(page, id) {
  await page.goto(FE + '/#/login'); await page.getByLabel(/identitas|nrp|kode/i).first().fill(id)
  await page.locator('input[type=password]').first().fill(BARU); await page.locator('button[type=submit]').click()
  await page.waitForURL(u => !u.hash.includes('login'))
}
for (const lebar of [1280, 360]) {
  const tinggi = lebar === 360 ? 740 : 800
  let ctx = await browser.newContext({ viewport: { width: lebar, height: tinggi } }); let page = await ctx.newPage()
  await page.goto(FE + '/#/login'); await pindai(page, 'login', lebar)
  await ctx.close()
  ctx = await browser.newContext({ viewport: { width: lebar, height: tinggi } }); page = await ctx.newPage()
  await masuk(page, 'RWS'); await page.locator('a[href="#/penilaian/1"]').click(); await page.getByRole('heading', { name: 'Pemasukan Nilai' }).waitFor(); await page.getByRole('button', { name: /Simpan/i }).first().waitFor(); await pindai(page, 'penilaian', lebar)
  await ctx.close()
  ctx = await browser.newContext({ viewport: { width: lebar, height: tinggi } }); page = await ctx.newPage()
  await masuk(page, 'KOOR01'); await page.goto(FE + '/#/status'); await page.waitForLoadState('networkidle'); await pindai(page, 'status', lebar)
  await ctx.close()
}
await browser.close()
writeFileSync(OUT + 'axe-ringkasan.json', JSON.stringify(ringkas, null, 1))
console.table(ringkas.map(({ detail, ...x }) => x)); for (const r of ringkas) if (r.detail.length) console.log(r.halaman, r.lebar, r.detail.join(' '))
