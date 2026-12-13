const POLA = /(?:^|\s)(AB|BC|A|B|C|D|E) \((\d+[–-]\d+)\):\s*/g

interface Butir { huruf: string; rentang: string; uraian: string }

/** Memecah "A (86–100): uraian. AB (76–85): uraian" jadi butir per huruf; null bila bukan format itu. */
function pecah(teks: string): Butir[] | null {
    const cocok = [...teks.matchAll(POLA)]
    if (cocok.length < 2 || cocok[0].index !== 0) return null
    return cocok.map((m, i) => {
        const mulai = m.index + m[0].length
        const akhir = i + 1 < cocok.length ? cocok[i + 1].index : teks.length
        return { huruf: m[1], rentang: m[2], uraian: teks.slice(mulai, akhir).trim() }
    })
}

/** Deskriptor rentang nilai, satu baris per huruf agar mudah dibaca. */
export default function RentangNilai({ teks }: { teks: string | null | undefined }) {
    if (!teks) return <>—</>
    const butir = pecah(teks)
    if (!butir) return <>{teks}</>
    return (
        <ul className="space-y-2">
            {butir.map((b) => (
                <li key={b.huruf} className="flex gap-2">
                    <span className="w-24 shrink-0">
                        <span className="inline-block min-w-8 rounded-md bg-blue-50 px-1.5 py-0.5 text-center text-xs font-semibold text-blue-900">{b.huruf}</span>
                        <span className="ml-1.5 text-xs text-gray-600">{b.rentang}</span>
                    </span>
                    <span>{b.uraian}</span>
                </li>
            ))}
        </ul>
    )
}
