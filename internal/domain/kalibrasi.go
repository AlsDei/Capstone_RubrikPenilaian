package domain

// AmbangKalibrasi adalah selisih terbesar antara skor tertinggi dan terendah
// pada satu kriteria yang masih diterima. Selisih LEBIH DARI ambang ini
// menandai perlu kalibrasi (D4 proposal, AC-4).
const AmbangKalibrasi = 20

// SelisihKalibrasi menerima skor semua penilai pada SATU kriteria.
func SelisihKalibrasi(skor []int) (selisih int, perlu bool) {
	if len(skor) == 0 {
		return 0, false
	}
	terendah, tertinggi := skor[0], skor[0]
	for _, s := range skor[1:] {
		if s < terendah {
			terendah = s
		}
		if s > tertinggi {
			tertinggi = s
		}
	}
	selisih = tertinggi - terendah
	return selisih, selisih > AmbangKalibrasi
}
