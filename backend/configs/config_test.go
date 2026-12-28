package configs

import (
	"os"
	"strings"
	"testing"
)

func TestCekRahasiaProduction(t *testing.T) {
	kuat := strings.Repeat("a", 32)
	aman := func() Config {
		return Config{
			appEnvDiset:      true,
			AppEnv:           "production",
			JWTAccessSecret:  kuat,
			JWTRefreshSecret: strings.Repeat("b", 32),
			MinioAccessKey:   "ppms-app",
			MinioSecretKey:   "rahasia-minio-yang-panjang",
		}
	}

	if err := aman().CekRahasia(); err != nil {
		t.Fatalf("konfigurasi aman ditolak: %v", err)
	}

	kasus := []struct {
		nama  string
		ubah  func(*Config)
		harap string
	}{
		{"JWT access bawaan", func(c *Config) { c.JWTAccessSecret = "secret" }, "JWT_ACCESS_SECRET"},
		{"JWT access pendek", func(c *Config) { c.JWTAccessSecret = "pendek" }, "JWT_ACCESS_SECRET"},
		{"JWT refresh kosong", func(c *Config) { c.JWTRefreshSecret = "" }, "JWT_REFRESH_SECRET"},
		{"JWT access sama dengan refresh", func(c *Config) { c.JWTRefreshSecret = kuat }, "JWT_REFRESH_SECRET"},
		{"MinIO secret bawaan", func(c *Config) { c.MinioSecretKey = "minioadmin" }, "MINIO_SECRET_KEY"},
		{"MinIO secret kosong", func(c *Config) { c.MinioSecretKey = "" }, "MINIO_SECRET_KEY"},
		{"MinIO access bawaan", func(c *Config) { c.MinioAccessKey = "minioadmin" }, "MINIO_ACCESS_KEY"},
		{"MinIO secret contoh .env.example", func(c *Config) { c.MinioSecretKey = "change_me_minio_secret" }, "MINIO_SECRET_KEY"},
		{"MinIO secret pendek", func(c *Config) { c.MinioSecretKey = "pendek123" }, "MINIO_SECRET_KEY"},
		{"MinIO access contoh .env.example", func(c *Config) { c.MinioAccessKey = "minio_admin" }, "MINIO_ACCESS_KEY"},
		{"JWT contoh .env.example", func(c *Config) { c.JWTAccessSecret = "change_me_" + kuat }, "JWT_ACCESS_SECRET"},
		{"APP_ENV huruf besar", func(c *Config) { c.AppEnv = "Production"; c.JWTAccessSecret = "secret" }, "JWT_ACCESS_SECRET"},
		{"APP_ENV selain development dan test", func(c *Config) { c.AppEnv = "staging"; c.MinioSecretKey = "minioadmin" }, "MINIO_SECRET_KEY"},
		{"APP_ENV kosong", func(c *Config) { c.AppEnv = ""; c.MinioSecretKey = "minioadmin" }, "MINIO_SECRET_KEY"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			c := aman()
			k.ubah(&c)
			err := c.CekRahasia()
			if err == nil || !strings.Contains(err.Error(), k.harap) {
				t.Fatalf("harap ditolak karena %s, dapat: %v", k.harap, err)
			}
			if strings.Contains(err.Error(), c.JWTAccessSecret) && c.JWTAccessSecret != "" {
				t.Fatalf("pesan error membocorkan nilai secret: %v", err)
			}
		})
	}
}

func TestCekRahasiaDevelopmentBolehBawaan(t *testing.T) {
	c := Config{appEnvDiset: true, AppEnv: "development", JWTAccessSecret: "secret", JWTRefreshSecret: "secret", MinioAccessKey: "minioadmin", MinioSecretKey: "minioadmin"}
	if err := c.CekRahasia(); err != nil {
		t.Fatalf("development seharusnya boleh memakai nilai bawaan: %v", err)
	}
}

// APP_ENV yang lupa diisi tidak boleh membuat secret bawaan lolos.
func TestLoadTanpaAPPENVDicekSepertiProduction(t *testing.T) {
	t.Setenv("APP_ENV", "x")
	os.Unsetenv("APP_ENV")
	for _, k := range []string{"JWT_ACCESS_SECRET", "JWT_REFRESH_SECRET", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY"} {
		t.Setenv(k, "x")
		os.Unsetenv(k)
	}
	err := Load().CekRahasia()
	if err == nil || !strings.Contains(err.Error(), "APP_ENV tidak diisi") {
		t.Fatalf("APP_ENV kosong dengan secret bawaan harus ditolak, dapat: %v", err)
	}
}

func TestCookieSecureMengikutiAPPENVTanpaPeduliHurufBesar(t *testing.T) {
	t.Setenv("APP_ENV", "Production")
	if !Load().CookieSecure {
		t.Fatal("APP_ENV=Production harus mengaktifkan cookie Secure")
	}
}
