import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import RentangNilai from './RentangNilai'

describe('RentangNilai', () => {
    it('memecah deskriptor A–E menjadi satu butir per huruf', () => {
        render(<RentangNilai teks="A (86–100): Sangat baik. AB (76–85): Baik; lengkap. B (66–75): Cukup. E (0–40): Tidak ada." />)
        const butir = screen.getAllByRole('listitem')
        expect(butir).toHaveLength(4)
        expect(butir[1]).toHaveTextContent('AB76–85Baik; lengkap.')
        expect(butir[3]).toHaveTextContent('E0–40Tidak ada.')
    })

    it('teks bebas tampil apa adanya dan kosong jadi tanda strip', () => {
        const { rerender } = render(<RentangNilai teks="A: 85–100, B: 70–84" />)
        expect(screen.getByText('A: 85–100, B: 70–84')).toBeInTheDocument()
        rerender(<RentangNilai teks={null} />)
        expect(screen.getByText('—')).toBeInTheDocument()
    })
})
