package domain

import "math/big"

// RataRataKriteria menghitung rata-rata eksak skor satu kriteria dari penilai yang sudah mengirim.
// ok bernilai false bila belum ada skor. Pembulatan dilakukan pemanggil lewat BulatDuaDesimal.
func RataRataKriteria(skor []int) (*big.Rat, bool) {
	if len(skor) == 0 {
		return nil, false
	}
	jumlah := 0
	for _, s := range skor {
		jumlah += s
	}
	return big.NewRat(int64(jumlah), int64(len(skor))), true
}
