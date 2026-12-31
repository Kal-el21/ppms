package main

// Harness tes API: menyiapkan database tes, menjalankan migrasi, membuat router
// yang sama dengan server, dan mengisi data uji (user per peran, project A dan B).
//
// Butuh Postgres yang hidup. Bawaannya 127.0.0.1:5433 (port host container
// postgres di docker-compose), user/password dari DB_USER/DB_PASSWORD di .env.
// Bisa diganti lewat TES_DB_HOST, TES_DB_PORT, TES_DB_USER, TES_DB_PASSWORD.
// Database yang dipakai selalu ppms_test dan dibuat ulang tiap kali tes jalan.
// Set TES_API_LEWATI=1 untuk melewati semua tes di package ini.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/Kal-el21/backend/configs"
	"github.com/Kal-el21/backend/internal/database"
	"github.com/Kal-el21/backend/internal/domain/auth/jwt"
	budgetentity "github.com/Kal-el21/backend/internal/domain/budget/entity"
	handoverentity "github.com/Kal-el21/backend/internal/domain/handover/entity"
	milestoneentity "github.com/Kal-el21/backend/internal/domain/milestone/entity"
	projectentity "github.com/Kal-el21/backend/internal/domain/project/entity"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	"github.com/Kal-el21/backend/internal/shared/cookie"
	"github.com/Kal-el21/backend/internal/shared/logger"
)

const (
	namaDBTes   = "ppms_test"
	csrfUji     = "csrf-uji"
	passwordUji = "Rahasia-Uji-123"
)

var (
	cfgTes    *configs.Config
	dbTes     *gorm.DB
	routerTes *gin.Engine
	uji       dataUji
)

// userUji adalah user yang dibuat harness beserta perannya.
type userUji struct {
	ID    uint64
	Peran userentity.SystemRole
}

// projectUji menyimpan ID objek milik satu project.
type projectUji struct {
	ID          uint64
	PM          userUji
	Member      userUji
	MilestoneID uint64
	TaskID      uint64 // di-assign ke Member
	BudgetID    uint64
	HandoverID  uint64 // dikirim PM, diterima Member
}

type dataUji struct {
	Admin  userUji
	User   userUji // USER tanpa keanggotaan project mana pun
	Viewer userUji
	A, B   projectUji
}

func TestMain(m *testing.M) {
	if os.Getenv("TES_API_LEWATI") != "" {
		fmt.Fprintln(os.Stderr, "tes API dilewati karena TES_API_LEWATI di-set")
		os.Exit(0)
	}
	if err := siapkan(); err != nil {
		fmt.Fprintln(os.Stderr, "tes API gagal disiapkan:", err)
		fmt.Fprintln(os.Stderr, "nyalakan Postgres (docker compose up -d postgres), atau set TES_API_LEWATI=1 untuk melewati")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func siapkan() error {
	// Nilai DB_USER/DB_PASSWORD diambil dari .env di root project kalau ada.
	// Di CI file itu tidak ada dan env diisi langsung.
	_ = godotenv.Load("../../../.env")

	cfg := configs.Load()
	cfg.AppEnv = "test"
	// 127.0.0.1, bukan localhost: localhost bisa jatuh ke IPv6 (::1),
	// sedangkan port Docker di WSL hanya diteruskan lewat IPv4.
	cfg.DBHost = envAtau("TES_DB_HOST", "127.0.0.1")
	cfg.DBPort = envAtau("TES_DB_PORT", envAtau("POSTGRES_HOST_PORT", "5433"))
	cfg.DBUser = envAtau("TES_DB_USER", cfg.DBUser)
	cfg.DBPassword = envAtau("TES_DB_PASSWORD", cfg.DBPassword)
	cfg.DBName = namaDBTes
	// Secret tetap supaya tes tidak bergantung pada isi .env.
	cfg.JWTAccessSecret = "secret-akses-uji"
	cfg.JWTRefreshSecret = "secret-refresh-uji"
	cfgTes = cfg

	logger.Log = zerolog.Nop()
	gin.SetMode(gin.TestMode)

	alamat := net.JoinHostPort(cfg.DBHost, cfg.DBPort)
	if conn, err := net.DialTimeout("tcp", alamat, 2*time.Second); err != nil {
		return fmt.Errorf("Postgres tidak hidup di %s: %w", alamat, err)
	} else {
		conn.Close()
	}

	if err := buatUlangDB(*cfg); err != nil {
		return fmt.Errorf("membuat ulang database %s: %w", namaDBTes, err)
	}
	if err := jalankanMigrasi(cfg); err != nil {
		return err
	}

	db, err := database.NewPostgresConnection(cfg)
	if err != nil {
		return err
	}
	dbTes = db

	tiruan := httptest.NewServer(http.HandlerFunc(s3Tiruan))
	cfg.S3Endpoint, cfg.S3UseSSL = tiruan.Listener.Addr().String(), false
	berkas, err := storage.NewClient(cfg)
	if err != nil {
		return err
	}
	routerTes = NewRouter(cfg, db, berkas)

	if err := buatDataUji(); err != nil {
		return fmt.Errorf("membuat data uji: %w", err)
	}
	return nil
}

// berkasS3 berisi objek di S3 tiruan, dengan kunci /bucket/nama-objek.
var berkasS3 sync.Map

// s3Tiruan menyimpan berkas di memori dan melayani unggah, unduh, dan hapus.
func s3Tiruan(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPut:
		body := io.Reader(r.Body)
		// Tanpa TLS, klien S3 mengirim isi dalam potongan bertanda tangan.
		if strings.HasPrefix(r.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") {
			body = httputil.NewChunkedReader(r.Body)
		}
		isi, err := io.ReadAll(body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		berkasS3.Store(r.URL.Path, isi)
		w.Header().Set("ETag", `"uji"`)
	case http.MethodDelete:
		berkasS3.Delete(r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	default:
		isi, ada := berkasS3.Load(r.URL.Path)
		if !ada {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
			return
		}
		w.Header().Set("ETag", `"uji"`)
		http.ServeContent(w, r, "", time.Now(), bytes.NewReader(isi.([]byte)))
	}
}

func envAtau(kunci, bawaan string) string {
	if v := os.Getenv(kunci); v != "" {
		return v
	}
	return bawaan
}

// buatUlangDB menghapus lalu membuat database tes lewat database "postgres".
func buatUlangDB(cfg configs.Config) error {
	cfg.DBName = "postgres"
	admin, err := database.NewPostgresConnection(&cfg)
	if err != nil {
		return err
	}
	sqlDB, _ := admin.DB()
	defer sqlDB.Close()

	if err := admin.Exec("DROP DATABASE IF EXISTS " + namaDBTes + " WITH (FORCE)").Error; err != nil {
		return err
	}
	return admin.Exec("CREATE DATABASE " + namaDBTes).Error
}

// jalankanMigrasi menjalankan up, down, lalu up lagi, supaya file down ikut
// teruji dan migrasi terbukti bisa dijalankan dari database kosong.
func jalankanMigrasi(cfg *configs.Config) error {
	m, err := migrate.New("file://../../migrations", cfg.MigrateURL())
	if err != nil {
		return fmt.Errorf("menyiapkan migrasi: %w", err)
	}
	defer m.Close()

	langkah := []struct {
		nama  string
		jalan func() error
	}{
		{"up pertama", m.Up},
		{"down", m.Down},
		{"up kedua", m.Up},
	}
	for _, l := range langkah {
		if err := l.jalan(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return fmt.Errorf("migrasi %s: %w", l.nama, err)
		}
	}
	return nil
}

func buatDataUji() error {
	hash, err := bcrypt.GenerateFromPassword([]byte(passwordUji), bcrypt.MinCost)
	if err != nil {
		return err
	}

	buatUser := func(nama string, peran userentity.SystemRole) (userUji, error) {
		u := userentity.User{
			FullName:     nama,
			Email:        nama + "@uji.local",
			PasswordHash: string(hash),
			SystemRole:   peran,
			IsActive:     true,
		}
		if err := dbTes.Create(&u).Error; err != nil {
			return userUji{}, fmt.Errorf("user %s: %w", nama, err)
		}
		return userUji{ID: u.ID, Peran: peran}, nil
	}

	if uji.Admin, err = buatUser("admin", userentity.RoleAdmin); err != nil {
		return err
	}
	if uji.User, err = buatUser("user-luar", userentity.RoleUser); err != nil {
		return err
	}
	if uji.Viewer, err = buatUser("viewer", userentity.RoleViewer); err != nil {
		return err
	}

	buatProject := func(kode string) (projectUji, error) {
		var p projectUji
		var err error
		if p.PM, err = buatUser("pm-"+kode, userentity.RoleUser); err != nil {
			return p, err
		}
		if p.Member, err = buatUser("member-"+kode, userentity.RoleUser); err != nil {
			return p, err
		}

		mulai := time.Now().AddDate(0, 0, -7)
		selesai := time.Now().AddDate(0, 1, 0)

		proj := projectentity.Project{
			ProjectCode: "UJI-" + kode,
			Name:        "Project " + kode,
			Status:      projectentity.ProjectActive,
			StartDate:   &mulai,
			EndDate:     &selesai,
			CreatedBy:   uji.Admin.ID,
		}
		if err := dbTes.Create(&proj).Error; err != nil {
			return p, fmt.Errorf("project %s: %w", kode, err)
		}
		p.ID = proj.ID

		for _, anggota := range []struct {
			user  userUji
			peran projectentity.ProjectRole
		}{
			{p.PM, projectentity.RoleProjectManager},
			{p.Member, projectentity.RoleMember},
		} {
			pm := projectentity.ProjectMember{
				ProjectID:   p.ID,
				UserID:      anggota.user.ID,
				ProjectRole: anggota.peran,
				Status:      projectentity.MemberActive,
				JoinedAt:    time.Now(),
			}
			if err := dbTes.Create(&pm).Error; err != nil {
				return p, fmt.Errorf("anggota project %s: %w", kode, err)
			}
		}

		ms := milestoneentity.Milestone{
			ProjectID: p.ID,
			Name:      "Milestone " + kode,
			StartDate: &mulai,
			EndDate:   &selesai,
		}
		if err := dbTes.Create(&ms).Error; err != nil {
			return p, fmt.Errorf("milestone %s: %w", kode, err)
		}
		p.MilestoneID = ms.ID

		tk := taskentity.Task{
			ProjectID:   p.ID,
			MilestoneID: &ms.ID,
			Title:       "Task " + kode,
			StartDate:   &mulai,
			DueDate:     &selesai,
			CreatedBy:   p.PM.ID,
		}
		if err := dbTes.Create(&tk).Error; err != nil {
			return p, fmt.Errorf("task %s: %w", kode, err)
		}
		p.TaskID = tk.ID

		assign := taskentity.TaskAssignee{TaskID: tk.ID, UserID: p.Member.ID, AssignedBy: p.PM.ID, AssignedAt: time.Now()}
		if err := dbTes.Create(&assign).Error; err != nil {
			return p, fmt.Errorf("assignee task %s: %w", kode, err)
		}

		bg := budgetentity.Budget{
			ProjectID:       p.ID,
			BudgetName:      "Budget " + kode,
			AllocatedBudget: 1_000_000,
			CreatedBy:       p.PM.ID,
		}
		if err := dbTes.Create(&bg).Error; err != nil {
			return p, fmt.Errorf("budget %s: %w", kode, err)
		}
		p.BudgetID = bg.ID

		ho := handoverentity.Handover{
			ProjectID:   p.ID,
			SenderID:    p.PM.ID,
			ReceiverID:  &p.Member.ID,
			Description: "Serah terima " + kode,
		}
		if err := dbTes.Create(&ho).Error; err != nil {
			return p, fmt.Errorf("handover %s: %w", kode, err)
		}
		p.HandoverID = ho.ID

		return p, nil
	}

	if uji.A, err = buatProject("A"); err != nil {
		return err
	}
	if uji.B, err = buatProject("B"); err != nil {
		return err
	}
	return nil
}

// tokenUntuk membuat access token langsung, tanpa lewat endpoint login yang
// dibatasi 5 request per menit per IP. Middleware auth tetap memvalidasi
// token dan mengecek user ke database.
func tokenUntuk(t testing.TB, u userUji) string {
	t.Helper()
	token, err := jwt.GenerateAccessToken(u.ID, string(u.Peran), nil, 0, cfgTes.JWTAccessSecret, 15)
	if err != nil {
		t.Fatalf("membuat token: %v", err)
	}
	return token
}

// panggil mengirim request ke router tes. Token kosong berarti tanpa login.
// Request yang mengubah data otomatis membawa cookie dan header CSRF.
func panggil(t testing.TB, token, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var isi io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode body: %v", err)
		}
		isi = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, isi)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions {
		req.AddCookie(&http.Cookie{Name: cookie.CSRFTokenCookie, Value: csrfUji})
		req.Header.Set("X-CSRF-Token", csrfUji)
	}
	w := httptest.NewRecorder()
	routerTes.ServeHTTP(w, req)
	return w
}

func harapKode(t testing.TB, w *httptest.ResponseRecorder, kode int, konteks string) {
	t.Helper()
	if w.Code != kode {
		t.Errorf("%s: status %d, harap %d; body: %s", konteks, w.Code, kode, w.Body.String())
	}
}

// TestHarness memastikan fondasi tes bekerja: router hidup, token diterima,
// dan data uji terbaca lewat API.
func TestHarness(t *testing.T) {
	harapKode(t, panggil(t, "", http.MethodGet, "/health", nil), http.StatusOK, "health")
	harapKode(t, panggil(t, "", http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "me tanpa token")
	harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/me", nil), http.StatusOK, "me admin")

	path := fmt.Sprintf("/api/v1/projects/%d", uji.A.ID)
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodGet, path, nil), http.StatusOK, "PM A membuka project A")
	harapKode(t, panggil(t, tokenUntuk(t, uji.B.PM), http.MethodGet, path, nil), http.StatusForbidden, "PM B membuka project A")
}
