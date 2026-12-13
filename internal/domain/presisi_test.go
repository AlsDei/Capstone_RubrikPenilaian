package domain

import (
	"fmt"
	"math/big"
	"math/rand"
	"testing"
)

// TestPresisiTanpaFloat menguji angka-angka yang biasa menimbulkan selisih pada float64
// (representasi biner tidak tepat atau pembulatan half-to-even pada fmt.Sprintf("%.2f"))
// dan memastikan big.Rat menghasilkan nilai eksak dengan pembulatan setengah ke atas sekali di akhir.
func TestPresisiTanpaFloat(t *testing.T) {
	tests := []struct {
		nama      string
		krit      []Kriteria
		pen       []Penilaian
		wantEksak string // pecahan big.Rat dalam bentuk a/b
		wantBulat string
	}{
		{
			// 1.5 * 67 / 100 = 1.005 (di float64: 1.00499999999999989... -> "%.2f" memberi "1.00")
			nama:      "jebakan float 1.005",
			krit:      []Kriteria{{1, 67}, {2, 33}},
			pen:       []Penilaian{pen("A", 1, 0), pen("B", 2, 0)},
			wantEksak: "201/200",
			wantBulat: "1.01",
		},
		{
			// 80.5 * 5 / 100 = 4.025 (setengah ke atas harus "4.03")
			nama:      "setengah ke atas 4.025",
			krit:      []Kriteria{{1, 5}, {2, 95}},
			pen:       []Penilaian{pen("A", 80, 0), pen("B", 81, 0)},
			wantEksak: "161/40",
			wantBulat: "4.03",
		},
		{
			// 7.5 * 15 / 100 = 1.125 (half-to-even memberi "1.12", setengah ke atas harus "1.13")
			nama:      "setengah ke atas 1.125",
			krit:      []Kriteria{{1, 15}, {2, 85}},
			pen:       []Penilaian{pen("A", 7, 0), pen("B", 8, 0)},
			wantEksak: "9/8",
			wantBulat: "1.13",
		},
		{
			// 1.5 * 35 / 100 = 0.525 (di float64: 0.5249999999999999 -> "%.2f" memberi "0.52")
			nama:      "jebakan float 0.525",
			krit:      []Kriteria{{1, 35}, {2, 65}},
			pen:       []Penilaian{pen("A", 1, 0), pen("B", 2, 0)},
			wantEksak: "21/40",
			wantBulat: "0.53",
		},
		{
			// 3 penilai dengan desimal berulang (sepertiga) yang seharusnya saling meniadakan menjadi tepat 71.00
			nama: "tiga penilai sepertiga eksak",
			krit: []Kriteria{{1, 33}, {2, 33}, {3, 34}},
			pen: []Penilaian{
				pen("A", 70, 71, 72),
				pen("B", 71, 72, 70),
				pen("C", 72, 70, 71),
			},
			wantEksak: "71/1",
			wantBulat: "71.00",
		},
		{
			// 3 penilai pada bobot Apendiks (32, 28, 40): (260*32 + 250*28 + 245*40) / 300 = 25120 / 300 = 1256/15 = 83.7333...
			nama: "tiga penilai bobot apendiks desimal berulang",
			krit: []Kriteria{{1, 32}, {2, 28}, {3, 40}},
			pen: []Penilaian{
				pen("A", 86, 83, 81),
				pen("B", 87, 83, 82),
				pen("C", 87, 84, 82),
			},
			wantEksak: "1256/15",
			wantBulat: "83.73",
		},
		{
			// 4 penilai dengan pembulatan tepat setengah: (1*1 + 0*99) / 400 = 1/400 = 0.0025 -> 0.00,
			// dan (2*1) / 400 = 1/200 = 0.005 -> 0.01
			nama: "empat penilai tepat 0.005 dibulatkan ke atas",
			krit: []Kriteria{{1, 1}, {2, 99}},
			pen: []Penilaian{
				pen("A", 0, 0),
				pen("B", 0, 0),
				pen("C", 1, 0),
				pen("D", 1, 0),
			},
			wantEksak: "1/200",
			wantBulat: "0.01",
		},
	}

	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			h, err := HitungGabungan(tc.krit, tc.pen)
			if err != nil {
				t.Fatalf("HitungGabungan: %v", err)
			}
			if got := h.NilaiGabungan.RatString(); got != tc.wantEksak {
				// RatString menulis bilangan bulat tanpa "/1"; samakan formatnya bila penyebut 1.
				if h.NilaiGabungan.Denom().Int64() == 1 {
					got += "/1"
				}
				if got != tc.wantEksak {
					t.Fatalf("eksak = %s, want %s", got, tc.wantEksak)
				}
			}
			if got := BulatDuaDesimal(h.NilaiGabungan); got != tc.wantBulat {
				t.Fatalf("bulat = %s, want %s", got, tc.wantBulat)
			}
		})
	}

	// Bukti bahwa kasus 1.005 dan 80.005 memang meleset bila dihitung memakai float64.
	float1005 := ((1.0 + 2.0) / 2.0) * (67.0 / 100.0)
	if s := fmt.Sprintf("%.2f", float1005); s != "1.00" {
		t.Fatalf("asumsi pembanding float64 1.005 berubah: dapat %s", s)
	}
	float80005 := 80.01*0.25 + 80.01*0.25 + 80.00*0.25 + 80.00*0.25
	if s := fmt.Sprintf("%.2f", float80005); s != "80.00" {
		t.Fatalf("asumsi pembanding float64 80.005 berubah: dapat %s", s)
	}
	akhir, err := HitungNilaiAkhir([]KomponenNilai{
		{Kode: "k1", BobotKomponen: 25, NilaiGabungan: "80.01"},
		{Kode: "k2", BobotKomponen: 25, NilaiGabungan: "80.01"},
		{Kode: "k3", BobotKomponen: 25, NilaiGabungan: "80.00"},
		{Kode: "k4", BobotKomponen: 25, NilaiGabungan: "80.00"},
	})
	if err != nil || akhir != "80.01" {
		t.Fatalf("HitungNilaiAkhir 80.005 = (%q, %v), want (\"80.01\", nil)", akhir, err)
	}
}

// TestAcakTerhadapAcuanBigRat menjalankan 1.000 kasus acak deterministik (E9):
// - membandingkan HitungGabungan dan HitungTotalPenilai dengan perhitungan pecahan independen
// - memverifikasi selisih nilai_gabungan terbulat terhadap rata-rata nilai_total tidak pernah > 0.005
// - memverifikasi tanda perlu_kalibrasi (selisih > 20 pada minimal satu kriteria)
func TestAcakTerhadapAcuanBigRat(t *testing.T) {
	rng := rand.New(rand.NewSource(20261213))
	batasSelisih := big.NewRat(1, 200) // 0.005

	for kasus := 0; kasus < 1000; kasus++ {
		nKrit := 1 + rng.Intn(10)
		nPen := 2 + rng.Intn(3) // 2..4 penilai

		// Buat nKrit bobot bulat >= 1 yang berjumlah tepat 100.
		bobot := make([]int, nKrit)
		sisa := 100 - nKrit
		for i := range bobot {
			bobot[i] = 1
		}
		for sisa > 0 {
			bobot[rng.Intn(nKrit)]++
			sisa--
		}

		krit := make([]Kriteria, nKrit)
		for i := range krit {
			krit[i] = Kriteria{ID: int64(i + 1), Bobot: bobot[i]}
		}

		penList := make([]Penilaian, nPen)
		for p := range penList {
			m := make(map[int64]int, nKrit)
			for i := range krit {
				m[krit[i].ID] = rng.Intn(101) // 0..100
			}
			penList[p] = Penilaian{Penilai: fmt.Sprintf("P%d", p+1), Skor: m}
		}

		got, err := HitungGabungan(krit, penList)
		if err != nil {
			t.Fatalf("kasus %d: HitungGabungan: %v", kasus, err)
		}

		// Acuan independen: (sum_{k,p} skor[p][k] * bobot[k]) / (100 * nPen)
		var pembilang int64
		wantKalibrasi := false
		for _, k := range krit {
			minS, maxS := 101, -1
			for _, p := range penList {
				s := p.Skor[k.ID]
				pembilang += int64(s) * int64(k.Bobot)
				if s < minS {
					minS = s
				}
				if s > maxS {
					maxS = s
				}
			}
			if maxS-minS > AmbangKalibrasi {
				wantKalibrasi = true
			}
		}
		acuan := big.NewRat(pembilang, int64(100*nPen))

		if got.NilaiGabungan.Cmp(acuan) != 0 {
			t.Fatalf("kasus %d: NilaiGabungan = %s, acuan = %s", kasus, got.NilaiGabungan.RatString(), acuan.RatString())
		}
		if BulatDuaDesimal(got.NilaiGabungan) != BulatDuaDesimal(acuan) {
			t.Fatalf("kasus %d: bulat = %s, acuan = %s", kasus, BulatDuaDesimal(got.NilaiGabungan), BulatDuaDesimal(acuan))
		}
		if got.PerluKalibrasi != wantKalibrasi {
			t.Fatalf("kasus %d: PerluKalibrasi = %v, want %v", kasus, got.PerluKalibrasi, wantKalibrasi)
		}

		// Periksa nilai_total tiap penilai dan rata-ratanya terhadap nilai_gabungan.
		jumlahTotal := new(big.Rat)
		for _, p := range penList {
			tot, err := HitungTotalPenilai(krit, p.Skor)
			if err != nil {
				t.Fatalf("kasus %d: HitungTotalPenilai: %v", kasus, err)
			}
			var pembilangPen int64
			for _, k := range krit {
				pembilangPen += int64(p.Skor[k.ID]) * int64(k.Bobot)
			}
			acuanPen := big.NewRat(pembilangPen, 100)
			if tot.Cmp(acuanPen) != 0 {
				t.Fatalf("kasus %d %s: total = %s, acuan = %s", kasus, p.Penilai, tot.RatString(), acuanPen.RatString())
			}
			// nilai_total selalu eksak 2 desimal: parse ulang string terbulatnya harus sama persis.
			parsed, ok := new(big.Rat).SetString(BulatDuaDesimal(tot))
			if !ok || parsed.Cmp(tot) != 0 {
				t.Fatalf("kasus %d %s: nilai_total %s tidak eksak dua desimal", kasus, p.Penilai, tot.RatString())
			}
			jumlahTotal.Add(jumlahTotal, parsed)
		}

		rataTotal := new(big.Rat).Quo(jumlahTotal, big.NewRat(int64(nPen), 1))
		if rataTotal.Cmp(got.NilaiGabungan) != 0 {
			t.Fatalf("kasus %d: rata-rata nilai_total %s != nilai_gabungan eksak %s", kasus, rataTotal.RatString(), got.NilaiGabungan.RatString())
		}
		bulatRat, ok := new(big.Rat).SetString(BulatDuaDesimal(got.NilaiGabungan))
		if !ok {
			t.Fatalf("kasus %d: gagal parse BulatDuaDesimal", kasus)
		}
		selisih := new(big.Rat).Sub(rataTotal, bulatRat)
		selisih.Abs(selisih)
		if selisih.Cmp(batasSelisih) > 0 {
			t.Fatalf("kasus %d: |rata(nilai_total) - nilai_gabungan_bulat| = %s > 0.005", kasus, selisih.FloatString(6))
		}
	}
}
