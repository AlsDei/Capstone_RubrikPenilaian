// Menyiapkan data uji LOKAL: penugasan, satu penilaian dikirim, satu draf. Idempoten (409 diabaikan).
import { masuk, req } from './api.mjs'
const k = await masuk('KOOR01')
const kom = (await req('GET', '/komponen', null, k.token)).body.data.map(x => x.kode)
for (const kel of ['CP-2026-1-01', 'CP-2026-1-02', 'CP-2026-1-03'])
  for (const c of kom) for (const p of ['RWS', 'MTR-001'])
    await req('POST', '/penugasan', { penilai: p, kode_kelompok: kel, komponen: c }, k.token)
const rws = await masuk('RWS'); const mtr = await masuk('MTR-001')
for (const [tok, nama] of [[rws.token, 'RWS'], [mtr.token, 'MTR-001']]) {
  const t = (await req('GET', '/penilai/tugas', null, tok)).body
  console.log(nama, 'tugas:', (t.data ?? t).length, JSON.stringify((t.data ?? t)[0]).slice(0, 300))
}

// RWS: tugas ke-2 disimpan sebagai draf sebagian, tugas ke-3 dikirim penuh; tugas ke-1 dibiarkan kosong.
const tr = (await req('GET', '/penilai/tugas', null, rws.token)).body; const tg = tr.data ?? tr
const krit = async id => (await req('GET', `/penugasan/${id}/penilaian`, null, rws.token)).body.rubrik.kriteria
const k2 = await krit(tg[1].penugasan_id)
console.log('draf', (await req('PUT', `/penugasan/${tg[1].penugasan_id}/penilaian`, { skor: [{ kriteria_id: k2[0].id, nilai: 80 }], catatan: 'draf uji' }, rws.token)).status)
const k3 = await krit(tg[2].penugasan_id)
const skor = k3.map(x => ({ kriteria_id: x.id, nilai: 85 }))
console.log('simpan', (await req('PUT', `/penugasan/${tg[2].penugasan_id}/penilaian`, { skor }, rws.token)).status)
console.log('kirim', (await req('POST', `/penugasan/${tg[2].penugasan_id}/penilaian/kirim`, { skor }, rws.token)).status)
console.log('id tugas kosong (untuk /penilaian/:id):', tg[0].penugasan_id)
