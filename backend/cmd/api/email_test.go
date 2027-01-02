package main

import (
	"strings"
	"testing"
	"time"

	brandingentity "github.com/Kal-el21/backend/internal/domain/branding/entity"
	notificationrepo "github.com/Kal-el21/backend/internal/domain/notification/repository"
	notificationservice "github.com/Kal-el21/backend/internal/domain/notification/service"
	userrepo "github.com/Kal-el21/backend/internal/domain/user/repository"
)

type rekamEmail chan string

func (r rekamEmail) SendNotification(_, subjek, html string) error {
	r <- subjek + "\n" + html
	return nil
}

type merekUji struct{}

func (merekUji) Current() brandingentity.AppSettings {
	return brandingentity.AppSettings{AppName: "Proyek <Kita>", PrimaryColor: "#047857", Language: "id"}
}

// Judul task atau project ditulis pengguna, jadi tidak boleh menjadi HTML di email orang lain.
// Tautannya juga harus lengkap, karena dibuka dari aplikasi email.
func TestIsiEmailNotifikasiTidakMenjadiHTML(t *testing.T) {
	email := make(rekamEmail, 1)
	svc := notificationservice.NewNotificationService(notificationrepo.NewNotificationRepository(dbTes),
		notificationrepo.NewPreferenceRepository(dbTes), email, userrepo.NewUserRepository(dbTes), merekUji{}, "https://ppms.uji/")
	const jahat = `<a href="https://contoh.invalid">klik</a>`
	if err := svc.Create(notificationservice.CreateNotificationParams{
		UserID: uji.A.PM.ID, Type: "TASK_COMPLETED", Args: []any{jahat}, ActionURL: `/x"onclick="y`,
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case html := <-email:
		if strings.Contains(html, jahat) || strings.Contains(html, `"onclick=`) {
			t.Errorf("isi dari pengguna menjadi HTML: %s", html)
		}
		if !strings.Contains(html, `href="https://ppms.uji/x`) {
			t.Errorf("tautan email tidak memuat alamat situs: %s", html)
		}
		if !strings.Contains(html, "Proyek &lt;Kita&gt;") || strings.Count(html, "#047857") != 2 || strings.Contains(html, "PPMS") {
			t.Errorf("email tidak memakai nama dan warna instalasi: %s", html)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("email tidak dikirim")
	}
}

// Dua penerima kejadian yang sama bisa memakai bahasa berbeda.
func TestNotifikasiDalamBahasaPenerima(t *testing.T) {
	t.Cleanup(func() { dbTes.Exec("UPDATE users SET language = NULL") })
	dbTes.Exec("UPDATE users SET language = 'en' WHERE id = ?", uji.A.PM.ID)
	email := make(rekamEmail, 1)
	svc := notificationservice.NewNotificationService(notificationrepo.NewNotificationRepository(dbTes),
		notificationrepo.NewPreferenceRepository(dbTes), email, userrepo.NewUserRepository(dbTes), merekUji{}, "")

	for _, kasus := range []struct {
		penerima             uint64
		judul, pesan, tombol string
	}{
		{uji.A.PM.ID, "Budget warning", "The project has used 81.5% of its budget, above the 80% threshold.", "View Details"},
		{uji.A.Member.ID, "Peringatan budget", "Project sudah memakai 81.5% budget, melewati batas 80%.", "Lihat Detail"},
	} {
		if err := svc.Create(notificationservice.CreateNotificationParams{UserID: kasus.penerima, Type: "BUDGET_WARNING", Args: []any{81.5}}); err != nil {
			t.Fatal(err)
		}
		var n struct{ Title, Message string }
		dbTes.Raw("SELECT title, message FROM notifications WHERE user_id = ? ORDER BY id DESC LIMIT 1", kasus.penerima).Scan(&n)
		if n.Title != kasus.judul || n.Message != kasus.pesan {
			t.Errorf("notifikasi = %q: %q, harap %q: %q", n.Title, n.Message, kasus.judul, kasus.pesan)
		}
		select {
		case isi := <-email:
			if !strings.HasPrefix(isi, kasus.judul+"\n") || !strings.Contains(isi, kasus.pesan) || !strings.Contains(isi, kasus.tombol) {
				t.Errorf("email tidak berbahasa penerima: %s", isi)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("email tidak dikirim")
		}
	}
}
