package http

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	reParamJalur = regexp.MustCompile(`\{[^}]+\}`)
	reJalurSpec  = regexp.MustCompile(`^  (/[^\s:]*):\s*$`)
	reMetodeSpec = regexp.MustCompile(`^    (get|post|put|patch|delete):\s*$`)
	reDaftarMux  = regexp.MustCompile(`\.Handle(?:Func)?\(\s*"([A-Z]+) (/[^"\s]*)"`)
	reTipeRute   = regexp.MustCompile(`(?m)^func \(\w+ \*?\w+\) Rute\(`)
	rePanggilan  = regexp.MustCompile(`\w+\.Rute\b`)
)

// kunciRute menyeragamkan metode dan jalur; nama parameter diabaikan.
func kunciRute(metode, jalur string) string {
	return strings.ToUpper(metode) + " " + reParamJalur.ReplaceAllString(jalur, "{}")
}

// operasiOpenAPI membaca pasangan metode dan jalur dari bagian paths di openapi.yaml.
func operasiOpenAPI(t *testing.T) map[string]bool {
	t.Helper()
	isi, err := os.ReadFile("../../openapi.yaml")
	if err != nil {
		t.Fatalf("membaca openapi.yaml: %v", err)
	}
	hasil := map[string]bool{}
	dalamPaths := false
	jalur := ""
	for _, baris := range strings.Split(string(isi), "\n") {
		baris = strings.TrimRight(baris, "\r")
		if strings.HasPrefix(baris, "paths:") {
			dalamPaths = true
			continue
		}
		if dalamPaths && baris != "" && baris[0] != ' ' && baris[0] != '#' {
			dalamPaths = false // kunci tingkat atas berikutnya (components, dan seterusnya)
		}
		if !dalamPaths {
			continue
		}
		if m := reJalurSpec.FindStringSubmatch(baris); m != nil {
			jalur = m[1]
			continue
		}
		if m := reMetodeSpec.FindStringSubmatch(baris); m != nil && jalur != "" {
			hasil[kunciRute(m[1], jalur)] = true
		}
	}
	if len(hasil) == 0 {
		t.Fatal("tidak ada operasi yang terbaca dari bagian paths di openapi.yaml")
	}
	return hasil
}

// ruteDiKode membaca semua pola mux.Handle/HandleFunc pada berkas non-tes paket ini.
// Nilainya nama berkas, untuk pesan galat.
func ruteDiKode(t *testing.T) map[string]string {
	t.Helper()
	berkas, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	hasil := map[string]string{}
	for _, nama := range berkas {
		if strings.HasSuffix(nama, "_test.go") {
			continue
		}
		isi, err := os.ReadFile(nama)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range reDaftarMux.FindAllStringSubmatch(string(isi), -1) {
			hasil[kunciRute(m[1], m[2])] = nama
		}
	}
	if len(hasil) == 0 {
		t.Fatal("tidak ada rute yang terbaca dari kode paket http")
	}
	return hasil
}

// BASE-07: setiap operasi di openapi.yaml terdaftar di kode, dan sebaliknya.
func TestKontrakOpenAPIDanRouterSama(t *testing.T) {
	spec := operasiOpenAPI(t)
	kode := ruteDiKode(t)

	var hanyaKode, hanyaSpec []string
	for k, berkas := range kode {
		if !spec[k] {
			hanyaKode = append(hanyaKode, k+" (di "+berkas+")")
		}
	}
	for k := range spec {
		if _, ada := kode[k]; !ada {
			hanyaSpec = append(hanyaSpec, k)
		}
	}
	sort.Strings(hanyaKode)
	sort.Strings(hanyaSpec)
	for _, k := range hanyaKode {
		t.Errorf("rute terdaftar di kode tetapi tidak ada di openapi.yaml: %s", k)
	}
	for _, k := range hanyaSpec {
		t.Errorf("operasi ada di openapi.yaml tetapi tidak terdaftar di kode: %s", k)
	}
}

// Setiap handler yang punya metode Rute harus dipasang di NewRouter pada cmd/server/main.go.
func TestKontrakSemuaHandlerTerdaftarDiMain(t *testing.T) {
	berkas, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	jumlahTipe := 0
	for _, nama := range berkas {
		if strings.HasSuffix(nama, "_test.go") {
			continue
		}
		isi, err := os.ReadFile(nama)
		if err != nil {
			t.Fatal(err)
		}
		jumlahTipe += len(reTipeRute.FindAllString(string(isi), -1))
	}

	main, err := os.ReadFile("../../cmd/server/main.go")
	if err != nil {
		t.Fatalf("membaca main.go: %v", err)
	}
	jumlahDipasang := len(rePanggilan.FindAllString(string(main), -1))

	if jumlahTipe == 0 {
		t.Fatal("tidak ada handler dengan metode Rute yang terbaca")
	}
	if jumlahTipe != jumlahDipasang {
		t.Fatalf("handler dengan metode Rute = %d, tetapi yang dipasang di main.go = %d", jumlahTipe, jumlahDipasang)
	}
}
