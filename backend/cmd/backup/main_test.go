package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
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

func (b *bucketUji) Open(_ context.Context, nama string) (io.ReadCloser, int64, error) {
	isi, ada := b.isi[nama]
	if !ada {
		return nil, 0, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(isi)), int64(len(isi)), nil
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

// angka menjalankan query di database lain pada server yang sama.
func angka(t *testing.T, cfg *configs.Config, database, query string) (n int) {
	t.Helper()
	c := *cfg
	c.DBName = database
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, strings.Replace(c.MigrateURL(), "pgx5://", "postgres://", 1))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if err := conn.QueryRow(ctx, query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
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

func TestPulihkanKeDatabaseBaru(t *testing.T) {
	const baru = "ppms_test_pulih"
	cfg := databaseUji(t)
	// pg_restore yang lebih baru mengirim pengaturan yang tidak dikenal server lama. Di image backend, versinya sama.
	keluaran, err := exec.Command("pg_restore", "--version").Output()
	if err != nil {
		t.Fatal(err)
	}
	var alat int
	if _, err := fmt.Sscanf(string(keluaran), "pg_restore (PostgreSQL) %d", &alat); err != nil {
		t.Fatal(err)
	}
	if server := angka(t, cfg, cfg.DBName, "SELECT current_setting('server_version_num')::int / 10000"); alat != server {
		t.Skipf("pg_restore versi %d, server versi %d; lihat README 16.4 untuk menjalankannya di Docker", alat, server)
	}
	induk := *cfg
	induk.DBName = "postgres"
	hapus := "DROP DATABASE IF EXISTS " + baru + " WITH (FORCE)"
	sql(t, &induk, hapus)
	t.Cleanup(func() { sql(t, &induk, hapus) })

	ctx, b := context.Background(), &bucketUji{}
	if err := buatBackup(ctx, cfg, b); err != nil {
		t.Fatal(err)
	}
	var berkas string
	for berkas = range b.isi {
	}
	b.isi["rusak"] = b.isi[berkas][:len(b.isi[berkas])*9/10]
	adaDatabase := "SELECT count(*) FROM pg_database WHERE datname = '" + baru + "'"
	for nama, k := range map[string][2]string{
		"berkas tidak ada":  {"tidak-ada.dump", baru},
		"berkas rusak":      {"rusak", baru},
		"nama tidak sah":    {berkas, "Ppms Pulih"},
		"nama seperti opsi": {berkas, "--help"},
		"database terpakai": {berkas, cfg.DBName},
	} {
		if err := pulihkan(ctx, cfg, b, k[0], k[1]); err == nil {
			t.Errorf("%s: harap ditolak", nama)
		}
	}
	if angka(t, cfg, "postgres", adaDatabase) != 0 {
		t.Error("pemulihan yang gagal meninggalkan database")
	}

	// Dihentikan tepat setelah database dibuat, mis. Ctrl+C: tidak boleh ada database setengah jadi.
	dihentikan, hentikan := context.WithCancel(ctx)
	go func() {
		defer hentikan()
		conn, err := pgx.Connect(ctx, strings.Replace(induk.MigrateURL(), "pgx5://", "postgres://", 1))
		if err != nil {
			return
		}
		defer conn.Close(ctx)
		for n := 0; n == 0; time.Sleep(time.Millisecond) {
			if conn.QueryRow(ctx, adaDatabase).Scan(&n) != nil {
				return
			}
		}
	}()
	if err := pulihkan(dihentikan, cfg, b, berkas, baru); err == nil {
		t.Error("pemulihan yang dihentikan dilaporkan berhasil")
	}
	if angka(t, cfg, "postgres", adaDatabase) != 0 {
		t.Fatal("pemulihan yang dihentikan meninggalkan database")
	}

	// Data berubah setelah backup; hasil pemulihan harus memuat isi saat backup dibuat.
	sql(t, cfg, "DELETE FROM catatan WHERE id > 10")
	if err := pulihkan(ctx, cfg, b, berkas, baru); err != nil {
		t.Fatal(err)
	}
	if n := angka(t, cfg, baru, "SELECT count(*) FROM catatan WHERE isi = md5(id::text)"); n != 5000 {
		t.Errorf("baris hasil pemulihan = %d, harap 5000", n)
	}
	if n := angka(t, cfg, cfg.DBName, "SELECT count(*) FROM catatan"); n != 10 {
		t.Errorf("database asal ikut berubah: %d baris, harap 10", n)
	}
}

func TestDaftarBackupTerbaruDiAtas(t *testing.T) {
	waktu := time.Date(2027, 1, 1, 6, 0, 0, 0, time.UTC)
	b := &bucketUji{daftar: []storage.Object{
		{Name: "lama.dump", LastModified: waktu}, {Name: "baru.dump", LastModified: waktu.Add(6 * time.Hour), Size: 2048},
	}}
	var keluar bytes.Buffer
	if err := tampilkanDaftar(context.Background(), b, &keluar); err != nil {
		t.Fatal(err)
	}
	baris := strings.Split(keluar.String(), "\n")
	if !strings.Contains(baris[0], "2027-01-01 12:00 UTC") || !strings.HasSuffix(baris[0], "baru.dump") || baris[2] != "2 backup" {
		t.Errorf("daftar:\n%s", keluar.String())
	}
}

func TestEmailGagalPalingBanyakSekaliSehari(t *testing.T) {
	var terkirim []string
	var smtpMati error
	p := &pengabar{kirim: func(_, isi string) error {
		if smtpMati == nil {
			terkirim = append(terkirim, isi)
		}
		return smtpMati
	}}
	gagal, mulai := errors.New("pg_dump: <ditolak>"), time.Date(2027, 1, 1, 6, 0, 0, 0, time.UTC)
	for _, k := range []struct {
		skenario string
		setelah  time.Duration
		err      error
		smtp     error
		jumlah   int
	}{
		{"berhasil", 0, nil, nil, 0},
		{"SMTP mati", 1 * time.Hour, gagal, errors.New("smtp"), 0},
		{"SMTP hidup lagi, dicoba ulang", 2 * time.Hour, gagal, nil, 1},
		{"masalah sama, belum sehari", 25 * time.Hour, gagal, nil, 1},
		{"masalah sama, sudah sehari", 26 * time.Hour, gagal, nil, 2},
		{"pulih", 27 * time.Hour, nil, nil, 2},
		{"gagal lagi setelah pulih", 28 * time.Hour, gagal, nil, 3},
	} {
		smtpMati = k.smtp
		p.lapor(k.err, mulai.Add(k.setelah))
		if len(terkirim) != k.jumlah {
			t.Fatalf("%s: %d email, harap %d", k.skenario, len(terkirim), k.jumlah)
		}
	}
	if !strings.Contains(terkirim[0], "pg_dump: &lt;ditolak&gt;") {
		t.Errorf("penyebab tidak ada atau tidak di-escape: %s", terkirim[0])
	}
}

func TestSehatHanyaKalauBackupMasihBaru(t *testing.T) {
	umur := func(d time.Duration) *bucketUji {
		return &bucketUji{daftar: []storage.Object{{LastModified: time.Now().Add(-d)}}}
	}
	for nama, k := range map[string]struct {
		b     *bucketUji
		sehat bool
	}{
		"11 jam":               {umur(11 * time.Hour), true},
		"13 jam":               {umur(13 * time.Hour), false},
		"belum ada":            {&bucketUji{}, false},
		"bucket tidak terbuka": {&bucketUji{gagalList: errors.New("ditolak")}, false},
	} {
		if err := periksaSehat(context.Background(), &configs.Config{DBName: "ppms"}, k.b); (err == nil) != k.sehat {
			t.Errorf("%s: err=%v, harap sehat=%v", nama, err, k.sehat)
		}
	}
}

// Image yang sama dipakai container backend, yang S3_BUCKET-nya berisi lampiran.
func TestBucketBackupWajibDisebut(t *testing.T) {
	t.Setenv("S3_BUCKET", "lampiran")
	for nilai, sah := range map[string]bool{"": false, " ": false, "lampiran": false, "khusus-backup": true} {
		t.Setenv("BACKUP_S3_BUCKET", nilai)
		cfg := configs.Load()
		if err := pakaiBucketBackup(cfg); (err == nil) != sah || (sah && cfg.S3Bucket != nilai) {
			t.Errorf("BACKUP_S3_BUCKET=%q: err=%v, bucket=%s", nilai, err, cfg.S3Bucket)
		}
	}
}

func TestPengaturanEmailDiperiksaSaatStart(t *testing.T) {
	lengkap := configs.Config{SMTPUser: "u", SMTPPassword: "p", SMTPFrom: "PPMS <ppms@uji.local>", BackupAlertEmail: "it@uji.local"}
	if err := cekEmail(&lengkap); err != nil {
		t.Errorf("pengaturan lengkap ditolak: %v", err)
	}
	for nama, rusak := range map[string]func(*configs.Config){
		"tanpa penerima":   func(c *configs.Config) { c.BackupAlertEmail = "" },
		"dua penerima":     func(c *configs.Config) { c.BackupAlertEmail = "a@uji.local,b@uji.local" },
		"tanpa pengirim":   func(c *configs.Config) { c.SMTPFrom = "" },
		"tanpa kata sandi": func(c *configs.Config) { c.SMTPPassword = "" },
	} {
		c := lengkap
		rusak(&c)
		if cekEmail(&c) == nil {
			t.Errorf("%s: harap ditolak", nama)
		}
	}
}
