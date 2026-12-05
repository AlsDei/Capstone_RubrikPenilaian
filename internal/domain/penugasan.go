package domain

// MaksPenilaiPerKomponen adalah batas penilai per kelompok x komponen (M5-03).
const MaksPenilaiPerKomponen = 4

// PeranBolehMenilai: hanya dosen dan mitra yang boleh ditugaskan sebagai penilai.
func PeranBolehMenilai(peran string) bool {
	return peran == "dosen" || peran == "mitra"
}
