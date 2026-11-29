package config

import "testing"

func TestLoadPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "rahasia")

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

func TestLoadWajib(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "rahasia")
	if _, err := Load(); err == nil {
		t.Fatal("DATABASE_URL kosong seharusnya galat")
	}
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("JWT_SECRET kosong seharusnya galat")
	}
}
