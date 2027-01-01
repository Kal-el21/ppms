package configs

import (
	"fmt"
	"strings"

	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv  string
	AppPort string
	AppName string

	FrontendURL        string
	CORSAllowedOrigins []string
	// TrustedProxies: alamat proxy yang header X-Forwarded-For-nya dipercaya.
	TrustedProxies []string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTAccessSecret        string
	JWTRefreshSecret       string
	JWTAccessExpiryMinutes int
	JWTRefreshExpiryDays   int

	CookieDomain string
	CookieSecure bool

	S3Endpoint  string
	S3Region    string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	S3UseSSL    bool

	// Tambahkan ke struct Config:
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// BackupAlertEmail menerima email kalau backup gagal; hanya dipakai cmd/backup.
	BackupAlertEmail string

	BcryptCost int

	// appEnvDiset false kalau APP_ENV tidak diisi sama sekali; CekRahasia lalu
	// memperlakukannya seperti production supaya lupa mengisi tetap aman.
	appEnvDiset bool
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	accessExpiry, _ := strconv.Atoi(getEnv("JWT_ACCESS_EXPIRY_MINUTES", "15"))
	refreshExpiry, _ := strconv.Atoi(getEnv("JWT_REFRESH_EXPIRY_DAYS", "7"))
	bcryptCost, _ := strconv.Atoi(getEnv("BCRYPT_COST", "12"))
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	_, appEnvDiset := os.LookupEnv("APP_ENV")
	appEnv := getEnv("APP_ENV", "development")

	return &Config{
		appEnvDiset: appEnvDiset,
		AppEnv:      appEnv,
		AppPort:     getEnv("APP_PORT", "8080"),
		AppName:     getEnv("APP_NAME", "ppms-backend"),

		FrontendURL:        getEnv("FRONTEND_URL", "http://localhost:5174"),
		CORSAllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "")),
		// Bawaannya cocok untuk nginx di jaringan Docker compose.
		TrustedProxies: splitCSV(getEnv("TRUSTED_PROXIES", "127.0.0.1,::1,172.16.0.0/12")),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "ppms_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTAccessSecret:        getEnv("JWT_ACCESS_SECRET", "secret"),
		JWTRefreshSecret:       getEnv("JWT_REFRESH_SECRET", "secret"),
		JWTAccessExpiryMinutes: accessExpiry,
		JWTRefreshExpiryDays:   refreshExpiry,

		CookieDomain: getEnv("COOKIE_DOMAIN", ""),
		CookieSecure: strings.ToLower(strings.TrimSpace(appEnv)) == "production",

		S3Endpoint:  getEnv("S3_ENDPOINT", "localhost:9002"),
		S3Region:    getEnv("S3_REGION", "us-east-1"),
		S3Bucket:    getEnv("S3_BUCKET", "ppms-attachments"),
		S3AccessKey: getEnv("S3_ACCESS_KEY", "minioadmin"),
		S3SecretKey: getEnv("S3_SECRET_KEY", "minioadmin"),
		// Hanya "false" yang mematikan TLS, supaya salah ketik tetap aman.
		S3UseSSL: !strings.EqualFold(strings.TrimSpace(getEnv("S3_USE_SSL", "true")), "false"),

		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     smtpPort,
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", ""),

		BackupAlertEmail: strings.TrimSpace(getEnv("BACKUP_ALERT_EMAIL", "")),

		BcryptCost: bcryptCost,
	}
}

// Lokal bernilai true hanya kalau APP_ENV diisi development atau test.
func (c Config) Lokal() bool {
	switch strings.ToLower(strings.TrimSpace(c.AppEnv)) {
	case "development", "test":
		return c.appEnvDiset
	}
	return false
}

// CekRahasia menolak secret bawaan atau lemah kecuali APP_ENV development/test.
// Nilai APP_ENV lain (production, staging, salah ketik) ikut dicek supaya
// gagal aman. Pesan error hanya menyebut nama env, tidak pernah nilainya.
func (c Config) CekRahasia() error {
	if c.Lokal() {
		return nil
	}
	var salah []string
	if lemah(c.JWTAccessSecret, 32) {
		salah = append(salah, "JWT_ACCESS_SECRET (minimal 32 karakter, bukan nilai bawaan atau contoh)")
	}
	if lemah(c.JWTRefreshSecret, 32) {
		salah = append(salah, "JWT_REFRESH_SECRET (minimal 32 karakter, bukan nilai bawaan atau contoh)")
	} else if c.JWTRefreshSecret == c.JWTAccessSecret {
		salah = append(salah, "JWT_REFRESH_SECRET (harus berbeda dari JWT_ACCESS_SECRET)")
	}
	return c.tolak(append(salah, c.s3Lemah()...))
}

// CekRahasiaS3 sama dengan CekRahasia tetapi hanya untuk S3, dipakai perintah backup yang
// tidak membutuhkan secret JWT.
func (c Config) CekRahasiaS3() error {
	if c.Lokal() {
		return nil
	}
	return c.tolak(c.s3Lemah())
}

func (c Config) s3Lemah() (salah []string) {
	if lemah(c.S3AccessKey, 1) {
		salah = append(salah, "S3_ACCESS_KEY (bukan nilai bawaan atau contoh)")
	}
	if lemah(c.S3SecretKey, 16) {
		salah = append(salah, "S3_SECRET_KEY (minimal 16 karakter, bukan nilai bawaan atau contoh)")
	}
	if !c.S3UseSSL {
		salah = append(salah, "S3_USE_SSL (harus true)")
	}
	return salah
}

func (c Config) tolak(salah []string) error {
	if len(salah) > 0 {
		if !c.appEnvDiset {
			return fmt.Errorf("APP_ENV tidak diisi, jadi dicek seperti production; isi APP_ENV=development untuk lokal. Konfigurasi tidak aman: %s", strings.Join(salah, "; "))
		}
		return fmt.Errorf("konfigurasi tidak aman untuk APP_ENV=%q: %s", c.AppEnv, strings.Join(salah, "; "))
	}
	return nil
}

// lemah: kosong, terlalu pendek, nilai bawaan kode, atau nilai contoh .env.example.
func lemah(v string, minPanjang int) bool {
	k := strings.ToLower(v)
	return len(v) < minPanjang || k == "secret" || k == "minioadmin" || k == "minio_admin" || strings.HasPrefix(k, "change_me")
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{}
	}
	return out
}

// MigrateURL returns a pgx5:// DSN, the scheme golang-migrate's pgx/v5 driver expects.
func (c Config) MigrateURL() string {
	return fmt.Sprintf("pgx5://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}

func (c Config) Validate() error {
	if c.DBHost == "" || c.DBUser == "" || c.DBName == "" {
		return fmt.Errorf("missing database configuration")
	}
	return nil
}
