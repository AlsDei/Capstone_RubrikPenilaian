// Pembantu API untuk menyiapkan data uji pada stack LOKAL (bukan VPS).
export const API = process.env.API ?? 'http://localhost:8210'
export const SEED = process.env.SEED_PASSWORD ?? 'LokalFt3Pass!2026'
export const BARU = 'LokalBaru!2026x'
export async function req(method, path, body, token) {
  const r = await fetch(API + '/api/v1' + path, {
    method, headers: { 'content-type': 'application/json', ...(token ? { authorization: 'Bearer ' + token } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  })
  const t = await r.text(); let j; try { j = JSON.parse(t) } catch { j = t }
  return { status: r.status, body: j }
}
export async function masuk(identitas) {
  let r = await req('POST', '/auth/login', { identitas, password: BARU })
  if (r.status === 200) return r.body
  r = await req('POST', '/auth/login', { identitas, password: SEED })
  if (r.status !== 200) throw new Error('login ' + identitas + ' ' + JSON.stringify(r))
  if (r.body.harus_ganti_password) {
    const g = await req('POST', '/auth/ganti-password', { password_baru: BARU }, r.body.token)
    if (g.status !== 200) throw new Error('ganti ' + JSON.stringify(g))
    return { ...r.body, token: g.body.token }
  }
  return r.body
}
