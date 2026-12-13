// Lighthouse mode snapshot (kategori Accessibility, DOM halaman yang sedang login) pada /login, /penilaian/:id, /status. Stack LOKAL.
import { chromium } from 'playwright'
import { snapshot } from 'lighthouse'
import puppeteer from 'puppeteer-core'
import { writeFileSync, mkdirSync } from 'node:fs'
import { BARU } from './api.mjs'
const FE = process.env.FE ?? 'http://localhost:3210'
const OUT = new URL('../a11y/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1')
mkdirSync(OUT, { recursive: true })
const PORT = 9333
const ringkas = []
async function jalan(nama, id, hash, form) {
  const ctx = await chromium.launchPersistentContext('', { args: [`--remote-debugging-port=${PORT}`], viewport: { width: 1280, height: 800 } })
  const page = ctx.pages()[0] ?? await ctx.newPage()
  if (id) {
    await page.goto(FE + '/#/login'); await page.getByLabel(/identitas|nrp|kode/i).first().fill(id)
    await page.locator('input[type=password]').first().fill(BARU); await page.locator('button[type=submit]').click()
    await page.waitForURL(u => !u.hash.includes('login'))
  }
  await page.goto(FE + '/' + hash); await page.waitForLoadState('networkidle')
  if (nama === 'penilaian') { await page.locator('a[href="#/penilaian/1"]').click().catch(() => {}); await page.getByRole('heading', { name: 'Pemasukan Nilai' }).waitFor() }
  await page.waitForTimeout(600)
  const br = await puppeteer.connect({ browserURL: `http://127.0.0.1:${PORT}`, defaultViewport: null })
  const hal = (await br.pages()).find(p => p.url().startsWith(FE))
  for (const mode of ['desktop', 'mobile']) {
    const cfg = { extends: 'lighthouse:default', settings: { onlyCategories: ['accessibility'], formFactor: mode, screenEmulation: mode === 'desktop' ? { disabled: true } : undefined } }
    const r = await snapshot(hal, { config: cfg, flags: { output: ['html', 'json'], logLevel: 'error' } })
    const f = `${nama}-${mode}`
    writeFileSync(OUT + `lighthouse-${f}.html`, r.report[0]); writeFileSync(OUT + `lighthouse-${f}.json`, r.report[1])
    const lhr = r.lhr
    const gagal = Object.values(lhr.audits).filter(a => a.score === 0 && a.scoreDisplayMode === 'binary').map(a => a.id)
    ringkas.push({ halaman: nama, mode, url: hal.url(), skorA11y: Math.round(lhr.categories.accessibility.score * 100), auditGagal: gagal.join(',') || '-' })
  }
  await br.disconnect()
  await ctx.close()
}
await jalan('login', null, '#/login')
await jalan('penilaian', 'RWS', '#/penilaian/1')
await jalan('status', 'KOOR01', '#/status')
writeFileSync(OUT + 'lighthouse-ringkasan.json', JSON.stringify(ringkas, null, 1))
console.table(ringkas)
