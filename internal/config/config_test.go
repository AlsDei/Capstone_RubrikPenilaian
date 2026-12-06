package config

import "testing"

func TestLoadPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", secretUji)

	tests := []struct{ name, port, want string }{
		{"bawaan 8080", "", ":8080"},
		{"PORT diisi", "9090", ":9090"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PORT", tc.port)
			c, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if c.HTTPAddr != tc.want {
				t.Fatalf("HTTPAddr = %q, want %q", c.HTTPAddr, tc.want)
			}
		})
	}
}

const secretUji = "0123456789abcdef0123456789abcdef" // 32 karakter

func TestLoadSecretTerlaluPendek(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", secretUji[:31])
	if _, err := Load(); err == nil {
		t.Fatal("JWT_SECRET 31 karakter seharusnya galat")
	}
	t.Setenv("JWT_SECRET", secretUji)
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadWajib(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", secretUji)
	if _, err := Load(); err == nil {
		t.Fatal("DATABASE_URL kosong seharusnya galat")
	}
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("JWT_SECRET kosong seharusnya galat")
	}
}
