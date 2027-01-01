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
			S3AccessKey:      "ppms-app",
			S3SecretKey:      "rahasia-minio-yang-panjang",
			S3UseSSL:         true,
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
		{"S3 secret bawaan", func(c *Config) { c.S3SecretKey = "minioadmin" }, "S3_SECRET_KEY"},
		{"S3 tanpa TLS", func(c *Config) { c.S3UseSSL = false }, "S3_USE_SSL"},
		{"S3 secret kosong", func(c *Config) { c.S3SecretKey = "" }, "S3_SECRET_KEY"},
		{"S3 access bawaan", func(c *Config) { c.S3AccessKey = "minioadmin" }, "S3_ACCESS_KEY"},
		{"S3 secret contoh .env.example", func(c *Config) { c.S3SecretKey = "change_me_minio_secret" }, "S3_SECRET_KEY"},
		{"S3 secret pendek", func(c *Config) { c.S3SecretKey = "pendek123" }, "S3_SECRET_KEY"},
		{"S3 access contoh .env.example", func(c *Config) { c.S3AccessKey = "minio_admin" }, "S3_ACCESS_KEY"},
		{"JWT contoh .env.example", func(c *Config) { c.JWTAccessSecret = "change_me_" + kuat }, "JWT_ACCESS_SECRET"},
		{"APP_ENV huruf besar", func(c *Config) { c.AppEnv = "Production"; c.JWTAccessSecret = "secret" }, "JWT_ACCESS_SECRET"},
		{"APP_ENV selain development dan test", func(c *Config) { c.AppEnv = "staging"; c.S3SecretKey = "minioadmin" }, "S3_SECRET_KEY"},
		{"APP_ENV kosong", func(c *Config) { c.AppEnv = ""; c.S3SecretKey = "minioadmin" }, "S3_SECRET_KEY"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			c := aman()
			k.ubah(&c)
			err := c.CekRahasia()
			if err == nil || !strings.Contains(err.Error(), k.harap) {
				t.Fatalf("harap ditolak karena %s, dapat: %v", k.harap, err)
			}
			if ditolak := c.CekRahasiaS3() != nil; ditolak != strings.HasPrefix(k.harap, "S3_") {
				t.Fatalf("CekRahasiaS3 menolak = %v untuk %s", ditolak, k.harap)
			}
			if strings.Contains(err.Error(), c.JWTAccessSecret) && c.JWTAccessSecret != "" {
				t.Fatalf("pesan error membocorkan nilai secret: %v", err)
			}
		})
	}
}

func TestCekRahasiaDevelopmentBolehBawaan(t *testing.T) {
	c := Config{appEnvDiset: true, AppEnv: "development", JWTAccessSecret: "secret", JWTRefreshSecret: "secret", S3AccessKey: "minioadmin", S3SecretKey: "minioadmin"}
	if err := c.CekRahasia(); err != nil {
		t.Fatalf("development seharusnya boleh memakai nilai bawaan: %v", err)
	}
}

// APP_ENV yang lupa diisi tidak boleh membuat secret bawaan lolos.
func TestLoadTanpaAPPENVDicekSepertiProduction(t *testing.T) {
	t.Setenv("APP_ENV", "x")
	os.Unsetenv("APP_ENV")
	for _, k := range []string{"JWT_ACCESS_SECRET", "JWT_REFRESH_SECRET", "S3_ACCESS_KEY", "S3_SECRET_KEY"} {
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
