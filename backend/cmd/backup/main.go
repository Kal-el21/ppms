// Command backup menyalin database ke bucket S3 khusus backup.
//
//	./backup            # terjadwal: buat backup baru kalau yang terakhir lebih dari 6 jam
//	./backup sekarang   # buat satu backup lalu selesai, mis. sebelum migrasi
//
// S3_* di sini menunjuk ke bucket backup, bukan bucket lampiran. Backup lama dihapus oleh
// aturan lifecycle di bucket, sehingga kuncinya tidak perlu izin menghapus.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/Kal-el21/backend/configs"
	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	"github.com/Kal-el21/backend/internal/shared/logger"
)

const (
	jarakBackup  = 6 * time.Hour
	jarakPeriksa = 15 * time.Minute
	// batasWaktu mencegah satu backup yang macet menghentikan jadwal selamanya.
	batasWaktu = 30 * time.Minute
)

type penyimpanan interface {
	Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error
	List(ctx context.Context, prefix string) ([]storage.Object, error)
}

func main() {
	cfg := configs.Load()
	logger.Init(cfg.AppEnv)
	if err := errors.Join(cfg.Validate(), cfg.CekRahasiaS3()); err != nil {
		logger.Log.Fatal().Err(err).Msg("backup: invalid configuration")
	}
	store, err := storage.NewClient(cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("backup: failed to connect to storage")
	}

	perintah := "jadwal"
	if len(os.Args) > 1 {
		perintah = os.Args[1]
	}
	switch perintah {
	case "jadwal":
		for {
			if err := periksaJadwal(cfg, store); err != nil {
				logger.Log.Error().Err(err).Msg("backup: failed, will retry")
			}
			time.Sleep(jarakPeriksa)
		}
	case "sekarang":
		ctx, batal := context.WithTimeout(context.Background(), batasWaktu)
		defer batal()
		if err := buatBackup(ctx, cfg, store); err != nil {
			logger.Log.Fatal().Err(err).Msg("backup: failed")
		}
	default:
		logger.Log.Fatal().Str("command", perintah).Msg("backup: unknown command (expected jadwal or sekarang)")
	}
}

// periksaJadwal membaca umur backup terakhir dari bucket, jadi restart tidak menggandakan
// atau melewatkan backup.
func periksaJadwal(cfg *configs.Config, store penyimpanan) error {
	ctx, batal := context.WithTimeout(context.Background(), batasWaktu)
	defer batal()
	daftar, err := store.List(ctx, awalan(cfg))
	if err != nil {
		return fmt.Errorf("list backups: %w", err)
	}
	if time.Since(terakhir(daftar)) < jarakBackup {
		return nil
	}
	return buatBackup(ctx, cfg, store)
}

func awalan(cfg *configs.Config) string { return cfg.DBName + "-" }

// terakhir mengembalikan waktu backup terbaru, atau waktu nol kalau belum ada.
func terakhir(daftar []storage.Object) (waktu time.Time) {
	for _, o := range daftar {
		if o.LastModified.After(waktu) {
			waktu = o.LastModified
		}
	}
	return waktu
}

// buatBackup hanya mengunggah dump yang sudah terbukti bisa dibaca sampai akhir.
func buatBackup(ctx context.Context, cfg *configs.Config, store penyimpanan) error {
	mulai := time.Now()
	f, err := os.CreateTemp("", "backup-*.dump")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()

	if err := jalankan(ctx, cfg, "pg_dump", "--format=custom", "--no-owner", "--no-privileges", "--file="+f.Name()); err != nil {
		return err
	}
	if err := periksaDump(ctx, cfg, f.Name()); err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	nama := awalan(cfg) + mulai.UTC().Format("20060102-150405") + ".dump"
	if err := store.Upload(ctx, nama, f, info.Size(), "application/octet-stream"); err != nil {
		return fmt.Errorf("upload %s: %w", nama, err)
	}
	logger.Log.Info().Str("file", nama).Int64("bytes", info.Size()).Dur("duration", time.Since(mulai)).Msg("backup: saved")
	return nil
}

// periksaDump membaca seluruh isi dump; berkas yang rusak atau terpotong menghasilkan error.
func periksaDump(ctx context.Context, cfg *configs.Config, path string) error {
	return jalankan(ctx, cfg, "pg_restore", "--file="+os.DevNull, path)
}

// jalankan memanggil alat PostgreSQL. Koneksinya lewat env supaya password tidak terlihat
// di daftar proses.
func jalankan(ctx context.Context, cfg *configs.Config, alat string, args ...string) error {
	cmd := exec.CommandContext(ctx, alat, args...)
	cmd.Env = append(os.Environ(),
		"PGHOST="+cfg.DBHost, "PGPORT="+cfg.DBPort, "PGUSER="+cfg.DBUser,
		"PGPASSWORD="+cfg.DBPassword, "PGDATABASE="+cfg.DBName, "PGSSLMODE="+cfg.DBSSLMode)
	var pesan bytes.Buffer
	cmd.Stderr = &pesan
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w: %s", alat, err, strings.TrimSpace(pesan.String()))
	}
	return nil
}
