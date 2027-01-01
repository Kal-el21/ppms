package main

import (
	"cmp"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Kal-el21/backend/configs"
	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type bucketUji struct {
	daftar    []storage.Object
	isi       map[string][]byte
	gagalList error
}

func (b *bucketUji) List(context.Context, string) ([]storage.Object, error) {
	return b.daftar, b.gagalList
}

func (b *bucketUji) Upload(_ context.Context, nama string, r io.Reader, size int64, _ string) error {
	data, err := io.ReadAll(r)
	if err == nil && int64(len(data)) != size {
		err = errors.New("ukuran tidak cocok")
	}
	if b.isi == nil {
		b.isi = map[string][]byte{}
	}
	b.isi[nama] = data
	return err
}

// databaseUji membuat database sementara berisi data di Postgres yang sama dengan tes API
// (TES_DB_*). Tes dilewati hanya kalau alat PostgreSQL tidak terpasang.
func databaseUji(t *testing.T) *configs.Config {
	t.Helper()
	if os.Getenv("TES_API_LEWATI") != "" {
		t.Skip("TES_API_LEWATI di-set")
	}
	if _, err := exec.LookPath("pg_dump"); err != nil {
		t.Skip("pg_dump tidak terpasang")
	}
	_ = godotenv.Load("../../../.env")
	cfg := configs.Load()
	cfg.DBHost = cmp.Or(os.Getenv("TES_DB_HOST"), "127.0.0.1")
	cfg.DBPort = cmp.Or(os.Getenv("TES_DB_PORT"), os.Getenv("POSTGRES_HOST_PORT"), "5433")
	cfg.DBUser = cmp.Or(os.Getenv("TES_DB_USER"), cfg.DBUser)
	cfg.DBPassword = cmp.Or(os.Getenv("TES_DB_PASSWORD"), cfg.DBPassword)

	cfg.DBName = "postgres"
	hapus := "DROP DATABASE IF EXISTS ppms_test_backup WITH (FORCE)"
	sql(t, cfg, hapus, "CREATE DATABASE ppms_test_backup")
	induk := *cfg
	t.Cleanup(func() { sql(t, &induk, hapus) })
	cfg.DBName = "ppms_test_backup"
	sql(t, cfg, "CREATE TABLE catatan AS SELECT i AS id, md5(i::text) AS isi FROM generate_series(1, 5000) i")
	return cfg
}

func sql(t *testing.T, cfg *configs.Config, perintah ...string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, strings.Replace(cfg.MigrateURL(), "pgx5://", "postgres://", 1))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	for _, p := range perintah {
		if _, err := conn.Exec(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBackupMasihBaruTidakDiulang(t *testing.T) {
	lama := storage.Object{Name: "ppms-lama", LastModified: time.Now().Add(-48 * time.Hour)}
	baru := storage.Object{Name: "ppms-baru", LastModified: time.Now().Add(-5 * time.Hour)}
	// Host kosong: kalau backup tetap dicoba, pg_dump gagal atau tidak ditemukan.
	cfg := &configs.Config{DBHost: "tidak-ada.invalid", DBName: "ppms"}

	b := &bucketUji{daftar: []storage.Object{baru, lama}}
	if err := periksaJadwal(cfg, b); err != nil || len(b.isi) != 0 {
		t.Errorf("backup berumur 5 jam dibuat ulang: err=%v, unggahan=%d", err, len(b.isi))
	}
	for nama, daftar := range map[string][]storage.Object{"belum ada": nil, "sudah 48 jam": {lama}} {
		b := &bucketUji{daftar: daftar}
		if err := periksaJadwal(cfg, b); err == nil || len(b.isi) != 0 {
			t.Errorf("%s: harap backup dicoba dan gagal tanpa unggahan, err=%v, unggahan=%d", nama, err, len(b.isi))
		}
	}
	if err := periksaJadwal(cfg, &bucketUji{gagalList: errors.New("bucket tidak terjangkau")}); err == nil {
		t.Error("bucket yang tidak terjangkau harus dilaporkan gagal")
	}
}

func TestBackupTersimpanDanUtuh(t *testing.T) {
	cfg := databaseUji(t)
	b := &bucketUji{}
	if err := buatBackup(context.Background(), cfg, b); err != nil {
		t.Fatal(err)
	}
	if len(b.isi) != 1 {
		t.Fatalf("unggahan = %d, harap 1", len(b.isi))
	}
	for nama, isi := range b.isi {
		if !strings.HasPrefix(nama, cfg.DBName+"-") || !strings.HasSuffix(nama, ".dump") {
			t.Errorf("nama berkas %q", nama)
		}
		path := filepath.Join(t.TempDir(), "uji.dump")
		_ = os.WriteFile(path, isi, 0o600)
		if err := periksaDump(context.Background(), cfg, path); err != nil {
			t.Errorf("backup utuh ditolak: %v", err)
		}
		_ = os.WriteFile(path, isi[:len(isi)-len(isi)/10], 0o600)
		if err := periksaDump(context.Background(), cfg, path); err == nil {
			t.Error("backup terpotong dianggap utuh")
		}
	}
}

func TestBackupGagalTidakDiunggah(t *testing.T) {
	cfg := databaseUji(t)
	cfg.DBName = "database_tidak_ada"
	b := &bucketUji{}
	err := buatBackup(context.Background(), cfg, b)
	if err == nil || len(b.isi) != 0 {
		t.Errorf("err=%v, unggahan=%d; harap gagal tanpa unggahan", err, len(b.isi))
	}
}
