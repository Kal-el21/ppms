// Command backup menyalin database ke bucket S3 khusus backup.
//
//	./backup            # terjadwal: buat backup baru kalau yang terakhir lebih dari 6 jam
//	./backup sekarang   # buat satu backup lalu selesai, mis. sebelum migrasi
//	./backup sehat      # kode 1 kalau sudah 12 jam tanpa backup (dipakai healthcheck)
//	./backup daftar     # tampilkan semua backup, terbaru di atas
//	./backup pulihkan <berkas> <database-baru>
//
// Pemulihan selalu ke database baru, jadi database yang sedang dipakai tidak pernah tertimpa.
//
// Bucket-nya dari BACKUP_S3_BUCKET, bukan S3_BUCKET yang berisi lampiran. Backup lama dihapus
// oleh aturan lifecycle di bucket, sehingga kuncinya tidak perlu izin menghapus.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net/mail"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/Kal-el21/backend/configs"
	"github.com/Kal-el21/backend/internal/infrastructure/email"
	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	"github.com/Kal-el21/backend/internal/shared/logger"
)

const (
	jarakBackup  = 6 * time.Hour
	jarakPeriksa = 15 * time.Minute
	// batasWaktu mencegah satu backup yang macet menghentikan jadwal selamanya.
	batasWaktu = 30 * time.Minute
	// batasSehat memberi ruang untuk satu backup yang gagal sebelum container ditandai tidak sehat.
	batasSehat = 2 * jarakBackup
	jarakEmail = 24 * time.Hour
)

type penyimpanan interface {
	Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error
	List(ctx context.Context, prefix string) ([]storage.Object, error)
	Open(ctx context.Context, objectName string) (io.ReadCloser, int64, error)
}

func main() {
	cfg := configs.Load()
	logger.Init(cfg.AppEnv)
	if err := errors.Join(cfg.Validate(), cfg.CekRahasiaS3(), pakaiBucketBackup(cfg)); err != nil {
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
		if err := cekEmail(cfg); err != nil {
			logger.Log.Warn().Err(err).Msg("backup: failure emails will not be sent")
		}
		p := &pengabar{kirim: kirimEmail(cfg)}
		for {
			p.lapor(periksaJadwal(cfg, store), time.Now())
			time.Sleep(jarakPeriksa)
		}
	case "sekarang":
		ctx, batal := context.WithTimeout(context.Background(), batasWaktu)
		defer batal()
		if err := buatBackup(ctx, cfg, store); err != nil {
			logger.Log.Fatal().Err(err).Msg("backup: failed")
		}
	case "sehat":
		ctx, batal := context.WithTimeout(context.Background(), 20*time.Second)
		defer batal()
		if err := periksaSehat(ctx, cfg, store); err != nil {
			logger.Log.Fatal().Err(err).Msg("backup: unhealthy")
		}
	case "daftar":
		if err := tampilkanDaftar(context.Background(), store, os.Stdout); err != nil {
			logger.Log.Fatal().Err(err).Msg("backup: failed to list backups")
		}
	case "pulihkan":
		if len(os.Args) != 4 {
			logger.Log.Fatal().Msg("backup: usage: ./backup pulihkan <file> <new-database>")
		}
		// Kalau dihentikan di tengah jalan, pulihkan masih sempat menghapus database setengah jadi.
		ctx, batal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
		defer batal()
		if err := pulihkan(ctx, cfg, store, os.Args[2], os.Args[3]); err != nil {
			logger.Log.Fatal().Err(err).Msg("backup: restore failed")
		}
	default:
		logger.Log.Fatal().Str("command", perintah).Msg("backup: unknown command (expected jadwal, sekarang, sehat, daftar or pulihkan)")
	}
}

// pakaiBucketBackup menolak berjalan tanpa bucket sendiri. Tanpa ini, perintah yang dijalankan di
// container backend akan menaruh seluruh isi database di bucket lampiran.
func pakaiBucketBackup(cfg *configs.Config) error {
	bucket := strings.TrimSpace(os.Getenv("BACKUP_S3_BUCKET"))
	if bucket == "" || bucket == cfg.S3Bucket {
		return errors.New("BACKUP_S3_BUCKET must be set to a bucket other than S3_BUCKET; run this command in the backup container")
	}
	cfg.S3Bucket = bucket
	return nil
}

// cekEmail dijalankan saat start, supaya salah isi ketahuan sebelum ada backup yang gagal.
func cekEmail(cfg *configs.Config) error {
	if cfg.SMTPUser == "" || cfg.SMTPPassword == "" {
		return errors.New("SMTP_USER or SMTP_PASSWORD is empty")
	}
	if _, err := mail.ParseAddress(cfg.SMTPFrom); err != nil {
		return fmt.Errorf("SMTP_FROM: %w", err)
	}
	if _, err := mail.ParseAddress(cfg.BackupAlertEmail); err != nil {
		return fmt.Errorf("BACKUP_ALERT_EMAIL must be one address: %w", err)
	}
	return nil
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

func periksaSehat(ctx context.Context, cfg *configs.Config, store penyimpanan) error {
	daftar, err := store.List(ctx, awalan(cfg))
	if err != nil {
		return fmt.Errorf("list backups: %w", err)
	}
	if t := terakhir(daftar); t.IsZero() {
		return errors.New("no backup yet")
	} else if time.Since(t) > batasSehat {
		return fmt.Errorf("last backup was at %s", t.UTC().Format(time.RFC3339))
	}
	return nil
}

// pengabar mengirim email saat backup gagal, paling banyak sekali per jarakEmail selama
// masalahnya belum selesai. Email yang gagal terkirim dicoba lagi di pemeriksaan berikutnya.
type pengabar struct {
	kirim    func(subjek, isi string) error
	terakhir time.Time
}

func (p *pengabar) lapor(err error, sekarang time.Time) {
	if err == nil {
		p.terakhir = time.Time{}
		return
	}
	logger.Log.Error().Err(err).Msg("backup: failed, will retry")
	if sekarang.Sub(p.terakhir) < jarakEmail {
		return
	}
	isi := "<p>Backup database PPMS gagal dan akan dicoba lagi setiap 15 menit.</p>" +
		"<p>Penyebab:</p><pre>" + html.EscapeString(err.Error()) + "</pre>" +
		"<p>Periksa log container backup. Selama masalah ini belum selesai, email dikirim paling banyak sekali sehari.</p>"
	if errKirim := p.kirim("Backup database PPMS gagal", isi); errKirim != nil {
		logger.Log.Error().Err(errKirim).Msg("backup: failed to send failure email")
		return
	}
	p.terakhir = sekarang
}

// kirimEmail membatasi waktu kirim, karena server SMTP yang macet akan menghentikan jadwal backup.
func kirimEmail(cfg *configs.Config) func(subjek, isi string) error {
	return func(subjek, isi string) error {
		hasil := make(chan error, 1)
		go func() { hasil <- email.NewEmailService(cfg, nil).SendNotification(cfg.BackupAlertEmail, subjek, isi) }()
		select {
		case err := <-hasil:
			return err
		case <-time.After(time.Minute):
			return errors.New("SMTP server did not respond within 1 minute")
		}
	}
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

// tampilkanDaftar memuat backup dari semua nama database, karena DB_NAME berganti setelah pemulihan.
func tampilkanDaftar(ctx context.Context, store penyimpanan, keluar io.Writer) error {
	daftar, err := store.List(ctx, "")
	if err != nil {
		return err
	}
	slices.SortFunc(daftar, func(a, b storage.Object) int { return b.LastModified.Compare(a.LastModified) })
	for _, o := range daftar {
		fmt.Fprintf(keluar, "%s  %8d KB  %s\n", o.LastModified.UTC().Format("2006-01-02 15:04 UTC"), o.Size/1024, o.Name)
	}
	fmt.Fprintf(keluar, "%d backup\n", len(daftar))
	return nil
}

var namaDatabase = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

func pulihkan(ctx context.Context, cfg *configs.Config, store penyimpanan, berkas, database string) error {
	if !namaDatabase.MatchString(database) {
		return fmt.Errorf("invalid database name %q: use lowercase letters, digits and underscores", database)
	}
	isi, _, err := store.Open(ctx, berkas)
	if err != nil {
		return fmt.Errorf("open %s: %w", berkas, err)
	}
	defer isi.Close()
	f, err := os.CreateTemp("", "pulih-*.dump")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = io.Copy(f, isi)
	if err := errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("download %s: %w", berkas, err)
	}
	if err := periksaDump(ctx, cfg, f.Name()); err != nil {
		return err
	}

	// createdb gagal kalau databasenya sudah ada; itulah yang mencegah data lama tertimpa.
	// Tidak ikut dibatalkan, supaya selalu jelas apakah databasenya jadi dibuat.
	if err := jalankan(context.WithoutCancel(ctx), cfg, "createdb", "--template=template0", database); err != nil {
		return err
	}
	if err := jalankan(ctx, cfg, "pg_restore", "--no-owner", "--single-transaction", "--dbname="+database, f.Name()); err != nil {
		// Yang dihapus hanya database yang baru saja dibuat di atas.
		return errors.Join(err, jalankan(context.WithoutCancel(ctx), cfg, "dropdb", "--force", database))
	}
	logger.Log.Info().Str("file", berkas).Str("database", database).Msg("backup: restored; set DB_NAME to this database and restart the backend to use it")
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
